package ratelimit

import (
	"sync"
	"time"
)

// ClientMetrics holds allowed/rejected counts for a single client.
type ClientMetrics struct {
	ClientID string `json:"client_id"`
	Allowed  int64  `json:"allowed"`
	Rejected int64  `json:"rejected"`
}

// MetricsSnapshot is a point-in-time snapshot of all client metrics.
type MetricsSnapshot struct {
	Timestamp time.Time                `json:"timestamp"`
	Clients   map[string]ClientMetrics `json:"clients"`
}

// Metrics tracks allowed and rejected request counts per client.
type Metrics struct {
	mu       sync.RWMutex
	allowed  map[string]int64
	rejected map[string]int64
}

// NewMetrics creates a new Metrics collector.
func NewMetrics() *Metrics {
	return &Metrics{
		allowed:  make(map[string]int64),
		rejected: make(map[string]int64),
	}
}

// Record records the outcome of an Allow() call for the given client.
func (m *Metrics) Record(clientID string, result RateLimitResult) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if result.Allowed {
		m.allowed[clientID]++
	} else {
		m.rejected[clientID]++
	}
}

// Snapshot returns a point-in-time copy of all client metrics.
func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	clients := make(map[string]ClientMetrics)
	for id, a := range m.allowed {
		c := clients[id]
		c.ClientID = id
		c.Allowed = a
		clients[id] = c
	}
	for id, r := range m.rejected {
		c := clients[id]
		c.ClientID = id
		c.Rejected = r
		clients[id] = c
	}
	return MetricsSnapshot{
		Timestamp: time.Now(),
		Clients:   clients,
	}
}
