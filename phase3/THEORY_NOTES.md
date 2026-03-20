# Phase 3 Theory Notes — Rate Limiting

## Sliding Window vs Fixed Window

### Fixed Window
A counter resets at a hard clock boundary (e.g., every 60 seconds on the minute).

```
Window 1: 00:00 → 01:00   [10 requests allowed]
Window 2: 01:00 → 02:00   [10 requests allowed]

Problem: 10 requests at 00:59 + 10 requests at 01:00 = 20 requests in 2 seconds
         Both windows say "OK" but the backend sees a burst of 2× the limit.
```

### Sliding Window
Tracks requests within a rolling time range relative to *now*.

```
At time T, the window covers [T - duration, T].
Old requests outside the window are discarded.
No boundary burst is possible.

T=00:59: window = [00:00, 00:59] → 10 requests → FULL
T=01:00: window = [00:01, 01:00] → oldest request (00:00) drops out → 9 requests → ALLOW
```

**Why it matters for payments**: A fraudster cannot exploit clock boundaries to double their transaction rate.

---

## Redis ZSET Memory Model

Each client+window gets a sorted set:
```
Key:    rate_limit:user:alice:minute
Type:   ZSET
Score:  Unix millisecond timestamp of the request
Member: Unique request ID (timestamp:random)
```

Operations:
- `ZREMRANGEBYSCORE key -inf (now - window_ms)` — remove expired entries O(log N + M)
- `ZCARD key` — count current entries O(1)
- `ZADD key score member` — add new entry O(log N)
- `PEXPIRE key window_ms` — auto-cleanup when client goes quiet

Memory per client: ~64 bytes × limit entries. For limit=10: ~640 bytes per window.

---

## Lua Script Atomicity

The check-then-act sequence (ZCARD → ZADD) has a race condition if done as separate commands:

```
Goroutine A: ZCARD → 9 (under limit)
Goroutine B: ZCARD → 9 (under limit)
Goroutine A: ZADD → 10 (OK)
Goroutine B: ZADD → 11 (OVER LIMIT — but both were allowed!)
```

Wrapping in a Lua script makes it atomic — Redis executes the entire script as a single command, no interleaving possible:

```lua
local count = redis.call('ZCARD', key)
if count < limit then
    redis.call('ZADD', key, now, req_id)  -- atomic with the check above
    return {1, limit - count - 1}
else
    return {0, 0}
end
```

`EVALSHA` uses a pre-loaded script SHA for efficiency (avoids sending the full script on every call).

---

## Fail-Open Trade-Off

When Redis is unavailable, the limiter returns `Allowed=true` (fail open).

| Strategy | Behaviour during outage | Risk |
|----------|------------------------|------|
| Fail open | All requests pass | Brief unprotected window |
| Fail closed | All requests blocked | Legitimate payments blocked |

For a payment API, **fail open is the safer choice**: a brief window of unprotected traffic is preferable to blocking all payments. The outage itself is the emergency — don't compound it by stopping revenue.

---

## Why ZSET over INCR/EXPIRE

| Approach | Accuracy | Memory | Complexity |
|----------|----------|--------|------------|
| ZSET sliding window | Exact | O(N) per client | Higher |
| INCR/EXPIRE fixed window | Approximate | O(1) | Lower |

INCR/EXPIRE is actually a fixed window that resets on the first request in each period — it approximates a sliding window but allows the boundary burst. For a payment API, the ZSET approach is worth the extra memory.
