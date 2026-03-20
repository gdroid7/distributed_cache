# Requirements Document

## Introduction

Phase 4 of the distributed cache learning path implements a **Distributed Session Store** for a banking application. The system manages user sessions across multiple application servers using Redis as the shared session backend. Sessions use sliding expiration — each user action resets the 30-minute inactivity timer — and are secured with cryptographically random tokens and IP address validation to prevent session hijacking.

This phase builds directly on Phase 2 (Redis-backed distributed cache) and Phase 3 (sliding window rate limiter), applying the same Redis-first, multi-server architecture to stateful session management.

## Glossary

- **Session_Store**: The component responsible for creating, validating, extending, and invalidating sessions in Redis
- **Session**: A server-side record associating an authenticated user with a unique token, stored in Redis with a TTL
- **Session_ID**: A cryptographically random, URL-safe token (128-bit entropy, base64url-encoded) that uniquely identifies a session
- **Session_Data**: The JSON-serialized payload stored at `session:{session_id}` in Redis, containing user_id, created_at, last_activity, ip_address, permissions, and ttl
- **TTL**: Time-to-live in seconds; the session expires after this many seconds of inactivity (default: 1800 seconds / 30 minutes)
- **Sliding_Expiration**: The policy of resetting the TTL to its full value on every validated request, so the session stays alive as long as the user is active
- **Redis_Backend**: The Redis instance used as the shared session storage layer, accessible from all application servers
- **User_Sessions_Index**: The Redis Set stored at `user_sessions:{user_id}` that tracks all active Session_IDs for a given user
- **IP_Validation**: The security check that compares the IP address in the stored Session_Data against the IP address of the incoming request
- **Session_Token**: Synonym for Session_ID when used in the context of the HTTP `Authorization: Bearer <token>` header or cookie
- **Permission**: A string label (e.g., `view_balance`, `transfer`) stored in Session_Data that describes what actions the authenticated user may perform
- **Pretty_Printer**: The component that serializes Session_Data structs back to canonical JSON for storage in Redis

## Requirements

### Requirement 1: Session Creation

**User Story:** As a banking application, I want to create a secure session when a user authenticates, so that the user can make subsequent requests without re-authenticating.

#### Acceptance Criteria

1. WHEN a login request is received with valid credentials, THE Session_Store SHALL create a new session with a unique Session_ID generated using a cryptographically random source
2. WHEN a session is created, THE Session_Store SHALL store the Session_Data at Redis key `session:{session_id}` with a TTL of 1800 seconds
3. WHEN a session is created, THE Session_Store SHALL add the Session_ID to the User_Sessions_Index at Redis key `user_sessions:{user_id}`
4. WHEN a session is created, THE Session_Store SHALL record the client IP address in Session_Data
5. WHEN a session is created, THE Session_Store SHALL record the permissions list provided at login time in Session_Data
6. WHEN a session is created, THE Session_Store SHALL complete the operation within 10ms
7. THE Session_Store SHALL generate Session_IDs with at least 128 bits of entropy

### Requirement 2: Session Validation

**User Story:** As a banking application, I want to validate session tokens on every protected request, so that only authenticated users can access sensitive operations.

#### Acceptance Criteria

1. WHEN a request is received with a Session_Token, THE Session_Store SHALL retrieve the Session_Data from Redis within 5ms
2. WHEN a Session_Token is not found in Redis (expired or never existed), THE Session_Store SHALL return a session-not-found error
3. WHEN a Session_Token is found and the request IP address matches the stored ip_address, THE Session_Store SHALL return the Session_Data as valid
4. IF the request IP address does not match the stored ip_address, THEN THE Session_Store SHALL return an IP mismatch error without extending the TTL
5. WHEN a session is validated successfully, THE Session_Store SHALL extend the TTL by 1800 seconds (Sliding_Expiration)
6. WHEN a session is validated successfully, THE Session_Store SHALL update the last_activity timestamp in Session_Data
7. FOR ALL valid sessions, validating then immediately validating again with the same token and IP SHALL return equivalent Session_Data (idempotence of read-then-extend)

### Requirement 3: Session Invalidation

**User Story:** As a banking application, I want to immediately invalidate a session on logout, so that the user's token cannot be reused after they sign out.

#### Acceptance Criteria

1. WHEN a logout request is received with a valid Session_Token, THE Session_Store SHALL delete the `session:{session_id}` key from Redis immediately
2. WHEN a session is invalidated, THE Session_Store SHALL remove the Session_ID from the User_Sessions_Index
3. WHEN a session is invalidated, THE Session_Store SHALL complete the operation within 10ms
4. WHEN a previously invalidated Session_Token is presented, THE Session_Store SHALL return a session-not-found error
5. IF the Session_Token does not exist at invalidation time, THEN THE Session_Store SHALL return success (idempotent invalidation)

### Requirement 4: Sliding Expiration (TTL Extension)

**User Story:** As a banking user, I want my session to stay active as long as I am using the application, so that I am not logged out mid-transaction.

#### Acceptance Criteria

1. WHEN a session is validated successfully, THE Session_Store SHALL reset the Redis TTL for `session:{session_id}` to 1800 seconds
2. WHEN a session TTL reaches zero with no intervening activity, THE Redis_Backend SHALL automatically delete the session key
3. WHEN a session has been extended N times, the TTL after each extension SHALL equal 1800 seconds regardless of N (idempotence of TTL extension)
4. THE Session_Store SHALL update the `last_activity` field in Session_Data atomically with the TTL extension

### Requirement 5: Multi-Server Session Sharing

**User Story:** As a system architect, I want sessions to be accessible from any application server, so that users are not tied to a specific server instance.

#### Acceptance Criteria

1. WHEN a session is created on Server A, THE Session_Store on Server B SHALL be able to validate the same Session_Token within 50ms
2. THE Session_Store SHALL use Redis_Backend as the sole source of truth for session state, with no local in-process session cache
3. WHEN the Redis_Backend is unavailable, THE Session_Store SHALL return a storage-unavailable error rather than silently failing
4. THE Session_Store SHALL support at least 10,000 concurrent active sessions without degradation in validation latency

### Requirement 6: User Session Index

**User Story:** As a security engineer, I want to list and revoke all sessions for a given user, so that I can force logout across all devices when suspicious activity is detected.

#### Acceptance Criteria

1. WHEN a session is created, THE Session_Store SHALL add the Session_ID to the Redis Set at `user_sessions:{user_id}`
2. WHEN a session expires or is invalidated, THE Session_Store SHALL remove the Session_ID from `user_sessions:{user_id}`
3. WHEN all sessions for a user are requested, THE Session_Store SHALL return the current set of active Session_IDs from `user_sessions:{user_id}`
4. WHEN a revoke-all request is received for a user_id, THE Session_Store SHALL invalidate every Session_ID in `user_sessions:{user_id}` and clear the index
5. FOR ALL users, the count of Session_IDs in `user_sessions:{user_id}` SHALL equal the number of currently valid (non-expired) sessions for that user (index consistency invariant)

### Requirement 7: Session Data Serialization

**User Story:** As a developer, I want Session_Data to be reliably serialized to and from JSON, so that session fields are preserved exactly across storage and retrieval.

#### Acceptance Criteria

1. WHEN Session_Data is written to Redis, THE Pretty_Printer SHALL serialize it to canonical JSON with all required fields: session_id, user_id, created_at, last_activity, ip_address, permissions, ttl
2. WHEN Session_Data is read from Redis, THE Session_Store SHALL deserialize the JSON back to a Session_Data struct
3. FOR ALL valid Session_Data values, serializing then deserializing SHALL produce an equivalent struct (round-trip property)
4. IF the JSON stored in Redis is malformed or missing required fields, THEN THE Session_Store SHALL return a deserialization error and log the affected session_id
5. WHEN Session_Data contains an empty permissions list, THE Pretty_Printer SHALL serialize permissions as `[]` rather than `null`

### Requirement 8: Security — Token Generation and IP Validation

**User Story:** As a security engineer, I want session tokens to be unguessable and bound to the originating IP address, so that stolen tokens cannot be used from a different network location.

#### Acceptance Criteria

1. THE Session_Store SHALL generate Session_IDs using `crypto/rand` (Go standard library) with at least 128 bits of entropy
2. WHEN two sessions are created in sequence, THE Session_Store SHALL produce distinct Session_IDs with probability 1 (collision-free in practice)
3. WHEN a request presents a valid Session_Token from a different IP address than the one recorded at creation, THE Session_Store SHALL reject the request with an IP mismatch error
4. THE Session_Store SHALL NOT log the full Session_Token value in application logs (partial masking: show only first 8 characters)
5. WHEN a session is created, THE Session_Store SHALL record the creation timestamp in Session_Data using UTC

### Requirement 9: HTTP API

**User Story:** As a developer integrating the session store, I want a clear HTTP API for session lifecycle operations, so that I can build authentication flows against a well-defined interface.

#### Acceptance Criteria

1. THE Session_Store SHALL expose `POST /api/session/login` that accepts `{user_id, ip_address, permissions}` and returns `{session_id, expires_at}`
2. THE Session_Store SHALL expose `GET /api/session/validate` that accepts `Authorization: Bearer <token>` and the client IP, and returns the Session_Data or an error
3. THE Session_Store SHALL expose `POST /api/session/logout` that accepts `Authorization: Bearer <token>` and invalidates the session
4. THE Session_Store SHALL expose `GET /api/session/user/{user_id}` that returns all active Session_IDs for the user
5. THE Session_Store SHALL expose `DELETE /api/session/user/{user_id}` that revokes all sessions for the user
6. THE Session_Store SHALL expose `GET /health` that returns Redis connectivity status
7. WHEN a request is missing a required field, THE Session_Store SHALL return HTTP 400 with a descriptive error message
8. WHEN a session is not found or expired, THE Session_Store SHALL return HTTP 401
9. WHEN an IP mismatch is detected, THE Session_Store SHALL return HTTP 403

### Requirement 10: Observability and Metrics

**User Story:** As a DevOps engineer, I want session metrics exposed via an API endpoint, so that I can monitor active sessions, creation rates, and security events.

#### Acceptance Criteria

1. THE Session_Store SHALL expose `GET /api/session/metrics` returning counts for: sessions_created, sessions_validated, sessions_expired, sessions_invalidated, ip_mismatch_rejections
2. WHEN an IP mismatch rejection occurs, THE Session_Store SHALL increment the ip_mismatch_rejections counter
3. THE Session_Store SHALL log session creation and invalidation events with user_id and masked Session_Token (first 8 characters only)
4. THE Session_Store SHALL expose the count of currently active sessions (total keys matching `session:*` pattern)

## System Design Considerations

### Redis Key Schema

```
session:{session_id}          → JSON Session_Data (TTL: 1800s, sliding)
user_sessions:{user_id}       → Redis Set of active session_ids (no TTL — managed explicitly)
```

### Correctness Properties

1. **Round-Trip Integrity**: Serializing then deserializing Session_Data produces an equivalent struct
2. **Sliding Expiration Idempotence**: Extending TTL N times always results in TTL = 1800s
3. **Index Consistency**: `|user_sessions:{user_id}|` equals the count of non-expired sessions for that user
4. **Invalidation Idempotence**: Invalidating an already-invalidated session returns success
5. **Token Uniqueness**: No two concurrent sessions share the same Session_ID

### Performance Targets

- Session creation: < 10ms p99
- Session validation (including TTL extension): < 5ms p99
- Session invalidation: < 10ms p99
- Concurrent active sessions: 10,000+
