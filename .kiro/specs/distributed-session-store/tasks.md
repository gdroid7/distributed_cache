# Implementation Plan: Phase 4 — Distributed Session Store

## Overview

Implement a distributed session store for a banking application using Redis as the shared session backend. Sessions use sliding expiration with cryptographically random tokens and IP address binding. The implementation follows TDD order: sentinel errors → types → token generator → interfaces → test helpers → core logic → property tests → unit tests → HTTP handlers → wiring → dashboard → scripts → docs. All code goes in `distributed-cache-fundamentals/phase4/`.

## Tasks

- [~] 1. Set up project structure and Go module
  - Create `phase4/` directory tree: `cmd/`, `pkg/session/`, `web/static/`, `scripts/`
  - Create `phase4/go.mod` with module `github.com/distributed-cache-fundamentals/phase4`
  - Add dependencies: `github.com/redis/go-redis/v9`, `pgregory.net/rapid`, `github.com/alicebob/miniredis/v2`
  - Copy or reference `phase3/docker-compose.yml` as `phase4/docker-compose.yml` (reuse same Redis service, expose port 6379)
  - _Requirements: 1.1, 5.1, 5.2, 9.1_

- [~] 2. Define sentinel errors and core types
  - [~] 2.1 Create `pkg/session/errors.go` with all sentinel errors
    - `ErrSessionNotFound`, `ErrIPMismatch`, `ErrStorageUnavailable`, `ErrInvalidToken`, `ErrDeserialize`
    - _Requirements: 2.2, 2.4, 5.3, 7.4, 9.7, 9.8, 9.9_
  - [~] 2.2 Create `pkg/session/session.go` with `CreateRequest` and `SessionData` structs
    - `SessionData` fields: `SessionID`, `UserID`, `CreatedAt`, `LastActivity`, `IPAddress`, `Permissions []string`, `TTL int`
    - Initialize `Permissions` as `[]string{}` (never nil) so it serializes as `[]` not `null`
    - Include `LoginRequest` and `LoginResponse` structs for HTTP layer
    - _Requirements: 1.2, 1.4, 1.5, 7.1, 7.2, 7.5_

- [ ] 3. Implement token generator
  - [~] 3.1 Create `pkg/session/token.go` with `GenerateSessionID() (string, error)`
    - Use `crypto/rand` to read 16 bytes (128 bits of entropy)
    - Encode with `base64.RawURLEncoding` (URL-safe, no padding, ~22 chars)
    - _Requirements: 1.1, 1.7, 8.1, 8.2_

- [ ] 4. Define `SessionStore` interface and `RedisClient` interface
  - [~] 4.1 Create `pkg/session/store.go` with `SessionStore` interface and `RedisClient` interface
    - `SessionStore`: `Create`, `Validate`, `Invalidate`, `ListSessions`, `RevokeAll`
    - `RedisClient`: `Set`, `Get`, `Del`, `SAdd`, `SRem`, `SMembers`, `EvalSha`, `ScriptLoad`, `Ping`
    - Add `RedisSessionStore` struct skeleton with `redis RedisClient`, `ttl time.Duration`, `metrics *Metrics`, `validateSHA string`
    - Add `NewRedisSessionStore(r RedisClient, opts ...Option) (*RedisSessionStore, error)` — loads Lua script via `ScriptLoad`
    - _Requirements: 1.2, 2.1, 3.1, 5.2, 5.3_

- [ ] 5. Implement test helpers
  - [~] 5.1 Create `pkg/session/testhelpers_test.go` with `newTestStore`, `newTestStoreWithClock`, `newTestStoreWithMetrics`, and `randomCreateRequest`
    - Use `miniredis.RunT(t)` for in-process Redis
    - `Clock` interface with `Now() time.Time`; `FakeClock` with `Advance(d time.Duration)` method
    - `randomCreateRequest(t *rapid.T) CreateRequest` — draws random `user_id`, `ip_address`, `permissions`
    - _Requirements: 1.1, 1.2, 2.1_

- [ ] 6. Implement `RedisSessionStore` core logic
  - [~] 6.1 Implement `Create` — generate token, build `SessionData`, JSON-marshal, `SET session:{id} EX 1800`, `SADD user_sessions:{uid}`
    - Record `CreatedAt` and `LastActivity` as UTC timestamps
    - Increment `metrics.SessionsCreated`; log creation with masked token (first 8 chars)
    - Return `ErrStorageUnavailable` on Redis error
    - _Requirements: 1.1, 1.2, 1.3, 1.4, 1.5, 1.6, 8.4, 8.5_
  - [~] 6.2 Add Lua script constant and load it in `NewRedisSessionStore`
    - Script: `GET` key → decode JSON → check `ip_address` → update `last_activity` → `SET EX` → return `{1, 'ok', json}` or error codes
    - Store loaded SHA in `validateSHA` field; return error if `ScriptLoad` fails
    - _Requirements: 2.1, 2.3, 2.4, 2.5, 2.6, 4.1, 4.4_
  - [ ] 6.3 Implement `Validate` — call Lua via `EvalSha`, parse result codes, update metrics, return `SessionData` or sentinel error
    - On `not_found`: return `ErrSessionNotFound`; on `ip_mismatch`: increment `IPMismatchRejections`, return `ErrIPMismatch`
    - On Redis error: return `ErrStorageUnavailable`
    - Increment `metrics.SessionsValidated` on success
    - _Requirements: 2.1, 2.2, 2.3, 2.4, 2.5, 2.6, 5.3, 10.2_
  - [ ] 6.4 Implement `Invalidate` — `DEL session:{id}`, `SREM user_sessions:{uid}` (requires fetching `user_id` first); return success if key missing (idempotent)
    - Increment `metrics.SessionsInvalidated`; log invalidation with masked token
    - _Requirements: 3.1, 3.2, 3.3, 3.4, 3.5, 8.4_
  - [ ] 6.5 Implement `ListSessions` — `SMEMBERS user_sessions:{uid}`, filter out expired session_ids (whose `session:{id}` key is gone), remove stale ids from set
    - _Requirements: 6.1, 6.2, 6.3, 6.5_
  - [ ] 6.6 Implement `RevokeAll` — `SMEMBERS user_sessions:{uid}`, call `Invalidate` for each, `DEL user_sessions:{uid}`
    - _Requirements: 6.4_

- [ ] 7. Write property tests for session store
  - [ ] 7.1 Write property test — Property 1: Session Creation Round-Trip
    - **Property 1: For any valid CreateRequest, Create then Validate returns equivalent SessionData (user_id, ip_address, permissions, TTL=1800)**
    - **Validates: Requirements 1.2, 1.4, 1.5, 7.1, 7.2, 7.3**
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.2 Write property test — Property 2: Sliding Expiration Idempotence
    - **Property 2: Validating a session N times always results in TTL=1800 after each validation, regardless of N**
    - **Validates: Requirements 2.5, 4.1, 4.3**
    - Use `miniredis.FastForward` between validations; draw `n` from `rapid.IntRange(1, 20)`
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.3 Write property test — Property 3: IP Validation Enforcement
    - **Property 3: Presenting a different IP address to Validate returns ErrIPMismatch and leaves TTL unchanged**
    - **Validates: Requirements 2.4, 8.3**
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.4 Write property test — Property 4: Invalidation Idempotence
    - **Property 4: Calling Invalidate on an already-invalidated or non-existent token always returns success**
    - **Validates: Requirements 3.5**
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.5 Write property test — Property 5: Token Uniqueness
    - **Property 5: N concurrent calls to GenerateSessionID produce N distinct tokens**
    - **Validates: Requirements 1.7, 8.2**
    - Draw `n` from `rapid.IntRange(2, 1000)`; use a map to detect duplicates
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.6 Write property test — Property 6: Index Consistency Invariant
    - **Property 6: After any sequence of Create and Invalidate operations, ListSessions count equals created-minus-invalidated**
    - **Validates: Requirements 1.3, 3.2, 6.1, 6.2, 6.5**
    - File: `pkg/session/store_prop_test.go`
  - [ ] 7.7 Write property test — Property 7: RevokeAll Clears All Sessions
    - **Property 7: After RevokeAll, all N sessions return ErrSessionNotFound and ListSessions returns empty**
    - **Validates: Requirements 6.4**
    - File: `pkg/session/store_prop_test.go`

- [ ] 8. Write unit tests for session store
  - [ ] 8.1 Write unit tests in `pkg/session/store_test.go`
    - `TestCreate_MissingUserID_Returns400` — empty user_id returns error
    - `TestValidate_ExpiredSession_Returns401` — `miniredis.FastForward` past TTL, validate returns `ErrSessionNotFound`
    - `TestInvalidate_ThenValidate_Returns401` — logout then validate returns `ErrSessionNotFound`
    - `TestRevokeAll_ClearsIndex` — create 3 sessions, revoke all, `ListSessions` returns empty
    - `TestPermissions_EmptyList_SerializesAsArray` — empty permissions marshals to `[]` not `null`
    - _Requirements: 1.2, 2.2, 3.4, 6.4, 7.5_

- [ ] 9. Checkpoint — Ensure all session store tests pass
  - Run `go test ./pkg/session/... -v -count=1` and confirm all tests green. Ask the user if questions arise.

- [ ] 10. Implement Metrics
  - [ ] 10.1 Create `pkg/session/metrics.go` with `Metrics` struct and `Snapshot() MetricsSnapshot`
    - Fields: `SessionsCreated`, `SessionsValidated`, `SessionsExpired`, `SessionsInvalidated`, `IPMismatchRejections int64`
    - `MetricsSnapshot` adds `Timestamp time.Time` and `ActiveSessions int64`
    - Thread-safe with `sync.RWMutex`; atomic increment helpers
    - _Requirements: 10.1, 10.2, 10.3_
  - [ ] 10.2 Write property test — Property 10: IP Mismatch Counter Invariant
    - **Property 10: ip_mismatch_rejections counter equals the number of Validate calls that returned ErrIPMismatch**
    - **Validates: Requirements 10.2**
    - File: `pkg/session/metrics_prop_test.go`
  - [ ] 10.3 Write unit tests for Metrics in `pkg/session/metrics_test.go`
    - `TestMetrics_Endpoint_ReturnsAllFields` — snapshot JSON contains all required counter fields
    - _Requirements: 10.1_

- [ ] 11. Write property test for serialization
  - [ ] 11.1 Write property test — Property 9: Serialization Round-Trip
    - **Property 9: For any valid SessionData, json.Marshal then json.Unmarshal produces an equivalent struct**
    - **Validates: Requirements 7.3**
    - File: `pkg/session/store_prop_test.go`

- [ ] 12. Implement HTTP server entry point
  - [ ] 12.1 Create `cmd/main.go` — wire Redis client, `NewRedisSessionStore`, `Metrics`, HTTP handlers
    - Register routes: `POST /api/session/login`, `GET /api/session/validate`, `POST /api/session/logout`, `GET /api/session/user/{user_id}`, `DELETE /api/session/user/{user_id}`, `GET /api/session/metrics`, `GET /health`, `GET /session-demo` (static file server)
    - Listen on port 8084; log startup errors and exit on `NewRedisSessionStore` failure
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6_
  - [ ] 12.2 Implement `loginHandler` — decode `LoginRequest`, call `store.Create`, return `LoginResponse{SessionID, ExpiresAt}` or HTTP 400
    - _Requirements: 9.1, 9.7_
  - [ ] 12.3 Implement `validateHandler` — extract `Authorization: Bearer <token>` header, call `store.Validate`, return `SessionData` JSON or 400/401/403/503
    - _Requirements: 9.2, 9.7, 9.8, 9.9_
  - [ ] 12.4 Implement `logoutHandler` — extract token, call `store.Invalidate`, return 200 or 400/503
    - _Requirements: 9.3_
  - [ ] 12.5 Implement `listSessionsHandler` and `revokeAllHandler` — path param `{user_id}`, call `store.ListSessions` / `store.RevokeAll`
    - _Requirements: 9.4, 9.5_
  - [ ] 12.6 Implement `metricsHandler` — call `metrics.Snapshot()`, return JSON; implement `healthHandler` — ping Redis, return 200 or 503
    - _Requirements: 9.6, 10.1, 10.4_
  - [ ] 12.7 Write unit tests for HTTP handlers in `pkg/session/store_test.go`
    - `TestValidate_MissingAuthHeader_Returns400` — no Authorization header returns HTTP 400
    - `TestHealthCheck_RedisDown_Returns503` — stop miniredis, health returns 503
    - `TestTokenMasking_LogsOnlyFirst8Chars` — log output contains masked token format
    - _Requirements: 9.2, 9.6, 8.4_

- [ ] 13. Checkpoint — Ensure all tests pass
  - Run `go test ./... -v -count=1` from `phase4/` and confirm all tests green. Ask the user if questions arise.

- [ ] 14. Build browser dashboard
  - [ ] 14.1 Create `web/static/session-demo.html` — single-file HTML/CSS/JS dashboard
    - Session creation panel: input fields for user_id, ip_address, permissions; calls `POST /api/session/login`
    - Active sessions table: lists sessions per user, with validate and logout buttons
    - Metrics panel: polls `GET /api/session/metrics` every second, displays all counters
    - Attack simulation panel: sends validate requests with wrong IP, shows ip_mismatch_rejections climbing
    - _Requirements: 9.1, 9.2, 9.3, 10.1_

- [ ] 15. Write demo scripts
  - [ ] 15.1 Create `scripts/demo-login.sh` — creates a session via `POST /api/session/login`, validates it, then logs out; prints session_id, expires_at, and validation result
    - _Requirements: 9.1, 9.2, 9.3_
  - [ ] 15.2 Create `scripts/demo-attack.sh` — creates a session then sends 50 validate requests with a different IP address; counts and prints allowed vs ip_mismatch totals
    - _Requirements: 2.4, 8.3, 10.2_

- [ ] 16. Write documentation
  - [ ] 16.1 Create `phase4/README.md` — quick-start (docker compose up, go run, open browser), architecture diagram (ASCII), API reference table, Redis key schema
    - _Requirements: 9.1, 9.2, 9.3, 9.4, 9.5, 9.6_
  - [ ] 16.2 Create `phase4/THEORY_NOTES.md` — sliding expiration vs absolute expiration, Lua atomicity rationale for validate+extend, fail-closed security policy, IP binding trade-offs, lazy index cleanup
    - _Requirements: 2.5, 4.1, 4.4, 5.3, 6.5_
  - [ ] 16.3 Create `phase4/STAKEHOLDER_SUMMARY.md` — business value of distributed sessions, security properties (token entropy, IP binding), demo results, comparison with cookie-based sessions
  - [ ] 16.4 Create `phase4/DEMO_GUIDE.md` — step-by-step demo instructions, expected terminal output, dashboard walkthrough, attack simulation walkthrough

- [ ] 17. Final checkpoint — Ensure all tests pass
  - Run `go test ./... -v -count=1` from `phase4/` and confirm all tests green. Ask the user if questions arise.

## Notes

- Tasks marked with `*` are optional and can be skipped for a faster MVP
- Property tests use `pgregory.net/rapid` with minimum 100 iterations per property
- Unit tests use `github.com/alicebob/miniredis/v2` — no Docker required for `go test`
- Integration tests (real Redis) require `docker compose up -d` from `phase4/`
- Port 8084 avoids conflicts with Phase 1 (8080), Phase 2 (8081/8082), and Phase 3 (8083)
- Fail-closed on Redis error is intentional — see design.md Error Handling section (opposite of Phase 3 fail-open)
- The Lua script guarantees atomic read-modify-write for validate+extend; no separate EXPIRE call needed
- `user_sessions:{user_id}` has no TTL — stale entries are cleaned up lazily in `ListSessions`
