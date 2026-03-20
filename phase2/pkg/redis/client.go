package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// Client wraps Redis client with additional functionality
type Client struct {
	client *redis.Client
	ctx    context.Context

	// Metrics
	hits   int64
	misses int64
}

// NewClient creates a new Redis client
func NewClient(addr string) (*Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:         addr,
		Password:     "",
		DB:           0,
		PoolSize:     10,
		MinIdleConns: 5,
	})

	ctx := context.Background()

	// Test connection
	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	return &Client{
		client: rdb,
		ctx:    ctx,
	}, nil
}

// Get retrieves a value from Redis
func (c *Client) Get(key string) (interface{}, bool, error) {
	val, err := c.client.Get(c.ctx, key).Result()
	if err == redis.Nil {
		c.misses++
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	c.hits++

	// Try to unmarshal as JSON
	var result interface{}
	if err := json.Unmarshal([]byte(val), &result); err != nil {
		// Return as string if not JSON
		return val, true, nil
	}

	return result, true, nil
}

// Set stores a value in Redis with TTL
func (c *Client) Set(key string, value interface{}, ttl time.Duration) error {
	// Serialize to JSON
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return c.client.Set(c.ctx, key, data, ttl).Err()
}

// Delete removes a key from Redis
func (c *Client) Delete(key string) error {
	return c.client.Del(c.ctx, key).Err()
}

// Ping checks if Redis is available
func (c *Client) Ping() error {
	return c.client.Ping(c.ctx).Err()
}

// Stats returns cache statistics
func (c *Client) Stats() Stats {
	poolStats := c.client.PoolStats()

	return Stats{
		Hits:        c.hits,
		Misses:      c.misses,
		PoolSize:    poolStats.TotalConns,
		IdleConns:   poolStats.IdleConns,
		ActiveConns: poolStats.TotalConns - poolStats.IdleConns,
	}
}

// Close closes the Redis connection
func (c *Client) Close() error {
	return c.client.Close()
}

// Keys returns all keys matching a pattern with their values and TTL
func (c *Client) Keys(pattern string) ([]KeyInfo, error) {
	keys, err := c.client.Keys(c.ctx, pattern).Result()
	if err != nil {
		return nil, err
	}

	var result []KeyInfo
	for _, key := range keys {
		val, err := c.client.Get(c.ctx, key).Result()
		if err != nil {
			continue
		}

		ttl, err := c.client.TTL(c.ctx, key).Result()
		if err != nil {
			ttl = -1
		}

		// Try to pretty-print JSON
		var pretty interface{}
		if jsonErr := json.Unmarshal([]byte(val), &pretty); jsonErr != nil {
			pretty = val
		}

		result = append(result, KeyInfo{
			Key:   key,
			Value: pretty,
			TTL:   int64(ttl.Seconds()),
		})
	}
	return result, nil
}

// KeyInfo holds a Redis key with its value and TTL
type KeyInfo struct {
	Key   string      `json:"key"`
	Value interface{} `json:"value"`
	TTL   int64       `json:"ttl_seconds"`
}

// Stats holds cache statistics
type Stats struct {
	Hits        int64
	Misses      int64
	PoolSize    uint32
	IdleConns   uint32
	ActiveConns uint32
}

// HitRate calculates the cache hit rate
func (s Stats) HitRate() float64 {
	total := s.Hits + s.Misses
	if total == 0 {
		return 0.0
	}
	return float64(s.Hits) / float64(total)
}
