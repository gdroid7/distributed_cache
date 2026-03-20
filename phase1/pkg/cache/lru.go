package cache

import (
	"sync"
	"time"
)

// LRUCache implements a thread-safe LRU (Least Recently Used) cache
// Uses HashMap for O(1) lookups and Doubly Linked List for O(1) reordering
type LRUCache struct {
	capacity int                // Maximum number of items
	cache    map[string]*Node   // HashMap for O(1) lookups
	head     *Node              // Dummy head (MRU side - most recently used)
	tail     *Node              // Dummy tail (LRU side - least recently used)
	mutex    sync.RWMutex       // Thread safety
	hits     int64              // Cache hit counter
	misses   int64              // Cache miss counter
}

// NewLRUCache creates a new LRU cache with the specified capacity
func NewLRUCache(capacity int) *LRUCache {
	cache := &LRUCache{
		capacity: capacity,
		cache:    make(map[string]*Node),
		head:     &Node{}, // Dummy head
		tail:     &Node{}, // Dummy tail
	}

	// Connect head and tail
	cache.head.Next = cache.tail
	cache.tail.Prev = cache.head

	return cache
}

// Get retrieves a value from the cache
// Returns (value, true) if found, (nil, false) if not found or expired
func (c *LRUCache) Get(key string) (interface{}, bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	node, found := c.cache[key]
	if !found {
		c.misses++
		return nil, false
	}

	// Check if expired
	if node.IsExpired() {
		c.removeNode(node)
		delete(c.cache, key)
		c.misses++
		return nil, false
	}

	// Move to front (most recently used)
	c.moveToFront(node)
	c.hits++

	return node.Value, true
}

// Put adds or updates a key-value pair in the cache
// ttl: time-to-live duration (0 = no expiration)
func (c *LRUCache) Put(key string, value interface{}, ttl time.Duration) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Check if key already exists
	if node, found := c.cache[key]; found {
		// Update existing node
		node.Value = value
		if ttl > 0 {
			node.ExpiresAt = time.Now().Add(ttl)
		} else {
			node.ExpiresAt = time.Time{} // No expiration
		}
		c.moveToFront(node)
		return
	}

	// Create new node
	node := &Node{
		Key:   key,
		Value: value,
	}

	if ttl > 0 {
		node.ExpiresAt = time.Now().Add(ttl)
	}

	// Add to cache
	c.cache[key] = node
	c.addToFront(node)

	// Check if we exceeded capacity
	if len(c.cache) > c.capacity {
		// Evict least recently used (tail)
		lru := c.tail.Prev
		c.removeNode(lru)
		delete(c.cache, lru.Key)
	}
}

// addToFront adds a node to the front of the list (most recently used)
func (c *LRUCache) addToFront(node *Node) {
	node.Next = c.head.Next
	node.Prev = c.head
	c.head.Next.Prev = node
	c.head.Next = node
}

// removeNode removes a node from the list
func (c *LRUCache) removeNode(node *Node) {
	node.Prev.Next = node.Next
	node.Next.Prev = node.Prev
}

// moveToFront moves an existing node to the front (most recently used)
func (c *LRUCache) moveToFront(node *Node) {
	c.removeNode(node)
	c.addToFront(node)
}

// Clear removes all items from the cache and resets metrics
func (c *LRUCache) Clear() {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	// Clear the map
	c.cache = make(map[string]*Node)

	// Reset the list
	c.head.Next = c.tail
	c.tail.Prev = c.head

	// Reset metrics
	c.hits = 0
	c.misses = 0
}

// Stats returns cache statistics
func (c *LRUCache) Stats() CacheStats {
	c.mutex.RLock()
	defer c.mutex.RUnlock()

	return CacheStats{
		Hits:     c.hits,
		Misses:   c.misses,
		Size:     len(c.cache),
		Capacity: c.capacity,
	}
}

// CacheStats holds cache performance metrics
type CacheStats struct {
	Hits     int64 // Number of cache hits
	Misses   int64 // Number of cache misses
	Size     int   // Current number of items
	Capacity int   // Maximum capacity
}

// HitRate calculates the cache hit rate (0.0 to 1.0)
func (s CacheStats) HitRate() float64 {
	total := s.Hits + s.Misses
	if total == 0 {
		return 0.0
	}
	return float64(s.Hits) / float64(total)
}

// MissRate calculates the cache miss rate (0.0 to 1.0)
func (s CacheStats) MissRate() float64 {
	return 1.0 - s.HitRate()
}
