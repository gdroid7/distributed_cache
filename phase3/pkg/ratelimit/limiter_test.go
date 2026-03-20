package ratelimit

import (
	"context"
	"testing"
	"time"
)

// TestAllow_RedisError_FailsOpen verifies that when Redis is unavailable,
// Allow() returns Allowed=true and does not panic.
// Validates: Requirements 6.1
func TestAllow_RedisError_FailsOpen(t *testing.T) {
	mr, rc := newMiniRedis(t)

	l, err := NewSlidingWindowLimiter(rc, []WindowConfig{
		{Name: "minute", Duration: time.Minute, Limit: 10},
	})
	if err != nil {
		t.Fatalf("NewSlidingWindowLimiter: %v", err)
	}

	// Close miniredis to simulate Redis being unavailable.
	mr.Close()

	result, err := l.Allow(context.Background(), "client1")
	if err != nil {
		t.Fatalf("expected no error (fail-open), got: %v", err)
	}
	if !result.Allowed {
		t.Errorf("expected Allowed=true on Redis error (fail-open), got Allowed=false")
	}
	if result.Remaining != -1 {
		t.Errorf("expected Remaining=-1 on Redis error, got %d", result.Remaining)
	}
}

// TestMultipleWindows_MostConstrainedWins verifies that when the minute window
// is exhausted before the hour window, subsequent requests are denied.
// Validates: Requirements 3.1, 3.2
func TestMultipleWindows_MostConstrainedWins(t *testing.T) {
	l := newTestLimiter(t,
		WindowConfig{Name: "minute", Duration: time.Minute, Limit: 2},
		WindowConfig{Name: "hour", Duration: time.Hour, Limit: 100},
	)

	ctx := context.Background()
	clientID := "testclient"

	// First 2 requests should be allowed (minute limit = 2).
	for i := 0; i < 2; i++ {
		result, err := l.Allow(ctx, clientID)
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i+1, err)
		}
		if !result.Allowed {
			t.Errorf("request %d: expected Allowed=true, got false", i+1)
		}
	}

	// 3rd request should be denied — minute window exhausted even though hour window has room.
	result, err := l.Allow(ctx, clientID)
	if err != nil {
		t.Fatalf("request 3: unexpected error: %v", err)
	}
	if result.Allowed {
		t.Errorf("request 3: expected Allowed=false (minute window exhausted), got true")
	}
}

// TestAllow_AnonymousClientFallback verifies that passing an empty clientID
// falls back to "anonymous" and does not panic.
// Validates: Requirements 3.4
func TestAllow_AnonymousClientFallback(t *testing.T) {
	l := newTestLimiter(t,
		WindowConfig{Name: "minute", Duration: time.Minute, Limit: 10},
	)

	ctx := context.Background()

	// Should not panic and should be processed normally.
	result, err := l.Allow(ctx, "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Errorf("expected Allowed=true for anonymous client (first request), got false")
	}

	// Verify the "anonymous" key is used by exhausting the limit with empty clientID.
	for i := 1; i < 10; i++ {
		l.Allow(ctx, "") //nolint:errcheck
	}

	// 11th request with empty clientID should be denied (same "anonymous" bucket).
	result, err = l.Allow(ctx, "")
	if err != nil {
		t.Fatalf("unexpected error on limit check: %v", err)
	}
	if result.Allowed {
		t.Errorf("expected Allowed=false after exhausting anonymous limit, got true")
	}
}
