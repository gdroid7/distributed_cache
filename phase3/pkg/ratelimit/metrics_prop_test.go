package ratelimit

import (
	"context"
	"testing"
	"time"

	"pgregory.net/rapid"
)

// Feature: distributed-payment-cache, Property 4: metrics rejection count invariant
// Validates: Requirements 9.4
func TestProperty4_MetricsRejectionCountInvariant(t *testing.T) {
	ctx := context.Background()

	rapid.Check(t, func(rt *rapid.T) {
		limit := rapid.Int64Range(1, 10).Draw(rt, "limit")
		total := rapid.Int64Range(limit, limit+20).Draw(rt, "total")
		clientID := rapid.StringMatching(`[a-z]{4,10}`).Draw(rt, "clientID")
		limiter, metrics := newTestLimiterWithMetrics(t, WindowConfig{Duration: time.Minute, Limit: limit})

		var expectedRejected int64
		for i := int64(0); i < total; i++ {
			result, _ := limiter.Allow(ctx, clientID)
			metrics.Record(clientID, result)
			if !result.Allowed {
				expectedRejected++
			}
		}
		snap := metrics.Snapshot()
		if snap.Clients[clientID].Rejected != expectedRejected {
			rt.Fatalf("metrics rejected=%d, expected=%d",
				snap.Clients[clientID].Rejected, expectedRejected)
		}
	})
}
