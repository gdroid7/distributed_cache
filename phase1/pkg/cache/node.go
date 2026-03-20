package cache

import "time"

// Node represents a node in the doubly linked list
// Each node stores a key-value pair and pointers to prev/next nodes
type Node struct {
	Key   string      // Cache key (e.g., "customer:123")
	Value interface{} // Cached data (e.g., customer object)
	Prev  *Node       // Pointer to previous node (towards MRU)
	Next  *Node       // Pointer to next node (towards LRU)
	
	// TTL support
	ExpiresAt time.Time // When this entry expires (zero value = no expiration)
}

// IsExpired checks if the node has expired based on TTL
func (n *Node) IsExpired() bool {
	// If ExpiresAt is zero value, it never expires
	if n.ExpiresAt.IsZero() {
		return false
	}
	return time.Now().After(n.ExpiresAt)
}
