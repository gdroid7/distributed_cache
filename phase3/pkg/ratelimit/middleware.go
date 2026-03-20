package ratelimit

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"
)

// Middleware wraps an http.Handler with rate limiting.
type Middleware struct {
	limiter Limiter
	keyFunc func(r *http.Request) string
	metrics *Metrics
}

// NewMiddleware creates a new rate limiting middleware.
// keyFunc extracts the client identifier from the request.
// If keyFunc is nil, it defaults to X-API-Key header, falling back to RemoteAddr.
func NewMiddleware(l Limiter, m *Metrics, keyFunc func(*http.Request) string) *Middleware {
	if keyFunc == nil {
		keyFunc = defaultKeyFunc
	}
	return &Middleware{limiter: l, keyFunc: keyFunc, metrics: m}
}

// defaultKeyFunc extracts X-API-Key header, falling back to RemoteAddr.
func defaultKeyFunc(r *http.Request) string {
	if key := r.Header.Get("X-API-Key"); key != "" {
		return key
	}
	return r.RemoteAddr
}

// Wrap returns an http.Handler that enforces rate limits before calling next.
func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		clientID := m.keyFunc(r)
		if clientID == "" {
			clientID = "anonymous"
		}

		result, err := m.limiter.Allow(r.Context(), clientID)
		if err != nil {
			// fail open — log and pass through
			next.ServeHTTP(w, r)
			return
		}

		if m.metrics != nil {
			m.metrics.Record(clientID, result)
		}

		// Set rate limit headers on every response
		w.Header().Set("X-RateLimit-Limit", strconv.FormatInt(result.Limit, 10))
		w.Header().Set("X-RateLimit-Remaining", strconv.FormatInt(result.Remaining, 10))
		w.Header().Set("X-RateLimit-Reset", strconv.FormatInt(result.ResetAt.Unix(), 10))

		if !result.Allowed {
			// Calculate seconds until reset
			retryAfter := strconv.FormatInt(int64(time.Until(result.ResetAt).Seconds())+1, 10)
			w.Header().Set("Retry-After", retryAfter)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusTooManyRequests)
			json.NewEncoder(w).Encode(map[string]string{"error": "rate limit exceeded"})
			return
		}

		next.ServeHTTP(w, r)
	})
}
