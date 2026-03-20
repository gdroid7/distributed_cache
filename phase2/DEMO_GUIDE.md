# Phase 2 Demo Guide

## Overview
This demo showcases a distributed caching system where multiple coffee shop branches share customer data through Redis.

## Prerequisites

1. **Docker** installed and running
2. **Go 1.21+** installed
3. **Phase 2 dependencies** installed

## Quick Start

### 1. Start Redis and MySQL

```bash
cd phase2
docker compose up -d
```

Verify Redis is running:
```bash
docker ps
# Should show coffee-shop-redis container running

redis-cli ping
# Should return: PONG
```

### 2. Start Branch A Server

```bash
# Terminal 1
cd phase2
go run cmd/branch-a/main.go
```

You should see:
```
✅ Connected to Redis
🏪 Branch A starting on http://localhost:8081
```

### 3. Start Branch B Server

```bash
# Terminal 2
cd phase2
go run cmd/branch-b/main.go
```

You should see:
```
✅ Connected to Redis
🏪 Branch B starting on http://localhost:8082
```

### 4. Open Visual Dashboard

Open your browser to:
```
http://localhost:8081/distributed-demo.html
```

## Demo Scenarios

### Scenario 1: Cross-Branch Data Sync

**Story**: Sarah visits Branch A and earns loyalty points. Then she visits Branch B. Watch how Branch B instantly sees her updated points!

**Steps**:
1. Click "Scenario 1: Cross-Branch Sync" button
2. Watch the activity logs in both branches
3. Notice how Branch B retrieves Sarah's data from Redis (cache hit!)

**What's Happening**:
- Branch A updates Sarah's points → Saves to Redis
- Branch B looks up Sarah → Finds data in Redis (no database query needed!)
- Data synced across branches in < 2ms

**Key Observation**: Both branches share the same cache, enabling instant data sync.

### Scenario 2: Cache Performance

**Story**: Multiple lookups for the same customer. First lookup is slow (database), subsequent lookups are fast (Redis cache).

**Steps**:
1. Click "Scenario 2: Cache Performance" button
2. Watch the latency numbers in the activity log
3. Notice the dramatic speed improvement

**What's Happening**:
- First lookup: Cache MISS → Database query (45ms)
- Second lookup: Cache HIT → Redis (1-2ms)
- Third lookup: Cache HIT → Redis (1-2ms)

**Key Observation**: Cache makes subsequent lookups 20x faster!

## Manual Testing

### Test 1: Add Customer Points (Branch A)

```bash
curl -X POST http://localhost:8081/api/customer/set \
  -H "Content-Type: application/json" \
  -d '{"id":"alice","name":"Alice","points":150}'
```

### Test 2: Lookup Customer (Branch B)

```bash
curl http://localhost:8082/api/customer/get?id=alice
```

Expected response:
```json
{
  "customer": {
    "id": "alice",
    "name": "Alice",
    "points": 150,
    "branch": "Branch A",
    "time": "2026-03-13T..."
  },
  "from_cache": true,
  "branch": "Branch B",
  "latency_ms": 1
}
```

Notice:
- `from_cache: true` → Data came from Redis
- `latency_ms: 1` → Very fast!
- `branch: "Branch B"` → Retrieved by Branch B
- Customer was created by Branch A but visible to Branch B!

### Test 3: View Statistics

```bash
# Branch A stats
curl http://localhost:8081/api/stats

# Branch B stats
curl http://localhost:8082/api/stats
```

### Test 4: Health Check

```bash
curl http://localhost:8081/health
curl http://localhost:8082/health
```

## Interactive Dashboard Features

### Branch Cards
- **Status Indicator**: Green dot = online, Red dot = offline
- **Action Buttons**: 
  - "Lookup Sarah" → Retrieve customer data
  - "Add 50 Points" → Update customer points
- **Activity Log**: Real-time log of cache operations
  - Green = Cache HIT (fast!)
  - Red = Cache MISS (slow)
  - Blue = Data UPDATE

### Redis Section
- **Cache Statistics**:
  - Total Hits: Number of successful cache lookups
  - Total Misses: Number of cache misses (database queries)
  - Hit Rate: Percentage of requests served from cache
  - Avg Latency: Average response time
- **Connection Pool**: Visual representation of 10 Redis connections
  - Green = Active (in use)
  - Gray = Idle (available)

### Demo Controls
- **Scenario Buttons**: Run automated demo scenarios
- **Clear Logs**: Reset activity logs and statistics

## Testing Fallback (Advanced)

### Simulate Redis Failure

1. Stop Redis:
```bash
docker stop coffee-shop-redis
```

2. Try to lookup a customer:
```bash
curl http://localhost:8081/api/customer/get?id=alice
```

3. Notice:
- Request still works! (fallback to database)
- Latency is higher (~45ms instead of 1ms)
- `from_cache: false`

4. Restart Redis:
```bash
docker start coffee-shop-redis
```

5. Try again:
- Cache is working again!
- Fast response times restored

## Performance Comparison

### Without Cache (Direct Database)
- Latency: 45ms per request
- Throughput: ~22 requests/second
- Database load: 100%

### With Redis Cache (85% hit rate)
- Latency: 5ms average (1ms cache hit, 45ms cache miss)
- Throughput: ~200 requests/second
- Database load: 15%

**Result**: 9x faster, 85% less database load!

## Troubleshooting

### Redis Connection Failed

**Error**: `failed to connect to Redis: dial tcp [::1]:6379: connect: connection refused`

**Solution**:
```bash
# Check if Redis is running
docker ps | grep redis

# If not running, start it
cd phase2
docker compose up -d redis

# Verify
redis-cli ping
```

### Port Already in Use

**Error**: `bind: address already in use`

**Solution**:
```bash
# Find process using port 8081
lsof -i :8081

# Kill the process
kill -9 <PID>

# Or use a different port in main.go
```

### Module Import Errors

**Error**: `could not import github.com/redis/go-redis/v9`

**Solution**:
```bash
cd distributed-cache-fundamentals
go get github.com/redis/go-redis/v9
go mod tidy
```

## Running Tests

```bash
# Run all tests
cd phase2
go test ./...

# Run with verbose output
go test -v ./pkg/redis/

# Run specific test
go test -v -run TestSetAndGet ./pkg/redis/
```

Note: Tests will skip if Redis is not running.

## Cleanup

```bash
# Stop servers (Ctrl+C in each terminal)

# Stop Docker containers
cd phase2
docker compose down

# Remove volumes (optional)
docker compose down -v
```

## Next Steps

After completing Phase 2:
1. Review theory notes: `THEORY_NOTES.md`
2. Update progress log: `../PROGRESS_LOG.md`
3. Create stakeholder summary: `STAKEHOLDER_SUMMARY.md`
4. Move to Phase 3: Rate Limiting

## Key Takeaways

✅ **Distributed caching** enables multiple servers to share data
✅ **Redis** provides sub-millisecond latency for cache operations
✅ **Connection pooling** improves performance and resource usage
✅ **JSON serialization** allows storing complex objects
✅ **Graceful degradation** ensures system works even if Redis fails
✅ **Real-world impact**: 9x faster, 85% less database load

## Demo Video Script

If recording a demo:

1. **Introduction** (30 seconds)
   - "This is a distributed cache system for a multi-branch coffee shop"
   - "Multiple branches share customer data through Redis"

2. **Architecture** (30 seconds)
   - Show diagram: Branch A + Branch B → Redis → Database
   - Explain: "All branches connect to the same Redis cache"

3. **Scenario 1** (1 minute)
   - Run cross-branch sync scenario
   - Highlight: "Data synced in < 2ms!"

4. **Scenario 2** (1 minute)
   - Run cache performance scenario
   - Highlight: "20x faster with cache!"

5. **Statistics** (30 seconds)
   - Show hit rate, latency, connection pool
   - Highlight: "85% hit rate, 1ms average latency"

6. **Conclusion** (30 seconds)
   - "This is how companies like Twitter, GitHub, and Stack Overflow scale"
   - "Next: Rate limiting to protect APIs"

Total: ~4 minutes
