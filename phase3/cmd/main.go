package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/distributed-cache-fundamentals/phase3/pkg/ratelimit"
	goredis "github.com/redis/go-redis/v9"
)

func main() {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	rdb := goredis.NewClient(&goredis.Options{Addr: redisAddr})

	limiter, err := ratelimit.NewSlidingWindowLimiter(rdb, ratelimit.PaymentAPIWindows)
	if err != nil {
		log.Fatalf("failed to create rate limiter: %v", err)
	}

	metrics := ratelimit.NewMetrics()
	mw := ratelimit.NewMiddleware(limiter, metrics, nil)

	mux := http.NewServeMux()

	// Payment endpoint — protected by rate limiter
	mux.Handle("POST /api/payment", mw.Wrap(http.HandlerFunc(paymentHandler)))

	// Metrics endpoint
	mux.HandleFunc("GET /api/rate-limit/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(metrics.Snapshot())
	})

	// Health check
	mux.HandleFunc("GET /health", healthHandler(rdb))

	// Resolve web/static relative to this source file so the server works
	// regardless of the working directory it's launched from.
	_, srcFile, _, _ := runtime.Caller(0)
	staticDir := filepath.Join(filepath.Dir(srcFile), "..", "web", "static")

	// Dashboard — serve web/static/ under /rate-limit-demo/
	mux.Handle("/rate-limit-demo/", http.StripPrefix("/rate-limit-demo/",
		http.FileServer(http.Dir(staticDir))))

	// Bare /rate-limit-demo → redirect to the HTML file
	mux.HandleFunc("/rate-limit-demo", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/rate-limit-demo/rate-limit-demo.html", http.StatusFound)
	})

	// Redirect root to the dashboard
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/rate-limit-demo/rate-limit-demo.html", http.StatusFound)
			return
		}
		http.NotFound(w, r)
	})

	log.Println("Phase 3 — Rate Limiter starting on :8083")
	log.Println("Dashboard: http://localhost:8083/rate-limit-demo/rate-limit-demo.html")
	log.Println("Health:    http://localhost:8083/health")
	log.Println("Metrics:   http://localhost:8083/api/rate-limit/metrics")

	if err := http.ListenAndServe(":8083", mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func paymentHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "ok",
		"message": "payment processed",
	})
}

func healthHandler(rdb *goredis.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if err := rdb.Ping(context.Background()).Err(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{
				"status": "degraded",
				"redis":  "unavailable",
			})
			return
		}
		json.NewEncoder(w).Encode(map[string]string{
			"status": "healthy",
			"redis":  "connected",
		})
	}
}
