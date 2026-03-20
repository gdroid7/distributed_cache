package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/yourusername/distributed-cache-fundamentals/phase1/pkg/cache"
)

var (
	// Global cache instance (capacity: 1000 items)
	lruCache = cache.NewLRUCache(1000)
)

func main() {
	// API endpoints
	http.HandleFunc("/api/cache/get", handleGet)
	http.HandleFunc("/api/cache/set", handleSet)
	http.HandleFunc("/api/cache/stats", handleStats)
	http.HandleFunc("/api/cache/clear", handleClear)

	// Demo endpoints
	http.HandleFunc("/api/demo/customer", handleDemoCustomer)
	http.HandleFunc("/api/demo/load-test", handleLoadTest)

	// Phase 1 named routes
	http.HandleFunc("/phase1/coffee", serveFile("web/static/index.html"))
	http.HandleFunc("/phase1/coffee/interactive", serveFile("web/static/interactive-demo.html"))
	http.HandleFunc("/phase1/coffee/visualizer", serveFile("web/static/lru-visualizer.html"))

	// Static assets (JS/CSS referenced by HTML files)
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static"))))

	// Root: nav hub listing all demos
	http.HandleFunc("/", handleRoot)

	port := ":8080"
	fmt.Printf("Phase 1 server on http://localhost%s\n", port)
	fmt.Println("  /phase1/coffee            - Main dashboard")
	fmt.Println("  /phase1/coffee/interactive - Story demo")
	fmt.Println("  /phase1/coffee/visualizer  - LRU visualizer")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}

// handleGet retrieves a value from cache
// GET /api/cache/get?key=customer:123
func handleGet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.URL.Query().Get("key")
	if key == "" {
		http.Error(w, "Missing 'key' parameter", http.StatusBadRequest)
		return
	}

	start := time.Now()
	value, found := lruCache.Get(key)
	latency := time.Since(start)

	response := map[string]interface{}{
		"key":     key,
		"found":   found,
		"latency": latency.Milliseconds(),
	}

	if found {
		response["value"] = value
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleSet stores a value in cache
// POST /api/cache/set
// Body: {"key": "customer:123", "value": {...}, "ttl": 300}
func handleSet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		Key   string      `json:"key"`
		Value interface{} `json:"value"`
		TTL   int         `json:"ttl"` // TTL in seconds (0 = no expiration)
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.Key == "" {
		http.Error(w, "Missing 'key' field", http.StatusBadRequest)
		return
	}

	ttl := time.Duration(req.TTL) * time.Second
	start := time.Now()
	lruCache.Put(req.Key, req.Value, ttl)
	latency := time.Since(start)

	response := map[string]interface{}{
		"success": true,
		"key":     req.Key,
		"latency": latency.Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleStats returns cache statistics
// GET /api/cache/stats
func handleStats(w http.ResponseWriter, r *http.Request) {
	stats := lruCache.Stats()

	response := map[string]interface{}{
		"hits":      stats.Hits,
		"misses":    stats.Misses,
		"size":      stats.Size,
		"capacity":  stats.Capacity,
		"hit_rate":  fmt.Sprintf("%.2f%%", stats.HitRate()*100),
		"miss_rate": fmt.Sprintf("%.2f%%", stats.MissRate()*100),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleClear clears the cache
// POST /api/cache/clear
func handleClear(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	lruCache.Clear()

	response := map[string]interface{}{
		"success": true,
		"message": "Cache cleared",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// handleDashboard serves the main dashboard HTML
// serveFile returns a handler that serves a single static file
func serveFile(path string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, path)
	}
}

// handleRoot serves hub.html at "/"
func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "web/static/hub.html")
}

// Customer represents a coffee shop customer
type Customer struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	LoyaltyPoints int       `json:"loyalty_points"`
	LastVisit     time.Time `json:"last_visit"`
}

// handleDemoCustomer simulates customer lookup (with/without cache)
// GET /api/demo/customer?id=123&use_cache=true
func handleDemoCustomer(w http.ResponseWriter, r *http.Request) {
	customerID := r.URL.Query().Get("id")
	useCache := r.URL.Query().Get("use_cache") == "true"

	if customerID == "" {
		http.Error(w, "Missing 'id' parameter", http.StatusBadRequest)
		return
	}

	key := "customer:" + customerID
	var customer Customer
	var cacheHit bool
	var latency time.Duration

	start := time.Now()

	if useCache {
		// Try cache first
		if value, found := lruCache.Get(key); found {
			customer = value.(Customer)
			cacheHit = true
			latency = time.Since(start)
		} else {
			// Cache miss - simulate database query
			time.Sleep(45 * time.Millisecond) // Simulate slow DB query
			customer = fetchCustomerFromDB(customerID)
			lruCache.Put(key, customer, 5*time.Minute)
			cacheHit = false
			latency = time.Since(start)
		}
	} else {
		// No cache - always query database
		time.Sleep(45 * time.Millisecond) // Simulate slow DB query
		customer = fetchCustomerFromDB(customerID)
		latency = time.Since(start)
	}

	response := map[string]interface{}{
		"customer":   customer,
		"cache_hit":  cacheHit,
		"use_cache":  useCache,
		"latency_ms": latency.Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// fetchCustomerFromDB simulates fetching customer from database
func fetchCustomerFromDB(id string) Customer {
	// Simulate database lookup
	return Customer{
		ID:            id,
		Name:          "Customer " + id,
		LoyaltyPoints: 100,
		LastVisit:     time.Now(),
	}
}

// handleLoadTest runs a load test to demonstrate cache performance
// GET /api/demo/load-test?requests=100
func handleLoadTest(w http.ResponseWriter, r *http.Request) {
	// Clear cache for fair test
	lruCache.Clear()

	numRequests := 100
	customerIDs := []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10"}

	// Test WITHOUT cache
	startWithout := time.Now()
	for i := 0; i < numRequests; i++ {
		customerID := customerIDs[i%len(customerIDs)]
		time.Sleep(45 * time.Millisecond) // Simulate DB query
		fetchCustomerFromDB(customerID)
	}
	durationWithout := time.Since(startWithout)

	// Clear and test WITH cache
	lruCache.Clear()
	startWith := time.Now()
	for i := 0; i < numRequests; i++ {
		customerID := customerIDs[i%len(customerIDs)]
		key := "customer:" + customerID

		if _, found := lruCache.Get(key); !found {
			time.Sleep(45 * time.Millisecond) // Simulate DB query
			customer := fetchCustomerFromDB(customerID)
			lruCache.Put(key, customer, 5*time.Minute)
		}
	}
	durationWith := time.Since(startWith)

	stats := lruCache.Stats()
	improvement := float64(durationWithout) / float64(durationWith)

	response := map[string]interface{}{
		"requests":         numRequests,
		"without_cache_ms": durationWithout.Milliseconds(),
		"with_cache_ms":    durationWith.Milliseconds(),
		"improvement":      fmt.Sprintf("%.1fx faster", improvement),
		"cache_hit_rate":   fmt.Sprintf("%.1f%%", stats.HitRate()*100),
		"time_saved_ms":    durationWithout.Milliseconds() - durationWith.Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
