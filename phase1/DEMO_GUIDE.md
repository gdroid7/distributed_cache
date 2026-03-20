# Phase 1 Demo Guide

## Quick Start

### 1. Start the Server
```bash
cd phase1
go run cmd/server/main.go
```

You should see:
```
🚀 Coffee Shop Cache Server starting on http://localhost:8080
📊 Dashboard: http://localhost:8080
📡 API: http://localhost:8080/api/cache/stats
```

### 2. Open the Dashboard
Open your browser and go to:
```
http://localhost:8080
```

You'll see a beautiful dashboard with:
- Real-time cache statistics
- Customer lookup demo
- Performance load test

### 3. Run the Demo Script (Optional)
In a new terminal:
```bash
cd phase1
./scripts/demo.sh
```

This will run automated tests and show performance metrics.

---

## Dashboard Features

### 📊 Real-Time Stats
- **Cache Hits**: Number of successful cache lookups
- **Cache Misses**: Number of failed cache lookups (had to fetch from DB)
- **Hit Rate**: Percentage of requests served from cache
- **Cache Size**: Current items / Maximum capacity

### 🧑‍💼 Customer Lookup Demo
1. Click **"Lookup with Cache"** to simulate a customer lookup using cache
2. Click **"Lookup without Cache"** to simulate direct database query
3. Compare the latency difference!

**Expected Results**:
- With Cache (hit): ~2ms ⚡
- Without Cache: ~45ms 🐌
- **22x faster with cache!**

### 🚀 Performance Load Test
1. Click **"Run Load Test"** to simulate 100 customer lookups
2. Watch the comparison between cached vs non-cached performance

**Expected Results**:
- Without Cache: ~4500ms (100 requests × 45ms each)
- With Cache: ~500ms (90% hit rate)
- **9x faster overall!**

---

## API Endpoints

### Get Value from Cache
```bash
curl "http://localhost:8080/api/cache/get?key=customer:123"
```

Response:
```json
{
  "key": "customer:123",
  "found": true,
  "value": {...},
  "latency": 2
}
```

### Set Value in Cache
```bash
curl -X POST http://localhost:8080/api/cache/set \
  -H "Content-Type: application/json" \
  -d '{
    "key": "customer:123",
    "value": {"name": "John", "points": 100},
    "ttl": 300
  }'
```

### Get Statistics
```bash
curl http://localhost:8080/api/cache/stats
```

Response:
```json
{
  "hits": 85,
  "misses": 15,
  "size": 10,
  "capacity": 1000,
  "hit_rate": "85.00%",
  "miss_rate": "15.00%"
}
```

### Clear Cache
```bash
curl -X POST http://localhost:8080/api/cache/clear
```

---

## Demo Scenarios

### Scenario 1: First-Time Customer
```bash
# First lookup (cache miss)
curl "http://localhost:8080/api/demo/customer?id=999&use_cache=true"
# Result: ~45ms (database query)

# Second lookup (cache hit)
curl "http://localhost:8080/api/demo/customer?id=999&use_cache=true"
# Result: ~2ms (from cache) - 22x faster!
```

### Scenario 2: Rush Hour Simulation
```bash
# Simulate 10 customers ordering coffee
for i in {1..10}; do
  curl -s "http://localhost:8080/api/demo/customer?id=$i&use_cache=true"
done

# Check hit rate
curl http://localhost:8080/api/cache/stats
# Expected: 90% hit rate after first round
```

### Scenario 3: Cache Expiration
```bash
# Set customer with 5-second TTL
curl -X POST http://localhost:8080/api/cache/set \
  -d '{"key":"temp:123","value":"test","ttl":5}'

# Get immediately (should work)
curl "http://localhost:8080/api/cache/get?key=temp:123"

# Wait 6 seconds
sleep 6

# Get again (should be expired)
curl "http://localhost:8080/api/cache/get?key=temp:123"
```

---

## Performance Metrics

### Without Cache
- Average latency: 45ms per request
- Database queries: 100% of requests
- Throughput: ~22 requests/second

### With Cache (85% hit rate)
- Average latency: 8.7ms per request
  - Cache hits (85%): 2ms
  - Cache misses (15%): 45ms
- Database queries: 15% of requests
- Throughput: ~115 requests/second

### Improvement
- **5.2x faster** average response time
- **85% reduction** in database load
- **5.2x higher** throughput

---

## Troubleshooting

### Server won't start
```bash
# Check if port 8080 is already in use
lsof -i :8080

# Kill the process if needed
kill -9 <PID>
```

### Dashboard not loading
1. Make sure server is running
2. Check browser console for errors
3. Try clearing browser cache

### Demo script fails
```bash
# Install jq (for JSON parsing)
brew install jq  # macOS
# or
sudo apt-get install jq  # Linux
```

---

## Next Steps

After completing the demo:
1. Review the code in `pkg/cache/lru.go`
2. Check test coverage: `go test ./pkg/cache/... -cover`
3. Experiment with different cache sizes
4. Try implementing additional features (see Phase 1 README)

---

## Stakeholder Presentation

Use these talking points when presenting:

1. **Problem**: Database queries are slow (45ms each)
2. **Solution**: LRU cache stores frequently accessed data in memory
3. **Results**: 
   - 22x faster for cached data
   - 85% reduction in database load
   - 5.2x overall performance improvement
4. **Business Value**:
   - Faster customer experience
   - Lower infrastructure costs
   - Higher throughput capacity

Show the dashboard during presentation for visual impact! 📊
