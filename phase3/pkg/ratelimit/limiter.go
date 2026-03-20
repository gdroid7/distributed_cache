package ratelimit

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// RedisClient is a thin interface over go-redis to allow test doubles.
type RedisClient interface {
	EvalSha(ctx context.Context, sha string, keys []string, args ...interface{}) *redis.Cmd
	ScriptLoad(ctx context.Context, script string) *redis.StringCmd
	Ping(ctx context.Context) *redis.StatusCmd
}

// Limiter checks whether a client is within its rate limit.
type Limiter interface {
	Allow(ctx context.Context, clientID string) (RateLimitResult, error)
}

// slidingWindowScript is the Lua script for atomic sliding window rate limiting.
// KEYS[1] = Redis key, ARGV[1] = now (ms), ARGV[2] = window (ms), ARGV[3] = limit, ARGV[4] = request ID
const slidingWindowScript = `
local key    = KEYS[1]
local now    = tonumber(ARGV[1])
local window = tonumber(ARGV[2])
local limit  = tonumber(ARGV[3])
local req_id = ARGV[4]
local cutoff = now - window

redis.call('ZREMRANGEBYSCORE', key, '-inf', cutoff)
local count = redis.call('ZCARD', key)

if count < limit then
    redis.call('ZADD', key, now, req_id)
    redis.call('PEXPIRE', key, window)
    return {1, limit - count - 1}
else
    return {0, 0}
end
`

// SlidingWindowLimiter implements Limiter using Redis ZSETs + Lua.
type SlidingWindowLimiter struct {
	redis     RedisClient
	windows   []WindowConfig
	scriptSHA string
	clock     Clock
}

// NewSlidingWindowLimiter creates a new SlidingWindowLimiter and loads the Lua script.
func NewSlidingWindowLimiter(r RedisClient, windows []WindowConfig) (*SlidingWindowLimiter, error) {
	ctx := context.Background()
	sha, err := r.ScriptLoad(ctx, slidingWindowScript).Result()
	if err != nil {
		return nil, fmt.Errorf("ratelimit: failed to load Lua script: %w", err)
	}
	return &SlidingWindowLimiter{
		redis:     r,
		windows:   windows,
		scriptSHA: sha,
		clock:     RealClock{},
	}, nil
}

// Allow checks whether the given clientID is within its rate limit.
// Fails open on Redis error (returns Allowed=true).
func (l *SlidingWindowLimiter) Allow(ctx context.Context, clientID string) (RateLimitResult, error) {
	if clientID == "" {
		clientID = "anonymous"
	}

	now := l.clock.Now()
	nowMs := now.UnixMilli()
	reqID := strconv.FormatInt(nowMs, 10) + ":" + strconv.FormatInt(rand.Int63(), 10)

	// most-constrained result across all windows
	result := RateLimitResult{
		Allowed:   true,
		Limit:     -1,
		Remaining: int64(^uint64(0) >> 1), // MaxInt64
	}

	for _, w := range l.windows {
		key := fmt.Sprintf("rate_limit:%s:%s", clientID, w.Name)
		windowMs := w.Duration.Milliseconds()

		res, err := l.redis.EvalSha(ctx, l.scriptSHA, []string{key},
			nowMs, windowMs, w.Limit, reqID).Int64Slice()
		if err != nil {
			log.Printf("[rate-limit] Redis error for client %s window %s: %v — failing open", clientID, w.Name, err)
			return RateLimitResult{Allowed: true, Remaining: -1}, nil
		}

		allowed := res[0] == 1
		remaining := res[1]
		resetAt := now.Add(w.Duration)

		if !allowed {
			// denied — return immediately with this window's info
			return RateLimitResult{
				Allowed:   false,
				Limit:     w.Limit,
				Remaining: 0,
				ResetAt:   resetAt,
			}, nil
		}

		// track most-constrained allowed window
		if w.Limit < result.Limit || result.Limit == -1 {
			result.Limit = w.Limit
			result.ResetAt = resetAt
		}
		if remaining < result.Remaining {
			result.Remaining = remaining
		}
	}

	return result, nil
}
