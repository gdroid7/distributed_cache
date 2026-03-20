# Phase 2: Distributed Systems Basics

## Overview
Build a Redis-backed distributed cache system where multiple servers (coffee shop branches) can share customer data in real-time.

## Learning Objectives
- Understand distributed caching with Redis
- Implement connection pooling
- Handle network serialization/deserialization
- Build fallback mechanisms for reliability
- Visualize multi-server cache sharing

## Real-World Scenario
**Multi-Branch Coffee Shop**: Multiple coffee shop locations need to share customer loyalty data. When a customer visits any branch, their points should be instantly available.

## Architecture
```
┌──────────────┐     ┌──────────────┐     ┌──────────────┐
│  Branch A    │────▶│              │◀────│  Branch B    │
│  (Port 8081) │     │    Redis     │     │  (Port 8082) │
└──────────────┘     │   (Local)    │     └──────────────┘
                     └──────────────┘
                            │
                     ┌──────────────┐
                     │   MySQL DB   │
                     │   (Fallback) │
                     └──────────────┘
```

## Project Structure
```
phase2/
├── README.md              # This file
├── THEORY_NOTES.md        # Distributed systems concepts
├── pkg/
│   └── redis/
│       ├── client.go      # Redis client wrapper
│       ├── client_test.go # Unit tests
│       ├── pool.go        # Connection pooling
│       └── fallback.go    # Fallback handler
├── cmd/
│   ├── branch-a/
│   │   └── main.go        # Branch A server
│   └── branch-b/
│       └── main.go        # Branch B server
├── web/
│   └── static/
│       ├── distributed-demo.html
│       └── distributed-demo.css
├── scripts/
│   └── demo.sh            # Demo script
└── docker-compose.yml     # Redis + MySQL setup
```

## Prerequisites
- Docker (for Redis and MySQL)
- Go 1.21+
- Completed Phase 1

## Quick Start

### 1. Start Dependencies
```bash
cd phase2
docker-compose up -d
```

### 2. Start Branch A
```bash
go run cmd/branch-a/main.go
```

### 3. Start Branch B (new terminal)
```bash
go run cmd/branch-b/main.go
```

### 4. Open Dashboard
```
http://localhost:8080/distributed-demo
```

## What You'll Build

### 1. Redis Client Wrapper
- Connection pooling (10 connections)
- Automatic reconnection
- Error handling
- Metrics tracking

### 2. Multi-Branch Servers
- Branch A (Port 8081)
- Branch B (Port 8082)
- Shared Redis backend
- Independent operation

### 3. Fallback Mechanism
- Circuit breaker pattern
- Automatic fallback to MySQL
- Graceful degradation
- Recovery detection

### 4. Visual Dashboard
- Live branch status
- Redis operations monitor
- Connection pool visualization
- Fallback scenario demo

## Success Criteria
- ✅ Multiple servers sharing cache via Redis
- ✅ < 2ms latency for cache operations
- ✅ Automatic fallback when Redis fails
- ✅ Zero data loss during failures
- ✅ Visual demo showing distributed behavior

## Next Steps
After Phase 2, you'll move to Phase 3: Rate Limiting for API protection.
