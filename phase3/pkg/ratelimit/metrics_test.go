package ratelimit

import (
	"testing"
)

// Validates: Requirements 9.4

func TestMetrics_RecordAllowed(t *testing.T) {
	m := NewMetrics()
	m.Record("client1", RateLimitResult{Allowed: true})
	m.Record("client1", RateLimitResult{Allowed: true})

	snap := m.Snapshot()
	cm := snap.Clients["client1"]
	if cm.Allowed != 2 {
		t.Errorf("expected Allowed=2, got %d", cm.Allowed)
	}
	if cm.Rejected != 0 {
		t.Errorf("expected Rejected=0, got %d", cm.Rejected)
	}
}

func TestMetrics_RecordRejected(t *testing.T) {
	m := NewMetrics()
	m.Record("client2", RateLimitResult{Allowed: false})
	m.Record("client2", RateLimitResult{Allowed: false})
	m.Record("client2", RateLimitResult{Allowed: false})

	snap := m.Snapshot()
	cm := snap.Clients["client2"]
	if cm.Rejected != 3 {
		t.Errorf("expected Rejected=3, got %d", cm.Rejected)
	}
	if cm.Allowed != 0 {
		t.Errorf("expected Allowed=0, got %d", cm.Allowed)
	}
}

func TestMetrics_Snapshot_IsolatesClients(t *testing.T) {
	m := NewMetrics()
	m.Record("alice", RateLimitResult{Allowed: true})
	m.Record("alice", RateLimitResult{Allowed: true})
	m.Record("alice", RateLimitResult{Allowed: false})

	m.Record("bob", RateLimitResult{Allowed: false})
	m.Record("bob", RateLimitResult{Allowed: false})

	snap := m.Snapshot()

	alice := snap.Clients["alice"]
	if alice.Allowed != 2 {
		t.Errorf("alice: expected Allowed=2, got %d", alice.Allowed)
	}
	if alice.Rejected != 1 {
		t.Errorf("alice: expected Rejected=1, got %d", alice.Rejected)
	}

	bob := snap.Clients["bob"]
	if bob.Allowed != 0 {
		t.Errorf("bob: expected Allowed=0, got %d", bob.Allowed)
	}
	if bob.Rejected != 2 {
		t.Errorf("bob: expected Rejected=2, got %d", bob.Rejected)
	}
}
