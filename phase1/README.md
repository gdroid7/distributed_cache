# Phase 1: Coffee Shop Loyalty Cache

## Overview
Build an in-memory LRU cache to store customer loyalty data for a coffee shop chain.

## Learning Objectives
- Understand cache fundamentals (hit/miss, eviction)
- Implement LRU eviction with HashMap + Doubly Linked List
- Build thread-safe concurrent cache
- Measure cache performance (hit rate, latency)
- Create visual demo dashboard

## Project Structure
```
phase1/
├── README.md              # This file
├── THEORY_NOTES.md        # Caching concepts and diagrams
├── pkg/
│   └── cache/
│       ├── lru.go         # LRU cache implementation
│       ├── lru_test.go    # Unit tests (TDD)
│       ├── node.go        # Doubly linked list node
│       └── metrics.go     # Hit/miss tracking
├── cmd/
│   └── server/
│       └── main.go        # HTTP server
├── web/
│   ├── static/
│   │   ├── index.html     # Dashboard
│   │   ├── style.css      # Styling
│   │   └── app.js         # Interactive demo
│   └── templates/
└── scripts/
    ├── demo.sh            # Run demo
    └── load-test.sh       # Performance testing
```

## Implementation Steps

### Step 1: Core Data Structures (TDD)
- [ ] Create Node struct (doubly linked list)
- [ ] Create LRUCache struct
- [ ] Write tests first (TDD approach)

### Step 2: Basic Operations
- [ ] Implement Get() with tests
- [ ] Implement Put() with tests
- [ ] Implement eviction logic with tests

### Step 3: Thread Safety
- [ ] Add mutex for concurrent access
- [ ] Test with multiple goroutines

### Step 4: TTL Support
- [ ] Add expiration time to nodes
- [ ] Implement background cleanup goroutine
- [ ] Test TTL expiration

### Step 5: Metrics
- [ ] Track hits and misses
- [ ] Calculate hit rate
- [ ] Measure latency

### Step 6: HTTP API
- [ ] POST /cache/set - Store data
- [ ] GET /cache/get/:key - Retrieve data
- [ ] GET /cache/stats - View metrics
- [ ] GET /cache/clear - Clear cache

### Step 7: Visual Dashboard
- [ ] Real-time hit/miss counter
- [ ] Cache contents visualization
- [ ] Performance graphs
- [ ] LRU order display

### Step 8: Demo & Testing
- [ ] Load test script
- [ ] Demo scenario (coffee shop customers)
- [ ] Performance comparison (with/without cache)
- [ ] Stakeholder summary

## Running the Project

### Prerequisites
```bash
# Install Go (if not already installed)
brew install go  # macOS
# or download from: https://go.dev/dl/

# Verify installation
go version  # Should show go1.21 or higher
```

### Run Tests
```bash
cd phase1
go test ./pkg/cache/... -v
```

### Run Server
```bash
go run cmd/server/main.go
```

### Open Dashboard
```
http://localhost:8080
```

### Run Demo
```bash
./scripts/demo.sh
```

## Success Criteria

After completing Phase 1, you should have:
- ✅ Working LRU cache with O(1) operations
- ✅ 95%+ test coverage
- ✅ Thread-safe implementation
- ✅ Visual dashboard showing cache performance
- ✅ Demo showing 20x+ performance improvement
- ✅ Stakeholder summary document

## Next Phase
Phase 2 will add Redis backend for distributed caching across multiple servers.
