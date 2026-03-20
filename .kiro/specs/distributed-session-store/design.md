# Design Document: Phase 4 — Distributed Session Store

## Overview

Phase 4 implements a **Distributed Session Store** for a banking application. The system manages user sessions across multiple application servers using Redis as the shared session backend. Sessions use **sliding expiration** — each successful validation resets the 30-minute inactivity timer — and are secured with cryptographically random tokens and IP address binding to prevent session hijacking.

This phase builds directly on Phase 2 (Redis-backed distributed cache) and Phase 3 (sliding window rate limiter), applying the same Redis-first, multi-server architecture to stateful session management.

### Why Redis for Session Storage

HTTP is stateless. Traditional approaches store session state in-process (sticky sessions) or in a database. In-process storage breaks horizontal scaling — a user routed to a different server loses their session. Database storage works but adds query overhead and schema complexity.

Redis is the right tool here:
- **Sub-millisecond reads/writes** — session validation on every request must be fast
- **Native TTL support** — Redis expires keys automatically, no background cleanup job needed
- **Atomic operations** — `SET`, `EXPIRE`, and Lua scripts prevent race conditions during TTL extension
- **Shared across servers** — any application instance reads the same session state

### Sliding Expiration vs. Absolute Expiration

Absolute expiration (fixed TTL from creation) logs users out mid-transaction if they take longer than the TTL. Sliding expiration resets the TTL on every validated request, so the session stays alive as long as the user is active. For a banking app where a user might spend 20 minutes reviewing a transfer, sliding expiration is the correct policy.

The implementation uses Redis `EXPIRE` (or `EXPIREAT`) called atomically with the session data update via a Lua script, ensuring the TTL reset and data update are a single atomic operation.

---

## Architecture

```mermaid
flowchart TD
    Client["HTTP Client\n(Browser / Mobile App)"]
    API["HTTP API\ncmd/main.go :8084"]
    SS["SessionStore\npkg/session/store.go"]
    LUA["Lua Script\n(atomic validate+extend)"]
    Redis["Redis\nsession:{id} + user_sessions:{uid}"]
    Metrics["Metrics\npkg/session/metrics.go"]
    Dashboard["Browser Dashboard\n/session-demo"]

    Client -->|POST /api/session/login| API
    Client -->|GET /api/session/validate| API
    Client -->|POST /api/session/logout| API
    API --> SS
    SS -->|EVALSHA / SET / DEL / SADD / SREM| LUA
    LUA --> Redis
    Redis -->|Session_Data JSON / TTL| LUA
    LUA -->|result| SS
    SS --> Metrics
    API -->|GET /api/session/metrics| Metrics
    Client -->|GET /session-demo| Dashboard
```

### Component Responsibilities

| Component | Responsibility |
|---|---|
| `pkg/session/store.go` | Core session lifecycle: Create, Validate, Invalidate, ListSessions, RevokeAll |
| `pkg/session/session.go` | `SessionData` struct, JSON serialization/deserialization, Pretty_Printer |
| `pkg/session/token.go` | Session_ID generation using `crypto/rand`, base64url encoding |
| `pkg/session/metrics.go` | In-memory counters for sessions_created, validated, expired, invalidated, ip_mismatch_rejections |
| `cmd/main.go` | Wire up Redis, SessionStore, HTTP handlers, static file server |
| `web/static/` | Browser dashboard HTML/JS for live session demo |

---

## Components and Interfaces

### SessionStore Interface

```go
// pkg/session/store.go

// SessionStore manages the full session lifecycle.
type SessionStore interface {
    Create(ctx context.Context, req CreateRequest) (*SessionData, error)
    Validate(ctx context.Context, token, ipAddress string) (*SessionData, error)
    Invalidate(ctx context.Context, token string) error
    ListSessions(ctx context.Context, userID string) ([]string, error)
    RevokeAll(ctx context.Context, userID string) error
}
```

### CreateRequest and SessionData

```go
// pkg/session/session.go

type CreateRequest struct {
    UserID      string   `json:"user_id"`
    IPAddress   string   `json:"ip_address"`
    Permissions []string `json:"permissions"`
}

type SessionData struct {
    SessionID    string    `json:"session_id"`
    UserID       string    `json:"user_id"`
    CreatedAt    time.Time `json:"created_at"`
    LastActivity time.Time `json:"last_activity"`
    IPAddress    string    `json:"ip_address"`
    Permissions  []string  `json:"permissions"`
    TTL          int       `json:"ttl"`
}
```

`Permissions` is always initialized as `[]string{}` (never nil) so it serializes as `[]` rather than `null`.

### RedisSessionStore

```go
// pkg/session/store.go

type RedisSessionStore struct {
    redis       RedisClient
    ttl         time.Duration  // default: 1800 seconds
    metrics     *Metrics
    validateSHA string         // loaded Lua script SHA for atomic validate+extend
}

func NewRedisSessionStore(r RedisClient, opts ...Option) (*RedisSessionStore, error)
func (s *RedisSessionStore) Create(ctx context.Context, req CreateRequest) (*SessionData, error)
func (s *RedisSessionStore) Validate(ctx context.Context, token, ipAddress string) (*SessionData, error)
func (s *RedisSessionStore) Invalidate(ctx context.Context, token string) error
func (s *RedisSessionStore) ListSessions(ctx context.Context, userID string) ([]string, error)
func (s *RedisSessionStore) RevokeAll(ctx context.Context, userID string) error
```

### RedisClient Interface

Thin interface over `go-redis/v9` to allow test doubles (same pattern as Phase 3):

```go
// pkg/session/store.go

type RedisClient interface {
    Set(ctx context.Context, key string, value any, expiration time.Duration) *redis.StatusCmd
    Get(ctx context.Context, key string) *redis.StringCmd
    Del(ctx context.Context, keys ...string) *redis.IntCmd
    SAdd(ctx context.Context, key string, members ...any) *redis.IntCmd
    SRem(ctx context.Context, key string, members ...any) *redis.IntCmd
    SMembers(ctx context.Context, key string) *redis.StringSliceCmd
    EvalSha(ctx context.Context, sha string, keys []string, args ...any) *redis.Cmd
    ScriptLoad(ctx context.Context, script string) *redis.StringCmd
    Ping(ctx context.Context) *redis.StatusCmd
}
```

### Token Generator

```go
// pkg/session/token.go

// GenerateSessionID creates a cryptographically random, URL-safe session token.
// Uses crypto/rand for 128 bits (16 bytes) of entropy, base64url-encoded (no padding).
func GenerateSessionID() (string, error)
```

The output is 22 characters of base64url (16 bytes × 8 bits / 6 bits per char ≈ 22 chars). The token is safe for use in HTTP headers and URLs without escaping.

### Metrics

```go
// pkg/session/metrics.go

type Metrics struct {
    mu                   sync.RWMutex
    SessionsCreated      int64
    SessionsValidated    int64
    SessionsExpired      int64
    SessionsInvalidated  int64
    IPMismatchRejections int64
}

func (m *Metrics) Snapshot() MetricsSnapshot
```

### HTTP Handlers (cmd/main.go)

| Method | Path | Handler |
|---|---|---|
| `POST` | `/api/session/login` | `loginHandler` — calls `store.Create` |
| `GET` | `/api/session/validate` | `validateHandler` — reads `Authorization: Bearer`, calls `store.Validate` |
| `POST` | `/api/session/logout` | `logoutHandler` — calls `store.Invalidate` |
| `GET` | `/api/session/user/{user_id}` | `listSessionsHandler` — calls `store.ListSessions` |
| `DELETE` | `/api/session/user/{user_id}` | `revokeAllHandler` — calls `store.RevokeAll` |
| `GET` | `/api/session/metrics` | `metricsHandler` — returns `metrics.Snapshot()` |
| `GET` | `/health` | `healthHandler` — pings Redis |
| `GET` | `/session-demo` | static file server |

---

## Data Models

### Redis Key Schema

```
session:{session_id}        → JSON SessionData (TTL: 1800s, sliding)
user_sessions:{user_id}     → Redis Set of active session_ids (no TTL — managed explicitly)
```

Examples:
```
session:dGhpcyBpcyBhIHRlc3Q   → {"session_id":"dGhpcyBpcyBhIHRlc3Q","user_id":"u42",...}
user_sessions:u42              → {"dGhpcyBpcyBhIHRlc3Q", "YW5vdGhlcnRva2Vu"}
```

The `user_sessions:{user_id}` set has **no TTL** — it is managed explicitly. Sessions are added on creation and removed on invalidation. Expired sessions (TTL hit zero) are cleaned up lazily: `ListSessions` filters out any session_id whose `session:{id}` key no longer exists in Redis.

### SessionData JSON (canonical form)

```json
{
  "session_id":    "dGhpcyBpcyBhIHRlc3Q",
  "user_id":       "u42",
  "created_at":    "2024-01-15T10:30:00Z",
  "last_activity": "2024-01-15T10:45:00Z",
  "ip_address":    "192.168.1.100",
  "permissions":   ["view_balance", "transfer"],
  "ttl":           1800
}
```

All timestamps are UTC (RFC3339 format). `permissions` is always a JSON array, never `null`.

### Lua Script — Atomic Validate + Extend

The validate operation must atomically: (1) read session data, (2) check IP, (3) update `last_activity`, (4) reset TTL. Without atomicity, two concurrent requests could both read stale `last_activity` and one update would be lost.

```lua
-- KEYS[1] = session:{session_id}
-- ARGV[1] = requesting IP address
-- ARGV[2] = new last_activity timestamp (RFC3339)
-- ARGV[3] = TTL in seconds (1800)

local data = redis.call('GET', KEYS[1])
if not data then
    return {0, 'not_found', ''}
end

local session = cjson.decode(data)

if session['ip_address'] ~= ARGV[1] then
    return {0, 'ip_mismatch', ''}
end

session['last_activity'] = ARGV[2]
session['ttl'] = tonumber(ARGV[3])

local updated = cjson.encode(session)
redis.call('SET', KEYS[1], updated, 'EX', tonumber(ARGV[3]))

return {1, 'ok', updated}
```

Returns `{1, 'ok', json}` on success, `{0, 'not_found', ''}` if key missing, `{0, 'ip_mismatch', ''}` on IP check failure. The Lua script guarantees the read-modify-write is atomic.

### Go Structs

```go
// LoginRequest / LoginResponse
type LoginRequest struct {
    UserID      string   `json:"user_id"`
    IPAddress   string   `json:"ip_address"`
    Permissions []string `json:"permissions"`
}

type LoginResponse struct {
    SessionID string    `json:"session_id"`
    ExpiresAt time.Time `json:"expires_at"`
}

// MetricsSnapshot
type MetricsSnapshot struct {
    Timestamp            time.Time `json:"timestamp"`
    SessionsCreated      int64     `json:"sessions_created"`
    SessionsValidated    int64     `json:"sessions_validated"`
    SessionsExpired      int64     `json:"sessions_expired"`
    SessionsInvalidated  int64     `json:"sessions_invalidated"`
    IPMismatchRejections int64     `json:"ip_mismatch_rejections"`
    ActiveSessions       int64     `json:"active_sessions"`
}
```

---

## Correctness Properties

*A property is a characteristic or behavior that should hold true across all valid executions of a system — essentially, a formal statement about what the system should do. Properties serve as the bridge between human-readable specifications and machine-verifiable correctness guarantees.*

### Property 1: Session Creation Round-Trip

*For any* valid `CreateRequest` (any user_id, ip_address, and permissions list), creating a session and then immediately validating with the same token and IP address should return a `SessionData` struct with fields equivalent to those provided at creation time (user_id, ip_address, permissions, and a TTL of 1800).

**Validates: Requirements 1.2, 1.4, 1.5, 7.1, 7.2, 7.3**

### Property 2: Sliding Expiration Idempotence

*For any* valid session and any N ≥ 1, validating the session N times in sequence should result in a TTL of exactly 1800 seconds after each validation, regardless of N.

**Validates: Requirements 2.5, 4.1, 4.3**

### Property 3: IP Validation Enforcement

*For any* valid session created with IP address A, presenting a different IP address B (where B ≠ A) to `Validate` should return an IP mismatch error and leave the session TTL unchanged.

**Validates: Requirements 2.4, 8.3**

### Property 4: Invalidation Idempotence

*For any* session token (whether it exists in Redis or not), calling `Invalidate` should always return success — the second and subsequent calls to `Invalidate` on the same token must not return an error.

**Validates: Requirements 3.5**

### Property 5: Token Uniqueness

*For any* N concurrent calls to `GenerateSessionID`, all N returned tokens should be distinct (no two tokens are equal).

**Validates: Requirements 1.7, 8.2**

### Property 6: Index Consistency Invariant

*For any* sequence of `Create` and `Invalidate` operations on sessions for a given user_id, the count of session_ids returned by `ListSessions` should equal the number of sessions that were created but not yet invalidated or expired.

**Validates: Requirements 1.3, 3.2, 6.1, 6.2, 6.5**

### Property 7: RevokeAll Clears All Sessions

*For any* user with N active sessions, calling `RevokeAll` should result in all N sessions being invalidated (each returning not-found on subsequent `Validate`) and `ListSessions` returning an empty list.

**Validates: Requirements 6.4**

### Property 8: Redis Unavailable Returns Error

*For any* operation (Create, Validate, Invalidate) when the Redis backend is unavailable, the `SessionStore` should return a non-nil error rather than silently succeeding or panicking.

**Validates: Requirements 5.3**

### Property 9: Serialization Round-Trip

*For any* valid `SessionData` struct (with any combination of user_id, permissions, timestamps), serializing to JSON and then deserializing should produce a struct equivalent to the original.

**Validates: Requirements 7.3**

### Property 10: IP Mismatch Counter Invariant

*For any* sequence of `Validate` calls, the `ip_mismatch_rejections` counter in metrics should equal the number of `Validate` calls that returned an IP mismatch error.

**Validates: Requirements 10.2**

---

## Error Handling

### Sentinel Errors

```go
// pkg/session/errors.go
var (
    ErrSessionNotFound    = errors.New("session: not found or expired")
    ErrIPMismatch         = errors.New("session: IP address mismatch")
    ErrStorageUnavailable = errors.New("session: storage unavailable")
    ErrInvalidToken       = errors.New("session: invalid token format")
    ErrDeserialize        = errors.New("session: failed to deserialize session data")
)
```

### HTTP Status Mapping

| Error | HTTP Status |
|---|---|
| `ErrSessionNotFound` | 401 Unauthorized |
| `ErrIPMismatch` | 403 Forbidden |
| `ErrStorageUnavailable` | 503 Service Unavailable |
| `ErrInvalidToken` | 400 Bad Request |
| Missing required field | 400 Bad Request |

### Redis Unavailable — Fail Closed

Unlike the rate limiter (which fails open to avoid blocking payments), the session store **fails closed**: when Redis is unavailable, all operations return `ErrStorageUnavailable`. This is the correct policy for authentication — silently allowing unauthenticated requests during a Redis outage would be a security vulnerability.

```go
func (s *RedisSessionStore) Validate(ctx context.Context, token, ip string) (*SessionData, error) {
    result, err := s.redis.EvalSha(ctx, s.validateSHA, ...)
    if err != nil {
        return nil, fmt.Errorf("%w: %v", ErrStorageUnavailable, err)
    }
    // ...
}
```

### Malformed JSON in Redis

If `GET session:{id}` returns data that fails JSON deserialization, the store returns `ErrDeserialize` and logs the affected session_id (masked: first 8 chars only). The session is treated as invalid.

### Token Logging — Partial Masking

All log lines that reference a session token show only the first 8 characters:

```go
func maskToken(token string) string {
    if len(token) <= 8 {
        return token
    }
    return token[:8] + "..."
}
```

### Lazy Index Cleanup

When `ListSessions` reads `user_sessions:{user_id}`, some session_ids may have expired (their `session:{id}` key is gone). The store filters these out and removes them from the set in a background cleanup step, keeping the index eventually consistent.

---

## Testing Strategy

### Dual Testing Approach

Both unit tests and property-based tests are required and complementary:

- **Unit tests** cover specific examples, HTTP handler behavior, error conditions, and integration points
- **Property tests** verify universal correctness across randomly generated inputs

Unit tests should be focused — avoid writing a unit test for every code path when a property test already covers the general case.

### Property-Based Testing Library

Use **`pgregory.net/rapid`** — same library as Phase 3. Integrates with the standard `testing` package, supports shrinking, no external runner needed.

```bash
go get pgregory.net/rapid
```

Each property test runs a minimum of **100 iterations**. Tag format:

```
// Feature: distributed-session-store, Property N: <property text>
```

### Test Infrastructure

Use **`github.com/alicebob/miniredis/v2`** for an in-process Redis server — no Docker required for unit/property tests. A `FakeClock` interface allows time-travel for TTL expiration tests.

```go
// pkg/session/testhelpers_test.go
func newTestStore(t *testing.T) (*RedisSessionStore, *miniredis.Miniredis)
func newTestStoreWithClock(t *testing.T, clock Clock) (*RedisSessionStore, *miniredis.Miniredis)
func randomCreateRequest(t *rapid.T) CreateRequest
```

### Property Test Implementations

**Property 1 — Session Creation Round-Trip**
```go
// Feature: distributed-session-store, Property 1: session creation round-trip
rapid.Check(t, func(t *rapid.T) {
    req := randomCreateRequest(t)
    store, _ := newTestStore(t)

    data, err := store.Create(ctx, req)
    if err != nil { t.Fatal(err) }

    validated, err := store.Validate(ctx, data.SessionID, req.IPAddress)
    if err != nil { t.Fatal(err) }

    if validated.UserID != req.UserID { t.Fatalf("user_id mismatch") }
    if validated.IPAddress != req.IPAddress { t.Fatalf("ip_address mismatch") }
    if !slices.Equal(validated.Permissions, req.Permissions) { t.Fatalf("permissions mismatch") }
    if validated.TTL != 1800 { t.Fatalf("ttl should be 1800, got %d", validated.TTL) }
})
```

**Property 2 — Sliding Expiration Idempotence**
```go
// Feature: distributed-session-store, Property 2: sliding expiration idempotence
rapid.Check(t, func(t *rapid.T) {
    n := rapid.IntRange(1, 20).Draw(t, "n")
    store, mr := newTestStore(t)
    data, _ := store.Create(ctx, randomCreateRequest(t))

    for i := 0; i < n; i++ {
        mr.FastForward(30 * time.Second) // advance time between validations
        result, err := store.Validate(ctx, data.SessionID, data.IPAddress)
        if err != nil { t.Fatal(err) }
        if result.TTL != 1800 { t.Fatalf("TTL should be 1800 after extension %d, got %d", i+1, result.TTL) }
    }
})
```

**Property 3 — IP Validation Enforcement**
```go
// Feature: distributed-session-store, Property 3: IP validation enforcement
rapid.Check(t, func(t *rapid.T) {
    req := randomCreateRequest(t)
    differentIP := rapid.StringMatching(`\d+\.\d+\.\d+\.\d+`).Draw(t, "differentIP")
    if differentIP == req.IPAddress { return } // skip if same IP drawn

    store, mr := newTestStore(t)
    data, _ := store.Create(ctx, req)
    ttlBefore := mr.TTL("session:" + data.SessionID)

    _, err := store.Validate(ctx, data.SessionID, differentIP)
    if !errors.Is(err, ErrIPMismatch) { t.Fatalf("expected ErrIPMismatch, got %v", err) }

    ttlAfter := mr.TTL("session:" + data.SessionID)
    if ttlAfter != ttlBefore { t.Fatal("TTL should not change on IP mismatch") }
})
```

**Property 4 — Invalidation Idempotence**
```go
// Feature: distributed-session-store, Property 4: invalidation idempotence
rapid.Check(t, func(t *rapid.T) {
    store, _ := newTestStore(t)
    data, _ := store.Create(ctx, randomCreateRequest(t))

    if err := store.Invalidate(ctx, data.SessionID); err != nil {
        t.Fatalf("first invalidation failed: %v", err)
    }
    if err := store.Invalidate(ctx, data.SessionID); err != nil {
        t.Fatalf("second invalidation should succeed, got: %v", err)
    }
    // Also test with a token that never existed
    fakeToken := rapid.StringMatching(`[A-Za-z0-9_-]{22}`).Draw(t, "fakeToken")
    if err := store.Invalidate(ctx, fakeToken); err != nil {
        t.Fatalf("invalidating non-existent token should succeed, got: %v", err)
    }
})
```

**Property 5 — Token Uniqueness**
```go
// Feature: distributed-session-store, Property 5: token uniqueness
rapid.Check(t, func(t *rapid.T) {
    n := rapid.IntRange(2, 1000).Draw(t, "n")
    seen := make(map[string]struct{}, n)
    for i := 0; i < n; i++ {
        token, err := GenerateSessionID()
        if err != nil { t.Fatal(err) }
        if _, exists := seen[token]; exists {
            t.Fatalf("duplicate token generated at iteration %d", i)
        }
        seen[token] = struct{}{}
    }
})
```

**Property 6 — Index Consistency Invariant**
```go
// Feature: distributed-session-store, Property 6: index consistency invariant
rapid.Check(t, func(t *rapid.T) {
    store, _ := newTestStore(t)
    userID := rapid.StringMatching(`user:[a-z]{4,8}`).Draw(t, "userID")
    n := rapid.IntRange(1, 10).Draw(t, "n")

    var tokens []string
    for i := 0; i < n; i++ {
        data, _ := store.Create(ctx, CreateRequest{UserID: userID, IPAddress: "1.2.3.4", Permissions: []string{}})
        tokens = append(tokens, data.SessionID)
    }

    // Invalidate a random subset
    toInvalidate := rapid.IntRange(0, n).Draw(t, "toInvalidate")
    for i := 0; i < toInvalidate; i++ {
        store.Invalidate(ctx, tokens[i])
    }

    sessions, _ := store.ListSessions(ctx, userID)
    expected := n - toInvalidate
    if len(sessions) != expected {
        t.Fatalf("index has %d sessions, expected %d", len(sessions), expected)
    }
})
```

**Property 9 — Serialization Round-Trip**
```go
// Feature: distributed-session-store, Property 9: serialization round-trip
rapid.Check(t, func(t *rapid.T) {
    original := SessionData{
        SessionID:    rapid.StringMatching(`[A-Za-z0-9_-]{22}`).Draw(t, "id"),
        UserID:       rapid.StringMatching(`user:[a-z]{4,8}`).Draw(t, "uid"),
        CreatedAt:    time.Now().UTC().Truncate(time.Second),
        LastActivity: time.Now().UTC().Truncate(time.Second),
        IPAddress:    rapid.StringMatching(`\d+\.\d+\.\d+\.\d+`).Draw(t, "ip"),
        Permissions:  rapid.SliceOf(rapid.StringMatching(`[a-z_]{4,20}`)).Draw(t, "perms"),
        TTL:          1800,
    }
    if original.Permissions == nil {
        original.Permissions = []string{}
    }

    data, err := json.Marshal(original)
    if err != nil { t.Fatal(err) }

    var restored SessionData
    if err := json.Unmarshal(data, &restored); err != nil { t.Fatal(err) }

    if !reflect.DeepEqual(original, restored) {
        t.Fatalf("round-trip mismatch:\n  original: %+v\n  restored: %+v", original, restored)
    }
})
```

**Property 10 — IP Mismatch Counter Invariant**
```go
// Feature: distributed-session-store, Property 10: IP mismatch counter invariant
rapid.Check(t, func(t *rapid.T) {
    store, metrics := newTestStoreWithMetrics(t)
    n := rapid.IntRange(1, 20).Draw(t, "n")
    data, _ := store.Create(ctx, CreateRequest{UserID: "u1", IPAddress: "1.2.3.4", Permissions: []string{}})

    var expectedMismatches int64
    for i := 0; i < n; i++ {
        ip := rapid.StringMatching(`\d+\.\d+\.\d+\.\d+`).Draw(t, fmt.Sprintf("ip%d", i))
        _, err := store.Validate(ctx, data.SessionID, ip)
        if errors.Is(err, ErrIPMismatch) {
            expectedMismatches++
        }
    }

    snap := metrics.Snapshot()
    if snap.IPMismatchRejections != expectedMismatches {
        t.Fatalf("metrics ip_mismatch=%d, expected=%d", snap.IPMismatchRejections, expectedMismatches)
    }
})
```

### Unit Tests (specific examples and error conditions)

- `TestCreate_MissingUserID_Returns400` — login with empty user_id returns HTTP 400
- `TestValidate_ExpiredSession_Returns401` — miniredis FastForward past TTL, validate returns 401
- `TestValidate_MissingAuthHeader_Returns400` — no Authorization header returns HTTP 400
- `TestInvalidate_ThenValidate_Returns401` — logout then validate returns 401
- `TestRevokeAll_ClearsIndex` — create 3 sessions, revoke all, list returns empty
- `TestHealthCheck_RedisDown_Returns503` — stop miniredis, health returns 503
- `TestPermissions_EmptyList_SerializesAsArray` — empty permissions → `[]` not `null`
- `TestMetrics_Endpoint_ReturnsAllFields` — metrics JSON contains all required counter fields
- `TestTokenMasking_LogsOnlyFirst8Chars` — log output contains masked token format

