# Phase 3 Demo Guide

## Prerequisites

- Docker (for Redis)
- Go 1.21+
- curl (for demo scripts)

## Step 1 — Start Redis

```bash
cd phase3
docker compose up -d
```

Verify Redis is running:
```bash
docker compose ps
# Should show: payment-ratelimit-redis   Up
```

## Step 2 — Start the Server

```bash
go run cmd/main.go
```

Expected output:
```
Phase 3 — Rate Limiter starting on :8083
Dashboard: http://localhost:8083/rate-limit-demo/rate-limit-demo.html
Health:    http://localhost:8083/health
Metrics:   http://localhost:8083/api/rate-limit/metrics
```

## Step 3 — Open the Dashboard

```bash
open http://localhost:8083/rate-limit-demo/rate-limit-demo.html
```

The dashboard shows:
- Client progress bars (green → yellow → red as limit approaches)
- Live request log with status and remaining count
- Attack simulation panel with counters

## Step 4 — Normal User Demo

In a new terminal:
```bash
./scripts/normal-user.sh
```

Expected output:
```
Payment API Rate Limiter — Normal User Demo
════════════════════════════════════════════
Client: user:alice   Limit: 10/min, 100/hour

  Req  Status     Remaining  Window
  ───  ────────   ─────────  ──────
  1    ✓ ALLOW    9/10       minute
  2    ✓ ALLOW    8/10       minute
  ...
  10   ✓ ALLOW    0/10       minute
```

Watch the dashboard — Alice's progress bar fills from green to red.

## Step 5 — Attack Simulation

In a new terminal:
```bash
./scripts/attack-simulation.sh
```

Expected output:
```
Payment API Rate Limiter — Attack Simulation
════════════════════════════════════════════
Attacker: user:hacker
Sending 1000 requests with concurrency 20...

Results:
  Total sent:  1000
  Allowed:     10
  Blocked:     990 (99%)
  Time:        ~2000ms

  Status: 🛡️  PROTECTED — 99% of attack blocked!
```

Watch the dashboard — Hacker's bar immediately goes grey (blocked).

## Step 6 — Manual API Testing

```bash
# Single request
curl -i -X POST http://localhost:8083/api/payment \
  -H "X-API-Key: user:test" \
  -H "Content-Type: application/json" \
  -d '{"amount":100}'

# Response headers to look for:
# X-RateLimit-Limit: 10
# X-RateLimit-Remaining: 9
# X-RateLimit-Reset: 1234567890

# Health check
curl http://localhost:8083/health
# {"redis":"connected","status":"healthy"}

# Metrics
curl http://localhost:8083/api/rate-limit/metrics | jq .
```

## Step 7 — Fail-Open Demo (optional)

Stop Redis while the server is running:
```bash
docker compose stop redis
```

Send a request — it should still succeed (fail-open):
```bash
curl -i -X POST http://localhost:8083/api/payment \
  -H "X-API-Key: user:test" \
  -d '{}'
# HTTP 200 — rate limiting suspended, payments continue
```

Restart Redis:
```bash
docker compose start redis
# Rate limiting resumes automatically within seconds
```

## Cleanup

```bash
docker compose down
```
