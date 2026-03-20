package ratelimit

import (
	"sync"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

// FakeClock is a controllable clock for testing.
type FakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock() *FakeClock {
	return &FakeClock{now: time.Now()}
}

func (f *FakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *FakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}

// newMiniRedis starts an in-process Redis server for testing.
func newMiniRedis(t *testing.T) (*miniredis.Miniredis, RedisClient) {
	t.Helper()
	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })
	return mr, client
}

// newTestLimiter creates a SlidingWindowLimiter backed by miniredis.
func newTestLimiter(t *testing.T, windows ...WindowConfig) *SlidingWindowLimiter {
	t.Helper()
	_, rc := newMiniRedis(t)
	l, err := NewSlidingWindowLimiter(rc, windows)
	if err != nil {
		t.Fatalf("NewSlidingWindowLimiter: %v", err)
	}
	return l
}

// newTestLimiterWithClock creates a SlidingWindowLimiter with a custom clock backed by miniredis.
func newTestLimiterWithClock(t *testing.T, clock Clock, mr *miniredis.Miniredis, windows ...WindowConfig) *SlidingWindowLimiter {
	t.Helper()
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { client.Close() })
	l, err := NewSlidingWindowLimiter(client, windows)
	if err != nil {
		t.Fatalf("NewSlidingWindowLimiter: %v", err)
	}
	l.clock = clock
	return l
}

// newTestLimiterWithMetrics creates a SlidingWindowLimiter and Metrics backed by miniredis.
func newTestLimiterWithMetrics(t *testing.T, windows ...WindowConfig) (*SlidingWindowLimiter, *Metrics) {
	t.Helper()
	l := newTestLimiter(t, windows...)
	m := NewMetrics()
	return l, m
}
