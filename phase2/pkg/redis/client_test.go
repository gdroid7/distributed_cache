package redis

import (
	"testing"
	"time"
)

func TestNewClient(t *testing.T) {
	// Note: This test requires Redis to be running
	// Skip if Redis is not available
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	if client == nil {
		t.Fatal("Expected client to be created")
	}
}

func TestSetAndGet(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	// Test simple string value
	key := "test:string"
	value := "hello world"

	err = client.Set(key, value, 1*time.Minute)
	if err != nil {
		t.Fatalf("Failed to set value: %v", err)
	}

	result, found, err := client.Get(key)
	if err != nil {
		t.Fatalf("Failed to get value: %v", err)
	}

	if !found {
		t.Fatal("Expected key to be found")
	}

	if result != value {
		t.Errorf("Expected %v, got %v", value, result)
	}

	// Clean up
	client.Delete(key)
}

func TestSetAndGetStruct(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	// Test struct value
	type Customer struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Points int    `json:"points"`
	}

	key := "test:customer"
	customer := Customer{
		ID:     "123",
		Name:   "Alice",
		Points: 100,
	}

	err = client.Set(key, customer, 1*time.Minute)
	if err != nil {
		t.Fatalf("Failed to set customer: %v", err)
	}

	result, found, err := client.Get(key)
	if err != nil {
		t.Fatalf("Failed to get customer: %v", err)
	}

	if !found {
		t.Fatal("Expected customer to be found")
	}

	// Result will be a map[string]interface{} after JSON unmarshaling
	resultMap, ok := result.(map[string]interface{})
	if !ok {
		t.Fatalf("Expected map, got %T", result)
	}

	if resultMap["id"] != customer.ID {
		t.Errorf("Expected ID %v, got %v", customer.ID, resultMap["id"])
	}

	if resultMap["name"] != customer.Name {
		t.Errorf("Expected name %v, got %v", customer.Name, resultMap["name"])
	}

	// JSON numbers are float64
	if int(resultMap["points"].(float64)) != customer.Points {
		t.Errorf("Expected points %v, got %v", customer.Points, resultMap["points"])
	}

	// Clean up
	client.Delete(key)
}

func TestGetNonExistent(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	key := "test:nonexistent"

	result, found, err := client.Get(key)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if found {
		t.Fatal("Expected key not to be found")
	}

	if result != nil {
		t.Errorf("Expected nil result, got %v", result)
	}
}

func TestDelete(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	key := "test:delete"
	value := "to be deleted"

	// Set a value
	client.Set(key, value, 1*time.Minute)

	// Verify it exists
	_, found, _ := client.Get(key)
	if !found {
		t.Fatal("Expected key to exist before deletion")
	}

	// Delete it
	err = client.Delete(key)
	if err != nil {
		t.Fatalf("Failed to delete key: %v", err)
	}

	// Verify it's gone
	_, found, _ = client.Get(key)
	if found {
		t.Fatal("Expected key to be deleted")
	}
}

func TestStats(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	// Perform some operations
	client.Set("test:stats1", "value1", 1*time.Minute)
	client.Get("test:stats1") // Hit
	client.Get("test:stats2") // Miss

	stats := client.Stats()

	if stats.Hits != 1 {
		t.Errorf("Expected 1 hit, got %d", stats.Hits)
	}

	if stats.Misses != 1 {
		t.Errorf("Expected 1 miss, got %d", stats.Misses)
	}

	hitRate := stats.HitRate()
	expectedRate := 0.5
	if hitRate != expectedRate {
		t.Errorf("Expected hit rate %v, got %v", expectedRate, hitRate)
	}

	// Clean up
	client.Delete("test:stats1")
}

func TestPing(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	err = client.Ping()
	if err != nil {
		t.Fatalf("Expected ping to succeed, got %v", err)
	}
}

func TestTTLExpiration(t *testing.T) {
	client, err := NewClient("localhost:6379")
	if err != nil {
		t.Skipf("Redis not available: %v", err)
	}
	defer client.Close()

	key := "test:ttl"
	value := "expires soon"

	// Set with 1 second TTL
	err = client.Set(key, value, 1*time.Second)
	if err != nil {
		t.Fatalf("Failed to set value: %v", err)
	}

	// Should exist immediately
	_, found, _ := client.Get(key)
	if !found {
		t.Fatal("Expected key to exist immediately after setting")
	}

	// Wait for expiration
	time.Sleep(1500 * time.Millisecond)

	// Should be gone
	_, found, _ = client.Get(key)
	if found {
		t.Fatal("Expected key to be expired")
	}
}
