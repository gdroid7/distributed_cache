# Phase 2: Distributed Systems Basics - Theory Notes

## What is a Distributed Cache?

A distributed cache is a caching system that spans multiple servers or nodes, allowing them to share cached data. Unlike a local in-memory cache (Phase 1) that exists only on one server, a distributed cache enables multiple application instances to access the same cached data.

### Why Distributed Caching?

**Problem**: In Phase 1, each server had its own cache. If you had 3 servers:
- Server 1 caches customer "Alice"
- Server 2 doesn't have "Alice" in cache
- Server 3 doesn't have "Alice" in cache

Result: 2 out of 3 requests for "Alice" would be cache misses!

**Solution**: Use a shared cache (Redis) that all servers can access.

```
Before (Local Cache):
┌─────────┐  ┌─────────┐  ┌─────────┐
│ Server1 │  │ Server2 │  │ Server3 │
│ Cache A │  │ Cache B │  │ Cache C │
└─────────┘  └─────────┘  └─────────┘
     ↓            ↓            ↓
┌────────────────────────────────────┐
│          Database                  │
└────────────────────────────────────┘

After (Distributed Cache):
┌─────────┐  ┌─────────┐  ┌─────────┐
│ Server1 │  │ Server2 │  │ Server3 │
└────┬────┘  └────┬────┘  └────┬────┘
     │            │            │
     └────────────┼────────────┘
                  ↓
          ┌──────────────┐
          │    Redis     │
          │ (Shared Cache)│
          └──────┬───────┘
                 ↓
          ┌──────────────┐
          │   Database   │
          └──────────────┘
```

## Redis: The Distributed Cache

### What is Redis?

Redis (Remote Dictionary Server) is an in-memory data structure store used as:
- Database
- Cache
- Message broker
- Session store

### Key Features

1. **In-Memory Storage**: Data stored in RAM for fast access (< 1ms latency)
2. **Persistence**: Optional disk persistence for durability
3. **Data Structures**: Strings, hashes, lists, sets, sorted sets
4. **Atomic Operations**: Thread-safe operations
5. **Pub/Sub**: Message broadcasting
6. **Replication**: Master-slave replication for high availability

### Why Redis for Caching?

- **Speed**: Sub-millisecond response times
- **Simple**: Easy to use key-value API
- **Reliable**: Battle-tested in production (Twitter, GitHub, Stack Overflow)
- **Scalable**: Can handle millions of operations per second
- **Free**: Open source

## Connection Pooling

### The Problem

Creating a new TCP connection for every Redis operation is expensive:
- TCP handshake: ~3ms
- TLS handshake (if encrypted): ~10ms
- Connection overhead: Memory and CPU

If you make 1000 requests/second, that's 1000 new connections/second!

### The Solution: Connection Pool

A connection pool maintains a set of reusable connections:

```
Connection Pool (10 connections):
┌─────────────────────────────────────┐
│  [Conn1] [Conn2] [Conn3] ... [Conn10] │
│   idle    active   idle       idle   │
└─────────────────────────────────────┘

Request Flow:
1. App needs to query Redis
2. Borrow idle connection from pool
3. Use connection for query
4. Return connection to pool (don't close!)
5. Connection available for next request
```

### Benefits

- **Performance**: Reuse connections (no handshake overhead)
- **Resource Management**: Limit max connections
- **Efficiency**: Share connections across requests

### Configuration

```go
redis.Options{
    PoolSize:     10,  // Max connections
    MinIdleConns: 5,   // Keep 5 connections ready
}
```

## Serialization

### The Problem

Redis stores data as strings (bytes). How do we store complex objects?

```go
type Customer struct {
    ID     string
    Name   string
    Points int
}
```

We can't just send this struct to Redis!

### The Solution: JSON Serialization

Convert objects to JSON strings:

```
Go Struct → JSON String → Redis
Customer{ID: "123", Name: "Alice", Points: 100}
    ↓
"{\"id\":\"123\",\"name\":\"Alice\",\"points\":100}"
    ↓
Redis: SET customer:123 "{\"id\":\"123\",...}"

Redis → JSON String → Go Struct
Redis: GET customer:123
    ↓
"{\"id\":\"123\",\"name\":\"Alice\",\"points\":100}"
    ↓
Customer{ID: "123", Name: "Alice", Points: 100}
```

### Why JSON?

- **Human-readable**: Easy to debug
- **Language-agnostic**: Works with any programming language
- **Flexible**: Easy to add/remove fields
- **Standard**: Built-in support in most languages

### Alternatives

- **Protocol Buffers**: Faster, smaller, but requires schema
- **MessagePack**: Faster than JSON, but less readable
- **Plain strings**: Only for simple data

## Network Communication

### TCP vs UDP

**TCP (Transmission Control Protocol)**:
- Reliable: Guarantees delivery
- Ordered: Packets arrive in order
- Connection-based: Handshake required
- Use case: Redis, HTTP, databases

**UDP (User Datagram Protocol)**:
- Unreliable: No delivery guarantee
- Unordered: Packets may arrive out of order
- Connectionless: No handshake
- Use case: Video streaming, gaming, DNS

Redis uses TCP because cache data must be reliable!

### Latency Considerations

Network latency affects cache performance:

```
Local Cache (Phase 1):
Memory access: 0.1ms

Distributed Cache (Phase 2):
Network latency: 0.5ms
Redis operation: 0.5ms
Total: 1ms

Database:
Network latency: 1ms
Query execution: 10ms
Total: 11ms
```

Even with network overhead, Redis is 10x faster than database!

## Consistency Models

### What is Consistency?

When multiple servers share data, how do we ensure they all see the same data?

### Eventual Consistency

Redis uses **eventual consistency**:
- Updates may not be immediately visible to all servers
- Eventually, all servers will see the update
- Trade-off: Speed vs. Consistency

```
Timeline:
T0: Server A writes "Alice: 100 points" to Redis
T1: Server B reads "Alice: 100 points" ✓ (fast propagation)
T2: Server C reads "Alice: 100 points" ✓

In practice, propagation is < 1ms, so it feels instant!
```

### CAP Theorem

You can only have 2 out of 3:
- **C**onsistency: All nodes see the same data
- **A**vailability: System always responds
- **P**artition tolerance: System works despite network failures

Redis chooses: **AP** (Availability + Partition tolerance)
- Prioritizes speed and availability
- Accepts eventual consistency

## Fallback Strategies

### Why Fallback?

What if Redis crashes? Your app shouldn't crash too!

### Circuit Breaker Pattern

```
States:
┌─────────────────────────────────────┐
│ CLOSED (Normal Operation)           │
│ ↓ (5 failures in 10 seconds)       │
│ OPEN (Redis Unavailable)            │
│ ↓ (Wait 30 seconds)                 │
│ HALF-OPEN (Testing Recovery)        │
│ ↓ (Success)                         │
│ CLOSED (Recovered)                  │
└─────────────────────────────────────┘
```

### Graceful Degradation

When Redis fails:
1. Detect failure (circuit breaker opens)
2. Fallback to database
3. Continue serving requests (slower, but working!)
4. Periodically test Redis (circuit breaker half-open)
5. Recover automatically when Redis is back

```go
func GetCustomer(id string) Customer {
    // Try Redis first
    if redisHealthy {
        customer, found := redis.Get(id)
        if found {
            return customer
        }
    }
    
    // Fallback to database
    customer := database.Get(id)
    
    // Try to cache for next time
    if redisHealthy {
        redis.Set(id, customer)
    }
    
    return customer
}
```

## Performance Metrics

### Key Metrics

1. **Hit Rate**: % of requests served from cache
   - Good: > 80%
   - Excellent: > 90%

2. **Latency**: Time to retrieve data
   - Redis: 1-2ms
   - Database: 10-50ms

3. **Throughput**: Requests per second
   - Redis: 100,000+ ops/sec
   - Database: 1,000-10,000 ops/sec

4. **Connection Pool Utilization**
   - Healthy: 50-70% active
   - Overloaded: > 90% active (need more connections)

### Monitoring

Track these metrics in production:
- Cache hit rate
- Average latency (p50, p95, p99)
- Error rate
- Connection pool stats
- Redis memory usage

## Real-World Use Cases

### 1. Session Storage
Store user sessions across multiple web servers
- User logs in on Server A
- Session stored in Redis
- User's next request goes to Server B
- Server B reads session from Redis
- Seamless experience!

### 2. API Rate Limiting
Track API usage across multiple servers
- User makes request to Server A
- Server A increments counter in Redis
- User makes request to Server B
- Server B reads counter from Redis
- Consistent rate limiting!

### 3. Real-Time Analytics
Aggregate data from multiple sources
- Server A: 100 page views
- Server B: 150 page views
- Server C: 200 page views
- Redis: Total = 450 page views (real-time!)

### 4. Leaderboards
Gaming leaderboards with millions of players
- Use Redis Sorted Sets
- O(log N) insertion and retrieval
- Real-time rankings

## Best Practices

### 1. Use Connection Pooling
Always use a connection pool, never create new connections per request.

### 2. Set Appropriate TTLs
Don't cache forever! Set expiration times:
- User sessions: 30 minutes
- Product data: 1 hour
- Static content: 24 hours

### 3. Handle Failures Gracefully
Always have a fallback plan (database, default values, etc.)

### 4. Monitor Everything
Track hit rates, latency, errors, and resource usage.

### 5. Use Namespaced Keys
Organize keys with prefixes:
- `customer:123`
- `session:abc`
- `product:456`

### 6. Serialize Efficiently
Use JSON for flexibility, Protocol Buffers for performance.

### 7. Limit Payload Size
Don't cache huge objects (> 1MB). Cache smaller, frequently accessed data.

## Common Pitfalls

### 1. Cache Stampede
Problem: Cache expires, 1000 requests hit database simultaneously

Solution: Use locks or stale-while-revalidate pattern

### 2. Hot Keys
Problem: One key accessed by all servers (celebrity user)

Solution: Use local cache + Redis, or shard the key

### 3. Memory Overflow
Problem: Redis runs out of memory

Solution: Set maxmemory and eviction policy (LRU)

### 4. Network Latency
Problem: Redis in different datacenter (50ms latency)

Solution: Deploy Redis close to application servers

### 5. Thundering Herd
Problem: Many servers try to reconnect to Redis simultaneously

Solution: Add random jitter to retry delays

## Summary

Distributed caching with Redis provides:
- ✅ Shared cache across multiple servers
- ✅ Sub-millisecond latency
- ✅ High throughput (100K+ ops/sec)
- ✅ Connection pooling for efficiency
- ✅ JSON serialization for flexibility
- ✅ Graceful degradation with fallback
- ✅ Eventual consistency (fast and available)

Next: Phase 3 will add rate limiting to protect APIs from abuse!
