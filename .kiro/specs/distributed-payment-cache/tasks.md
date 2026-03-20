# Implementation Plan: Phase 3 — Rate Limiting for Fintech

## Overview

Implement a distributed sliding-window rate limiter for the payment API using Redis ZSETs and Lua scripts. The implementation follows TDD order: interfaces and test helpers first, then core logic, then middleware, then wiring. All code goes in `distributed-cache-fundamentals/phase3/`.

## Tasks

- [x] 1. Set up project structure and Go module
  - Create `phase3/` directory tree: `cmd/`, `pkg/ratelimit/`, `web/static/`, `scripts/`
  - Create `phase3/go.mod` with module `github.com/distributed-cache-fundamentals/phase3`
  - Add dependencies: `github.com/redis/go-redis/v9`, `pgregory.net/rapid`, `github.com/alicebob/miniredis/v2`
  - Copy or reference `phase2/docker-compose.yml` as `phase3/docker-compose.yml` (reuse same Redis service, expose port 6379)
  - _Requirements: 3.1, 3.5, 9.6_

- [x] 2. Define core types and interfaces
  - [x] 2.1 Create `pkg/ratelimit/config.go` with `WindowConfig`, `PaymentAPIWindows`, `RateLimitResult` structs
    - `WindowConfig{Name string, Duration time.Duration, Limit int64}`
    - `PaymentAPIWindows` = `[{minute, 1m, 10}, {hour, 1h, 100}]`
    - `RateLimitResult{Allowed bool, Limit int64, Remaining int64, ResetAt time.Time}`
    - _Requirements: 3.4_
  - [x] 2.2 Create `pkg/ratelimit/limiter.go` with `Limiter` interface, `RedisClient` interface, and `SlidingWindowLimiter` struct skeleton
    - `Limiter` interface: `Allow(ctx, clientID) (RateLimitResult, error)`
    - `RedisClient` interface: `EvalSHA`, `ScriptLoad`, `Ping`
    - `SlidingWindowLimiter` struct with `redis RedisClient`, `windows []WindowConfig`, `scriptSHA string`
    - `NewSlidingWindowLimiter(r RedisClient, windows []WindowConfig) (*SlidingWindowLimiter, error)`
    - _Requirements: 3.1, 3.5_

- [x] 3. Implement test helpers and fake clock
  - [x] 3.1 Create `pkg/ratelimit/clock.go` with `Clock` interface (`Now() time.Time`) and `RealClock` implementation
    - _Requirements: 3.3_
  - [x] 3.2 Create `pkg/ratelimit/testhelpers_test.go` with `newTestLimiter`, `newTestLimiterWithClock`, `newTestLimiterWithMetrics` helpers
    - Use `miniredis.RunT(t)` for in-process Redis
    - `FakeClock` with `Advance(d time.Duration)` method
    - _Requirements: 3.1, 3.5_

- [ ] 4. Implement the Lua script and `SlidingWindowLimiter.Allow()`
  - [x] 4.1 Add the Lua sliding-window script constant to `pkg/ratelimit/limiter.go`
    - Script: `ZREMRANGEBYSCORE` (drop old), `ZCARD` (count), conditional `ZADD` + `PEXPIRE`, return `{allowed, remaining}`
    - Load script SHA in `NewSlidingWindowLimiter` via `ScriptLoad`; return error if load fails
    - _Requirements: 3.1, 3.5, 3.6_
  - [x] 4.2 Implement `SlidingWindowLimiter.Allow()` — iterate all windows, call Lua via `EvalSHA`, return most-constrained result
    - Fail-open on Redis error: return `RateLimitResult{Allowed: true, Remaining: -1}` and log
    - Fall back to `"anonymous"` client ID if empty string passed
    - _Requirements: 3.1, 3.2, 3.4, 3.5, 3.6, 6.1_

  - [x] 4.3 Write property test — Property 1: Limit Enforcement
    - **Property 1: For any window config (limit N), first N requests allowed, (N+1)th denied**
    - **Validates: Requirements 3.2, 3.4**
    - Use `rapid.Int64Range(1, 50)` for limit, `rapid.StringMatching` for clientID
    - File: `pkg/ratelimit/limiter_prop_test.go`

  - [x] 4.4 Write property test — Property 2: Window Reset (Round-Trip)
    - **Property 2: After exhausting limit, advancing clock past window duration allows requests again**
    - **Validates: Requirements 3.3**
    - Use `FakeClock` and `miniredis` fast-forward (`miniredis.FastForward`)
    - File: `pkg/ratelimit/limiter_prop_test.go`

  - [x] 4.5 Write property test — Property 3: Concurrent Accuracy
    - **Property 3: N+K concurrent requests → exactly N allowed, K denied (no over/under-count)**
    - **Validates: Requirements 3.5**
    - Use `sync.WaitGroup` + `atomic.AddInt64` to count outcomes
    - File: `pkg/ratelimit/limiter_prop_test.go`

  - [x] 4.6 Write unit tests for `SlidingWindowLimiter`
    - `TestAllow_RedisError_FailsOpen` — Redis error → Allowed=true, no panic
    - `TestMultipleWindows_MostConstrainedWins` — minute limit hit before hour limit → denied
    - `TestAllow_AnonymousClientFallback` — empty clientID → uses "anonymous" key
    - File: `pkg/ratelimit/limiter_test.go`
    - _Requirements: 3.1, 3.2, 3.4, 6.1_

- [x] 5. Checkpoint — Ensure all limiter tests pass
  - Run `go test ./pkg/ratelimit/... -v` and confirm all tests green. Ask the user if questions arise.

- [ ] 6. Implement Metrics collector
  - [x] 6.1 Create `pkg/ratelimit/metrics.go` with `Metrics` struct, `Record(clientID string, result RateLimitResult)`, `Snapshot() MetricsSnapshot`
    - `MetricsSnapshot{Timestamp time.Time, Clients map[string]ClientMetrics}`
    - `ClientMetrics{ClientID string, Allowed int64, Rejected int64}`
    - Thread-safe with `sync.RWMutex`
    - _Requirements: 9.4_

  - [x] 6.2 Write property test — Property 4: Metrics Rejection Count Invariant
    - **Property 4: metrics.Rejected for a client == number of Allow() calls that returned Allowed=false**
    - **Validates: Requirements 9.4**
    - Use `newTestLimiterWithMetrics` helper; drive arbitrary total requests > limit
    - File: `pkg/ratelimit/metrics_prop_test.go`

  - [x] 6.3 Write unit tests for Metrics
    - `TestMetrics_RecordAllowed` — allowed requests increment Allowed counter
    - `TestMetrics_RecordRejected` — rejected requests increment Rejected counter
    - `TestMetrics_Snapshot_IsolatesClients` — two clients tracked independently
    - File: `pkg/ratelimit/metrics_test.go`
    - _Requirements: 9.4_

- [ ] 7. Implement HTTP middleware
  - [x] 7.1 Create `pkg/ratelimit/middleware.go` with `Middleware` struct and `Wrap(next http.Handler) http.Handler`
    - `keyFunc func(*http.Request) string` — extract `X-API-Key` header, fall back to `r.RemoteAddr`
    - On allow: set `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` headers; call `next`
    - On deny: set same headers plus `Retry-After`; write HTTP 429 with JSON body `{"error":"rate limit exceeded"}`
    - Call `metrics.Record` for every request
    - _Requirements: 3.1, 3.2, 3.6_

  - [x] 7.2 Write unit tests for middleware
    - `TestMiddleware_Sets429OnRejection` — exhausted client gets 429 + correct headers
    - `TestMiddleware_SetsRateLimitHeaders` — allowed request has all three `X-RateLimit-*` headers
    - `TestMiddleware_AnonymousClientFallback` — no API key header → falls back to IP
    - `TestMiddleware_RetryAfterOnlyOn429` — `Retry-After` absent on 200 responses
    - File: `pkg/ratelimit/middleware_test.go`
    - _Requirements: 3.1, 3.2, 3.6_

- [x] 8. Checkpoint — Ensure all middleware and metrics tests pass
  - Run `go test ./pkg/ratelimit/... -v -count=1` and confirm all tests green. Ask the user if questions arise.

- [x] 9. Implement HTTP server entry point
  - [x] 9.1 Create `cmd/main.go` — wire Redis client, `SlidingWindowLimiter` with `PaymentAPIWindows`, `Metrics`, `Middleware`
    - Register routes: `POST /api/payment` (dummy handler returning 200), `GET /api/rate-limit/metrics` (JSON snapshot), `GET /health`, `GET /rate-limit-demo` (serve static HTML)
    - Listen on port 8083
    - Log startup errors and exit on `NewSlidingWindowLimiter` failure
    - _Requirements: 3.1, 3.2, 3.4, 9.4, 9.6_
  - [x] 9.2 Implement `GET /health` handler — ping Redis, return JSON `{"status":"healthy","redis":"connected"}` or `{"status":"degraded","redis":"unavailable"}`
    - _Requirements: 9.6_

- [x] 10. Build browser dashboard
  - [x] 10.1 Create `web/static/rate-limit-demo.html` — single-file HTML/CSS/JS dashboard
    - Animated progress bar per client (green < 50%, yellow 50–90%, red > 90%, grey blocked)
    - Live request log table: timestamp, client ID, status (✓/✗), remaining
    - Attack simulation panel: shows blocked count climbing in real time
    - Polls `GET /api/rate-limit/metrics` every second via `fetch`
    - _Requirements: 3.1, 3.2, 9.4_

- [x] 11. Write demo scripts
  - [x] 11.1 Create `scripts/normal-user.sh` — sends 10 requests/minute to `POST /api/payment` with `X-API-Key: user:alice`, prints status and `X-RateLimit-Remaining` for each
    - _Requirements: 3.1, 3.2_
  - [x] 11.2 Create `scripts/attack-simulation.sh` — sends 1000 requests rapidly with `X-API-Key: user:hacker`, counts and prints allowed vs blocked totals
    - _Requirements: 3.2_

- [x] 12. Write documentation
  - [x] 12.1 Create `phase3/README.md` — quick-start (docker compose up, go run, open browser), architecture diagram (ASCII), API reference table
    - _Requirements: 3.1, 3.4, 9.6_
  - [x] 12.2 Create `phase3/THEORY_NOTES.md` — sliding window vs fixed window explanation, Lua atomicity rationale, fail-open trade-off, Redis ZSET memory model
    - _Requirements: 3.3, 3.5_
  - [x] 12.3 Create `phase3/STAKEHOLDER_SUMMARY.md` — business value, fraud prevention metrics, demo results table, industry comparison (Stripe/PayPal limits)
  - [x] 12.4 Create `phase3/DEMO_GUIDE.md` — step-by-step demo instructions, expected terminal output, dashboard walkthrough, script usage

- [x] 13. Final checkpoint — Ensure all tests pass
  - Run `go test ./... -v -count=1` from `phase3/` and confirm all tests green. Ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP
- Property tests use `pgregory.net/rapid` with minimum 100 iterations per property
- Unit tests use `github.com/alicebob/miniredis/v2` — no Docker required for `go test`
- Integration tests (real Redis) require `docker compose up -d` from `phase3/`
- Port 8083 avoids conflicts with Phase 1 (8080) and Phase 2 (8081/8082)
- Fail-open on Redis error is intentional — see design.md Error Handling section
