package ratelimit

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestMiddleware_Sets429OnRejection verifies that an exhausted client gets HTTP 429
// and the Retry-After header is present.
// Validates: Requirements 3.1, 3.2
func TestMiddleware_Sets429OnRejection(t *testing.T) {
	limiter := newTestLimiter(t, WindowConfig{Name: "minute", Duration: time.Minute, Limit: 1})
	m := NewMetrics()
	mw := NewMiddleware(limiter, m, nil)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw.Wrap(next)

	// First request — should be allowed
	req1 := httptest.NewRequest(http.MethodGet, "/", nil)
	req1.Header.Set("X-API-Key", "client-a")
	rr1 := httptest.NewRecorder()
	handler.ServeHTTP(rr1, req1)
	if rr1.Code != http.StatusOK {
		t.Fatalf("first request: expected 200, got %d", rr1.Code)
	}

	// Second request — should be rejected
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.Header.Set("X-API-Key", "client-a")
	rr2 := httptest.NewRecorder()
	handler.ServeHTTP(rr2, req2)

	if rr2.Code != http.StatusTooManyRequests {
		t.Errorf("expected 429, got %d", rr2.Code)
	}
	if rr2.Header().Get("Retry-After") == "" {
		t.Error("expected Retry-After header on 429 response, got none")
	}
}

// TestMiddleware_SetsRateLimitHeaders verifies that an allowed request has all three
// X-RateLimit-* headers set.
// Validates: Requirements 3.6
func TestMiddleware_SetsRateLimitHeaders(t *testing.T) {
	limiter := newTestLimiter(t, WindowConfig{Name: "minute", Duration: time.Minute, Limit: 10})
	m := NewMetrics()
	mw := NewMiddleware(limiter, m, nil)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw.Wrap(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-API-Key", "client-b")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}

	for _, header := range []string{"X-RateLimit-Limit", "X-RateLimit-Remaining", "X-RateLimit-Reset"} {
		if rr.Header().Get(header) == "" {
			t.Errorf("expected header %s to be set, got empty", header)
		}
	}
}

// TestMiddleware_AnonymousClientFallback verifies that a request with no X-API-Key header
// but with a RemoteAddr is processed successfully (falls back to IP).
// Validates: Requirements 3.1
func TestMiddleware_AnonymousClientFallback(t *testing.T) {
	limiter := newTestLimiter(t, WindowConfig{Name: "minute", Duration: time.Minute, Limit: 10})
	m := NewMetrics()
	mw := NewMiddleware(limiter, m, nil)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw.Wrap(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	// No X-API-Key header; RemoteAddr is set by httptest.NewRequest to "192.0.2.1:1234"
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("expected 200 for anonymous client fallback, got %d", rr.Code)
	}
}

// TestMiddleware_RetryAfterOnlyOn429 verifies that the Retry-After header is NOT present
// on allowed (200) responses.
// Validates: Requirements 3.6
func TestMiddleware_RetryAfterOnlyOn429(t *testing.T) {
	limiter := newTestLimiter(t, WindowConfig{Name: "minute", Duration: time.Minute, Limit: 10})
	m := NewMetrics()
	mw := NewMiddleware(limiter, m, nil)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	handler := mw.Wrap(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-API-Key", "client-c")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rr.Code)
	}
	if rr.Header().Get("Retry-After") != "" {
		t.Errorf("Retry-After should not be set on 200 response, got %q", rr.Header().Get("Retry-After"))
	}
}
