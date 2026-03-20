# Design Document: Phase 3 — Rate Limiting for Fintech

## Overview

Phase 3 adds a distributed rate limiter to the payment API built in Phases 1 and 2. The core scenario is **Payment API Protection**: limit each customer to 10 transactions/minute and 100 transactions/hour to prevent fraud and system overload.

The rate limiter uses a **sliding window** algorithm backed by Redis atomic operations. It integrates as HTTP middleware so any handler can be protected with a single line of code. Rate limit state is stored in Redis, making it accurate across multiple application instances.

### Why Sliding Window over Fixed Window

A fixed window counter resets at a hard boundary (e.g., every 60 seconds on the clock). This allows a burst of 2× the limit straddling the boundary — 10 requests at 00:59 and 10 more at 01:00 are both "within limit" but 20 requests hit the backend in 2 seconds.

A sliding window tracks requests within a rolling time range relative to *now*, eliminating the boundary burst problem. For a payment API this matters: a fraudster cannot exploit clock boundaries to double their allowed transaction rate.

### Sliding Window Implementation Strategy

Two common Redis-backed approaches:

1. **Sorted Set (ZSET) per client** — store each request timestamp as a member, use `ZREMRANGEBYSCORE` to drop old entries, `ZCARD` to count. Accurate but O(N) memory per client.
2. **Counter + expiry (INCR/EXPIRE)** — increment a counter key, set expiry on first write. Fast and O(1) memory but approximates a sliding window (it is actually a fixed window that resets on first request).

For a payment API where accuracy matters, we use the **ZSET approach** wrapped in a Lua script for atomicity. The Lua script executes as a single Redis command, preventing race conditions between the remove-old / count / add-new steps.

---

## Architecture

```mermaid
flowchart TD
    Client["HTTP Client\n(Customer / Attacker)"]
    MW["Rate Limit Middleware\npkg/ratelimit/middleware.go"]
    RL["SlidingWindowLimiter\npkg/ratelimit/limiter.go"]
    LUA["Lua Script\n(atomic check+record)"]
    Redis["Redis\n(ZSET per window per client)"]
    Handler["Payment Handler\ncmd/main.go"]
    Headers["Response Headers\nX-RateLimit-*"]

    Client -->|HTTP request| MW
    MW --> RL
    RL -->|EVALSHA| LUA
    LUA --> Redis
    Redis -->|allowed / denied + count| LUA
    LUA -->|result| RL
    RL -->|RateLimitResult| MW
    MW -->|429 + headers| Client
    MW -->|pass-through + headers| Handler
    Handler -->|200 response| Client
    MW --> Headers
```

### Component Responsibilities

| Component | Responsibility |
|---|---|
| `pkg/ratelimit/limiter.go` | Core sliding window logic, Redis Lua script, `Allow()` method |
| `pkg/ratelimit/middleware.go` | HTTP middleware wrapping any `http.Handler` |
| `pkg/ratelimit/config.go` | Window/limit configuration types |
| `pkg/ratelimit/metrics.go` | Counters for allowed/rejected requests per client |
| `cmd/main.go` | Wire up Redis, limiter, middleware, payment handlers |
| `web/static/` | Browser dashboard for live demo |
| `scripts/` | Demo scripts (normal user, attack simulation) |

---

## Components and Interfaces

### Limiter Interface

```go
// pkg/ratelimit/limiter.go

// RateLimitResult is returned by every Allow() call.
type RateLimitResult struct {
    Allowed   bool
    Limit     int64
    Remaining int64
    ResetAt   time.Time // when the oldest request in the window expires
}

// Limiter checks whether a client is within its rate limit.
type Limiter interface {
    Allow(ctx context.Context, clientID string) (RateLimitResult, error)
}
```

### SlidingWindowLimiter

```go
// SlidingWindowLimiter implements Limiter using Redis ZSETs + Lua.
type SlidingWindowLimiter struct {
    redis    RedisClient   // interface wrapping go-redis
    windows  []WindowConfig
    scriptSHA string       // loaded Lua script SHA
}

// WindowConfig defines one rate limit window.
type WindowConfig struct {
    Name     string        // "second" | "minute" | "hour"
    Duration time.Duration
    Limit    int64
}

func NewSlidingWindowLimiter(r RedisClient, windows []WindowConfig) (*SlidingWindowLimiter, error)
func (l *SlidingWindowLimiter) Allow(ctx context.Context, clientID string) (RateLimitResult, error)
```

`Allow()` evaluates all configured windows. If **any** window is exceeded, the request is denied. The result reflects the most-constrained window (lowest `Remaining`).

### RedisClient Interface

Thin interface over `go-redis` to allow test doubles:

```go
type RedisClient interface {
    EvalSHA(ctx context.Context, sha string, keys []string, args ...interface{}) *redis.Cmd
    ScriptLoad(ctx context.Context, script string) *redis.StringCmd
    Ping(ctx context.Context) *redis.StatusCmd
}
```

### HTTP Middleware

```go
// pkg/ratelimit/middleware.go

type Middleware struct {
    limiter    Limiter
    keyFunc    func(r *http.Request) string  // extracts client ID from request
    onRejected func(w http.ResponseWriter, r *http.Request, result RateLimitResult)
}

func NewMiddleware(l Limiter, keyFunc func(*http.Request) string) *Middleware
func (m *Middleware) Wrap(next http.Handler) http.Handler
```

`keyFunc` defaults to extracting the `X-API-Key` header, falling back to remote IP. This makes the middleware reusable for different identification strategies.

### Rate Limit Headers

Every response (allowed or rejected) includes:

| Header | Value |
|---|---|
| `X-RateLimit-Limit` | Configured limit for the most-constrained window |
| `X-RateLimit-Remaining` | Requests remaining in that window |
| `X-RateLimit-Reset` | Unix timestamp when the window resets |
| `Retry-After` | Seconds until retry is safe (only on 429) |

### Metrics Collector

```go
// pkg/ratelimit/metrics.go

type Metrics struct {
    mu       sync.RWMutex
    allowed  map[string]int64  // clientID → count
    rejected map[string]int64
}

func (m *Metrics) Record(clientID string, result RateLimitResult)
func (m *Metrics) Snapshot() MetricsSnapshot
```

Exposed via `/api/rate-limit/metrics` for the dashboard and satisfies Requirement 9.4.

---

## Data Models

### Redis Key Schema

```
rate_limit:{clientID}:{windowName}
```

Examples:
```
rate_limit:user:alice:minute   → ZSET of request timestamps (score = unix ms)
rate_limit:user:alice:hour     → ZSET of request timestamps
rate_limit:ip:192.168.1.1:second → ZSET of request timestamps
```

Each ZSET member is a unique request ID (UUID or `{timestamp}:{random}`) to handle concurrent requests at the same millisecond. The score is the Unix millisecond timestamp of the request.

### Lua Script (atomic sliding window check)

```lua
-- KEYS[1] = Redis key (e.g. rate_limit:user:alice:minute)
-- ARGV[1] = now (Unix ms, as string)
-- ARGV[2] = window duration in ms
-- ARGV[3] = limit
-- ARGV[4] = unique request ID

local key      = KEYS[1]
local now      = tonumber(ARGV[1])
local window   = tonumber(ARGV[2])
local limit    = tonumber(ARGV[3])
local req_id   = ARGV[4]
local cutoff   = now - window

-- Remove requests outside the sliding window
redis.call('ZREMRANGEBYSCORE', key, '-inf', cutoff)

-- Count current requests in window
local count = redis.call('ZCARD', key)

if count < limit then
    -- Add this request
    redis.call('ZADD', key, now, req_id)
    -- Set key expiry to window duration (auto-cleanup)
    redis.call('PEXPIRE', key, window)
    return {1, limit - count - 1}   -- {allowed=1, remaining}
else
    return {0, 0}                   -- {allowed=0, remaining=0}
end
```

The script returns `{1, remaining}` if allowed, `{0, 0}` if denied. Running as a Lua script guarantees atomicity — no other Redis command can interleave between the ZCARD and ZADD.

### RateLimitResult (Go struct)

```go
type RateLimitResult struct {
    Allowed   bool
    Limit     int64
    Remaining int64
    ResetAt   time.Time
}
```

### WindowConfig (Go struct)

```go
type WindowConfig struct {
    Name     string
    Duration time.Duration
    Limit    int64
}

// Payment API defaults (from LEARNING_PATH.md Phase 3 spec)
var PaymentAPIWindows = []WindowConfig{
    {Name: "minute", Duration: time.Minute,     Limit: 10},
    {Name: "hour",   Duration: time.Hour,        Limit: 100},
}
```

### MetricsSnapshot (Go struct)

```go
type MetricsSnapshot struct {
    Timestamp time.Time                    `json:"timestamp"`
    Clients   map[string]ClientMetrics     `json:"clients"`
}

type ClientMetrics struct {
    ClientID  string `json:"client_id"`
    Allowed   int64  `json:"allowed"`
    Rejected  int64  `json:"rejected"`
}
```

---

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*


### Property 1: Limit Enforcement

*For any* window configuration (duration D, limit N) and any client identifier, after exactly N requests are made within duration D, the (N+1)th request must be denied. Conversely, the first N requests must all be allowed.

**Validates: Requirements 3.2, 3.4**

### Property 2: Window Reset (Round-Trip)

*For any* client that has exhausted its limit within a window, once the window duration has fully elapsed, the client must be allowed to make requests again up to the configured limit — as if no prior requests had occurred.

**Validates: Requirements 3.3**

### Property 3: Concurrent Accuracy

*For any* limit N and any set of N+K concurrent requests (K ≥ 1) from the same client arriving simultaneously, exactly N requests must be allowed and K must be denied — no over-counting or under-counting due to race conditions.

**Validates: Requirements 3.5**

### Property 4: Metrics Rejection Count Invariant

*For any* sequence of requests to the rate limiter, the rejection count recorded in metrics for a given client must equal the number of `Allow()` calls that returned `Allowed=false` for that client.

**Validates: Requirements 9.4**

---

## Error Handling

### Redis Unavailable — Fail Open

When the Redis client returns an error during `Allow()`, the limiter **fails open**: it returns `RateLimitResult{Allowed: true, Remaining: -1}` and logs the error. This prevents the rate limiter from blocking legitimate payment transactions during a Redis outage.

The trade-off: during a Redis outage, rate limiting is temporarily suspended. For a payment API this is the safer choice — a brief window of unprotected traffic is preferable to blocking all payments.

```go
func (l *SlidingWindowLimiter) Allow(ctx context.Context, clientID string) (RateLimitResult, error) {
    result, err := l.checkWindows(ctx, clientID)
    if err != nil {
        log.Printf("[rate-limit] Redis error for client %s: %v — failing open", clientID, err)
        return RateLimitResult{Allowed: true, Remaining: -1}, nil
    }
    return result, nil
}
```

### Lua Script Load Failure

If `SCRIPT LOAD` fails at startup, `NewSlidingWindowLimiter` returns an error and the application should not start. This is a hard dependency — the limiter cannot function without the script SHA.

### Missing Client Identifier

If `keyFunc` returns an empty string (e.g., no API key header and no remote IP), the middleware falls back to the key `"anonymous"`. This ensures all requests are rate-limited, even malformed ones.

### Context Cancellation

If the request context is cancelled before the Redis call completes, `Allow()` returns the context error. The middleware treats this as fail-open (same as Redis error) to avoid penalising clients for server-side timeouts.

---

## Testing Strategy

### Dual Testing Approach

Both unit tests and property-based tests are required. They are complementary:

- **Unit tests** cover specific examples, integration points, and error conditions (Redis down, missing headers, 429 response shape).
- **Property tests** verify universal correctness across randomly generated inputs (any client ID, any limit, any window duration).

### Property-Based Testing Library

Use **`pgregory.net/rapid`** — a Go property-based testing library with shrinking support. It integrates with the standard `testing` package and requires no external test runner.

```bash
go get pgregory.net/rapid
```

Each property test runs a minimum of **100 iterations** (rapid's default). Tag format in comments:

```
// Feature: distributed-payment-cache, Property N: <property text>
```

### Property Test Implementations

**Property 1 — Limit Enforcement**
```go
// Feature: distributed-payment-cache, Property 1: limit enforcement
rapid.Check(t, func(t *rapid.T) {
    limit := rapid.Int64Range(1, 50).Draw(t, "limit")
    clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(t, "clientID")
    limiter := newTestLimiter(WindowConfig{Duration: time.Minute, Limit: limit})

    for i := int64(0); i < limit; i++ {
        result, _ := limiter.Allow(ctx, clientID)
        if !result.Allowed {
            t.Fatalf("request %d/%d should be allowed", i+1, limit)
        }
    }
    result, _ := limiter.Allow(ctx, clientID)
    if result.Allowed {
        t.Fatal("request limit+1 should be denied")
    }
})
```

**Property 2 — Window Reset**
```go
// Feature: distributed-payment-cache, Property 2: window reset round-trip
rapid.Check(t, func(t *rapid.T) {
    limit := rapid.Int64Range(1, 20).Draw(t, "limit")
    clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(t, "clientID")
    clock := newFakeClock()
    limiter := newTestLimiterWithClock(WindowConfig{Duration: time.Minute, Limit: limit}, clock)

    // Exhaust the limit
    for i := int64(0); i < limit; i++ {
        limiter.Allow(ctx, clientID)
    }
    // Advance past the window
    clock.Advance(time.Minute + time.Millisecond)
    // Should be allowed again
    result, _ := limiter.Allow(ctx, clientID)
    if !result.Allowed {
        t.Fatal("after window reset, request should be allowed")
    }
})
```

**Property 3 — Concurrent Accuracy**
```go
// Feature: distributed-payment-cache, Property 3: concurrent accuracy
rapid.Check(t, func(t *rapid.T) {
    limit := rapid.Int64Range(5, 20).Draw(t, "limit")
    extra := rapid.Int64Range(1, 10).Draw(t, "extra")
    clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(t, "clientID")
    limiter := newTestLimiter(WindowConfig{Duration: time.Minute, Limit: limit})

    var allowed, denied int64
    var wg sync.WaitGroup
    for i := int64(0); i < limit+extra; i++ {
        wg.Add(1)
        go func() {
            defer wg.Done()
            result, _ := limiter.Allow(ctx, clientID)
            if result.Allowed {
                atomic.AddInt64(&allowed, 1)
            } else {
                atomic.AddInt64(&denied, 1)
            }
        }()
    }
    wg.Wait()
    if allowed != limit || denied != extra {
        t.Fatalf("expected allowed=%d denied=%d, got allowed=%d denied=%d",
            limit, extra, allowed, denied)
    }
})
```

**Property 4 — Metrics Rejection Count Invariant**
```go
// Feature: distributed-payment-cache, Property 4: metrics rejection count invariant
rapid.Check(t, func(t *rapid.T) {
    limit := rapid.Int64Range(1, 10).Draw(t, "limit")
    total := rapid.Int64Range(limit, limit+20).Draw(t, "total")
    clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(t, "clientID")
    limiter, metrics := newTestLimiterWithMetrics(WindowConfig{Duration: time.Minute, Limit: limit})

    var expectedRejected int64
    for i := int64(0); i < total; i++ {
        result, _ := limiter.Allow(ctx, clientID)
        if !result.Allowed {
            expectedRejected++
        }
    }
    snap := metrics.Snapshot()
    if snap.Clients[clientID].Rejected != expectedRejected {
        t.Fatalf("metrics rejected=%d, expected=%d",
            snap.Clients[clientID].Rejected, expectedRejected)
    }
})
```

### Unit Tests (specific examples and error conditions)

- `TestAllow_RedisError_FailsOpen` — Redis returns error, Allow() returns Allowed=true
- `TestMiddleware_Sets429OnRejection` — middleware writes HTTP 429 and correct headers
- `TestMiddleware_SetsRateLimitHeaders` — allowed request has all three X-RateLimit-* headers
- `TestMiddleware_AnonymousClientFallback` — no API key header falls back to "anonymous"
- `TestHealthCheck_ReturnsRedisStatus` — health endpoint returns redis connectivity status
- `TestMultipleWindows_MostConstrainedWins` — minute limit hit before hour limit, request denied

### Test Infrastructure

A `newTestLimiter` helper creates a `SlidingWindowLimiter` backed by a real Redis instance (via `miniredis` for unit tests, real Redis for integration tests). A `FakeClock` interface allows time-travel in property tests without sleeping.

```go
// pkg/ratelimit/testhelpers_test.go
func newTestLimiter(windows ...WindowConfig) *SlidingWindowLimiter
func newTestLimiterWithClock(clock Clock, windows ...WindowConfig) *SlidingWindowLimiter
func newTestLimiterWithMetrics(windows ...WindowConfig) (*SlidingWindowLimiter, *Metrics)
```

Use `github.com/alicebob/miniredis/v2` for an in-process Redis server in tests — no Docker required for unit tests.

---

## Visual Demo Design

### Terminal Output

```
Payment API Rate Limiter — Phase 3 Demo
════════════════════════════════════════

User: Alice (ID: user:alice)   Limit: 10/min, 100/hour

  Req  Status    Remaining  Window
  ───  ────────  ─────────  ──────
   1   ✓ ALLOW       9/10   minute
   2   ✓ ALLOW       8/10   minute
  ...
  10   ✓ ALLOW       0/10   minute
  11   ✗ BLOCK       0/10   minute  ← 429 Too Many Requests

Attacker: Hacker (ID: user:hacker)
  Sent 1000 requests in 10 seconds
  Allowed:  10  (first 10 in the minute window)
  Blocked: 990  (99% blocked)
  Status: 🛡️ PROTECTED
```

### Browser Dashboard (`/rate-limit-demo`)

- Animated progress bar per client showing requests used / limit
- Color coding: green (< 50%), yellow (50–90%), red (> 90%), grey (blocked)
- Live log of recent requests with status, client ID, remaining count
- Attack simulation panel: shows blocked request count climbing in real time
- Comparison panel: "Protected API" vs "Unprotected API" request throughput

### Demo Scripts

- `scripts/normal-user.sh` — sends 10 requests/minute, all succeed
- `scripts/attack-simulation.sh` — sends 1000 requests/second, shows 99% blocked
- `scripts/multi-window.sh` — fills minute window, waits for reset, fills again

### Entry Point

```
go run phase3/cmd/main.go
# Opens: http://localhost:8083/rate-limit-demo
```

Port 8083 avoids conflicts with Phase 1 (8080) and Phase 2 (8081/8082).
