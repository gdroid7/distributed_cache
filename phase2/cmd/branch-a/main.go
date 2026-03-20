package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/yourusername/distributed-cache-fundamentals/phase2/pkg/redis"
)

var (
	redisClient *redis.Client
	branchName  = "Branch A"
	port        = ":8081"
)

type Customer struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Points int       `json:"points"`
	Branch string    `json:"branch"`
	Time   time.Time `json:"time"`
}

func main() {
	var err error
	redisClient, err = redis.NewClient("localhost:6379")
	if err != nil {
		log.Printf("Redis unavailable: %v (will use fallback)", err)
	} else {
		log.Println("Connected to Redis")
	}

	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("/api/customer/get", handleGetCustomer)
	mux.HandleFunc("/api/customer/set", handleSetCustomer)
	mux.HandleFunc("/api/stats", handleStats)
	mux.HandleFunc("/api/redis/keys", handleRedisKeys)
	mux.HandleFunc("/health", handleHealth)

	// Phase 2 named route
	staticDir := resolveStaticDir()
	log.Printf("Serving static files from: %s", staticDir)
	mux.HandleFunc("/phase2/distributed", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, filepath.Join(staticDir, "distributed-demo.html"))
	})

	// Root: redirect to the demo
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/phase2/distributed", http.StatusFound)
			return
		}
		// Serve other static assets (JS, CSS)
		http.FileServer(http.Dir(staticDir)).ServeHTTP(w, r)
	})

	fmt.Printf("%s on http://localhost%s\n", branchName, port)
	fmt.Println("  /phase2/distributed - Multi-branch dashboard")
	log.Fatal(http.ListenAndServe(port, corsMiddleware(mux)))
}

// corsMiddleware adds CORS headers to every response
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func handleGetCustomer(w http.ResponseWriter, r *http.Request) {
	customerID := r.URL.Query().Get("id")
	if customerID == "" {
		http.Error(w, "Missing customer ID", http.StatusBadRequest)
		return
	}

	key := "customer:" + customerID
	start := time.Now()

	// Try Redis first
	var customer Customer
	var fromCache bool

	if redisClient != nil {
		if val, found, err := redisClient.Get(key); err == nil && found {
			// Cache hit
			data, _ := json.Marshal(val)
			json.Unmarshal(data, &customer)
			fromCache = true
		}
	}

	// Fallback to "database" (simulated)
	if !fromCache {
		customer = fetchFromDatabase(customerID)

		// Store in Redis for next time
		if redisClient != nil {
			redisClient.Set(key, customer, 5*time.Minute)
		}
	}

	latency := time.Since(start)

	response := map[string]interface{}{
		"customer":   customer,
		"from_cache": fromCache,
		"branch":     branchName,
		"latency_ms": latency.Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func handleSetCustomer(w http.ResponseWriter, r *http.Request) {
	var customer Customer
	if err := json.NewDecoder(r.Body).Decode(&customer); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	customer.Branch = branchName
	customer.Time = time.Now()

	key := "customer:" + customer.ID

	// Save to Redis
	if redisClient != nil {
		if err := redisClient.Set(key, customer, 5*time.Minute); err != nil {
			log.Printf("Failed to save to Redis: %v", err)
		}
	}

	// Also save to database (simulated)
	saveToDatabase(customer)

	response := map[string]interface{}{
		"success": true,
		"branch":  branchName,
		"message": fmt.Sprintf("Customer %s updated", customer.ID),
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	var stats interface{}

	if redisClient != nil {
		stats = redisClient.Stats()
	} else {
		stats = map[string]string{"status": "Redis unavailable"}
	}

	response := map[string]interface{}{
		"branch": branchName,
		"stats":  stats,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

func handleRedisKeys(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	if redisClient == nil {
		json.NewEncoder(w).Encode(map[string]string{"error": "Redis unavailable"})
		return
	}

	pattern := r.URL.Query().Get("pattern")
	if pattern == "" {
		pattern = "*"
	}

	keys, err := redisClient.Keys(pattern)
	if err != nil {
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"keys":   keys,
		"count":  len(keys),
		"branch": branchName,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	redisHealthy := false
	if redisClient != nil {
		redisHealthy = redisClient.Ping() == nil
	}

	response := map[string]interface{}{
		"branch":  branchName,
		"healthy": true,
		"redis":   redisHealthy,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(response)
}

// resolveStaticDir finds the web/static directory regardless of where the binary is run from
func resolveStaticDir() string {
	// Try relative to current working directory first
	candidates := []string{
		"web/static",
		"phase2/web/static",
		"../../web/static",
	}
	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			abs, _ := filepath.Abs(p)
			return abs
		}
	}
	// Fallback
	return "web/static"
}

// Simulated database functions
func fetchFromDatabase(id string) Customer {
	// Simulate slow database query
	time.Sleep(45 * time.Millisecond)

	return Customer{
		ID:     id,
		Name:   "Customer " + id,
		Points: 100,
		Branch: branchName,
		Time:   time.Now(),
	}
}

func saveToDatabase(customer Customer) {
	// Simulate database write
	time.Sleep(10 * time.Millisecond)
	log.Printf("Saved customer %s to database", customer.ID)
}
