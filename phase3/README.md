# Phase 3 — Rate Limiting for Fintech

Distributed sliding-window rate limiter for a payment API, backed by Redis ZSETs and Lua scripts.

## Quick Start

```bash
# 1. Start Redis
docker compose up -d

# 2. Run the server
go run cmd/main.go

# 3. Open the dashboard
open http://localhost:8083/rate-limit-demo/rate-limit-demo.html

# 4. Run demo scripts (in separate terminals)
./scripts/normal-user.sh       # 10 requests spaced 6s apart
./scripts/attack-simulation.sh # 1000 rapid requests
```

## Architecture

```
HTTP Client
    │
    ▼
Rate Limit Middleware  (pkg/ratelimit/middleware.go)
    │  extracts X-API-Key → clientID
    │
    ▼
SlidingWindowLimiter   (pkg/ratelimit/limiter.go)
    │  EVALSHA → Lua script (atomic ZSET check)
    │
    ▼
Redis (ZSET per window per client)
    │  rate_limit:{clientID}:{windowName}
    │
    ▼
Payment Handler / 429 Response
```

## API Reference

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/payment` | Dummy payment endpoint (rate limited) |
| `GET`  | `/api/rate-limit/metrics` | JSON metrics snapshot |
| `GET`  | `/health` | Redis connectivity check |
| `GET`  | `/rate-limit-demo/` | Browser dashboard |

### Rate Limit Headers

| Header | Description |
|--------|-------------|
| `X-RateLimit-Limit` | Configured limit for the window |
| `X-RateLimit-Remaining` | Requests remaining |
| `X-RateLimit-Reset` | Unix timestamp of window reset |
| `Retry-After` | Seconds until retry (429 only) |

## Default Limits

| Window | Limit |
|--------|-------|
| 1 minute | 10 requests |
| 1 hour | 100 requests |

## Configuration

| Env Var | Default | Description |
|---------|---------|-------------|
| `REDIS_ADDR` | `localhost:6379` | Redis address |

## Running Tests

```bash
go test ./pkg/ratelimit/... -v -count=1
```
