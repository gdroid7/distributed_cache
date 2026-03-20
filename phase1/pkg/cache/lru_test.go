package cache

import (
	"sync"
	"testing"
	"time"
)

// TestNewLRUCache tests cache initialization
func TestNewLRUCache(t *testing.T) {
	cache := NewLRUCache(10)

	if cache == nil {
		t.Fatal("NewLRUCache returned nil")
	}

	if cache.capacity != 10 {
		t.Errorf("capacity = %d, want 10", cache.capacity)
	}

	if cache.cache == nil {
		t.Error("cache map is nil")
	}

	if cache.head == nil || cache.tail == nil {
		t.Error("head or tail is nil")
	}

	// Head and tail should be connected
	if cache.head.Next != cache.tail || cache.tail.Prev != cache.head {
		t.Error("head and tail are not properly connected")
	}
}

// TestLRUCache_PutAndGet tests basic put and get operations
func TestLRUCache_PutAndGet(t *testing.T) {
	cache := NewLRUCache(3)

	// Test 1: Put and get a single item
	cache.Put("key1", "value1", 0)
	value, found := cache.Get("key1")

	if !found {
		t.Error("key1 not found after Put")
	}

	if value != "value1" {
		t.Errorf("Get(key1) = %v, want value1", value)
	}

	// Test 2: Get non-existent key
	_, found = cache.Get("nonexistent")
	if found {
		t.Error("found non-existent key")
	}

	// Test 3: Overwrite existing key
	cache.Put("key1", "new-value1", 0)
	value, found = cache.Get("key1")

	if !found {
		t.Error("key1 not found after overwrite")
	}

	if value != "new-value1" {
		t.Errorf("Get(key1) = %v, want new-value1", value)
	}
}

// TestLRUCache_Eviction tests LRU eviction policy
func TestLRUCache_Eviction(t *testing.T) {
	cache := NewLRUCache(3)

	// Fill cache to capacity
	cache.Put("key1", "value1", 0)
	cache.Put("key2", "value2", 0)
	cache.Put("key3", "value3", 0)

	// Verify all keys exist
	if _, found := cache.Get("key1"); !found {
		t.Error("key1 not found")
	}
	if _, found := cache.Get("key2"); !found {
		t.Error("key2 not found")
	}
	if _, found := cache.Get("key3"); !found {
		t.Error("key3 not found")
	}

	// Add 4th item - should evict key1 (least recently used)
	cache.Put("key4", "value4", 0)

	// key1 should be evicted
	if _, found := cache.Get("key1"); found {
		t.Error("key1 should have been evicted")
	}

	// Other keys should still exist
	if _, found := cache.Get("key2"); !found {
		t.Error("key2 should still exist")
	}
	if _, found := cache.Get("key3"); !found {
		t.Error("key3 should still exist")
	}
	if _, found := cache.Get("key4"); !found {
		t.Error("key4 should exist")
	}
}

// TestLRUCache_LRUOrder tests that access updates LRU order
func TestLRUCache_LRUOrder(t *testing.T) {
	cache := NewLRUCache(3)

	// Fill cache
	cache.Put("key1", "value1", 0)
	cache.Put("key2", "value2", 0)
	cache.Put("key3", "value3", 0)

	// Access key1 to make it most recently used
	cache.Get("key1")

	// Add key4 - should evict key2 (now least recently used)
	cache.Put("key4", "value4", 0)

	// key2 should be evicted (not key1)
	if _, found := cache.Get("key2"); found {
		t.Error("key2 should have been evicted")
	}

	// key1 should still exist (was accessed recently)
	if _, found := cache.Get("key1"); !found {
		t.Error("key1 should still exist")
	}
}

// TestLRUCache_TTL tests time-to-live expiration
func TestLRUCache_TTL(t *testing.T) {
	cache := NewLRUCache(10)

	// Put item with 100ms TTL
	cache.Put("key1", "value1", 100*time.Millisecond)

	// Should exist immediately
	if _, found := cache.Get("key1"); !found {
		t.Error("key1 should exist immediately after Put")
	}

	// Wait for expiration
	time.Sleep(150 * time.Millisecond)

	// Should be expired now
	if _, found := cache.Get("key1"); found {
		t.Error("key1 should have expired")
	}
}

// TestLRUCache_Concurrent tests thread safety
func TestLRUCache_Concurrent(t *testing.T) {
	cache := NewLRUCache(100)
	var wg sync.WaitGroup

	// Concurrent writes
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := string(rune('a' + n))
			cache.Put(key, n, 0)
		}(i)
	}

	// Concurrent reads
	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			key := string(rune('a' + n))
			cache.Get(key)
		}(i)
	}

	wg.Wait()

	// If we get here without panic, thread safety works
	t.Log("Concurrent operations completed successfully")
}

// TestLRUCache_Metrics tests hit/miss tracking
func TestLRUCache_Metrics(t *testing.T) {
	cache := NewLRUCache(10)

	// Initial metrics should be zero
	stats := cache.Stats()
	if stats.Hits != 0 || stats.Misses != 0 {
		t.Errorf("initial stats should be zero, got hits=%d misses=%d", stats.Hits, stats.Misses)
	}

	// Put and get (hit)
	cache.Put("key1", "value1", 0)
	cache.Get("key1")

	stats = cache.Stats()
	if stats.Hits != 1 {
		t.Errorf("hits = %d, want 1", stats.Hits)
	}

	// Get non-existent key (miss)
	cache.Get("nonexistent")

	stats = cache.Stats()
	if stats.Misses != 1 {
		t.Errorf("misses = %d, want 1", stats.Misses)
	}

	// Calculate hit rate
	hitRate := stats.HitRate()
	expectedRate := 1.0 / 2.0 // 1 hit out of 2 total requests
	if hitRate != expectedRate {
		t.Errorf("hit rate = %f, want %f", hitRate, expectedRate)
	}
}

// TestLRUCache_Clear tests clearing the cache
func TestLRUCache_Clear(t *testing.T) {
	cache := NewLRUCache(10)

	// Add some items
	cache.Put("key1", "value1", 0)
	cache.Put("key2", "value2", 0)
	cache.Put("key3", "value3", 0)

	// Verify items exist before clear
	stats := cache.Stats()
	if stats.Size != 3 {
		t.Errorf("size before clear = %d, want 3", stats.Size)
	}

	// Clear cache
	cache.Clear()

	// Check size is zero
	stats = cache.Stats()
	if stats.Size != 0 {
		t.Errorf("size after clear = %d, want 0", stats.Size)
	}

	// Stats should be reset
	if stats.Hits != 0 || stats.Misses != 0 {
		t.Errorf("stats should be reset after Clear, got hits=%d misses=%d", stats.Hits, stats.Misses)
	}

	// Verify items are actually gone (these will increment misses, but that's after Clear)
	if _, found := cache.Get("key1"); found {
		t.Error("key1 should be cleared")
	}
	if _, found := cache.Get("key2"); found {
		t.Error("key2 should be cleared")
	}
	if _, found := cache.Get("key3"); found {
		t.Error("key3 should be cleared")
	}
}
