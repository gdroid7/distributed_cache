package ratelimit

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Feature: distributed-payment-cache, Property 1: limit enforcement
// Validates: Requirements 3.2, 3.4
func TestProperty1_LimitEnforcement(t *testing.T) {
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		limit := rapid.Int64Range(1, 50).Draw(rt, "limit")
		clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(rt, "clientID")
		limiter := newTestLimiter(t, WindowConfig{Duration: time.Minute, Limit: limit})

		for i := int64(0); i < limit; i++ {
			result, _ := limiter.Allow(ctx, clientID)
			if !result.Allowed {
				rt.Fatalf("request %d/%d should be allowed", i+1, limit)
			}
		}
		result, _ := limiter.Allow(ctx, clientID)
		if result.Allowed {
			rt.Fatal("request limit+1 should be denied")
		}
	})
}

// Feature: distributed-payment-cache, Property 2: window reset round-trip
// Validates: Requirements 3.3
func TestProperty2_WindowReset(t *testing.T) {
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		limit := rapid.Int64Range(1, 20).Draw(rt, "limit")
		clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(rt, "clientID")
		clock := newFakeClock()
		mr, _ := newMiniRedis(t)
		limiter := newTestLimiterWithClock(t, clock, mr, WindowConfig{Duration: time.Minute, Limit: limit})

		// Exhaust the limit
		for i := int64(0); i < limit; i++ {
			limiter.Allow(ctx, clientID)
		}
		// Advance past the window (both fake clock and miniredis)
		advance := time.Minute + time.Millisecond
		clock.Advance(advance)
		mr.FastForward(advance)
		// Should be allowed again
		result, _ := limiter.Allow(ctx, clientID)
		if !result.Allowed {
			rt.Fatal("after window reset, request should be allowed")
		}
	})
}

// Feature: distributed-payment-cache, Property 3: concurrent accuracy
// Validates: Requirements 3.5
func TestProperty3_ConcurrentAccuracy(t *testing.T) {
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		limit := rapid.Int64Range(5, 20).Draw(rt, "limit")
		extra := rapid.Int64Range(1, 10).Draw(rt, "extra")
		clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(rt, "clientID")
		limiter := newTestLimiter(t, WindowConfig{Duration: time.Minute, Limit: limit})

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
			rt.Fatalf("expected allowed=%d denied=%d, got allowed=%d denied=%d",
				limit, extra, allowed, denied)
		}
	})
}
