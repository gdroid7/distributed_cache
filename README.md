# Distributed Cache Fundamentals

A hands-on learning journey through distributed caching systems for fintech applications.

## 🎯 Project Overview

This project teaches system design fundamentals by building a production-ready distributed cache system. Each phase builds on the previous, progressing from basic caching to advanced distributed systems patterns.

## 📚 Learning Path

- **Phase 1**: ✅ Caching Fundamentals (LRU Cache) - COMPLETE
- **Phase 2**: Distributed Systems (Redis Integration)
- **Phase 3**: Rate Limiting for Fintech
- **Phase 4**: Session Management
- **Phase 5**: Production Readiness
- **Phase 6**: Advanced Features

## 🚀 Quick Start - Phase 1

### Run the Demo
```bash
cd phase1
go run cmd/server/main.go
```

Open browser: http://localhost:8080

### Run Tests
```bash
cd phase1
go test ./pkg/cache/... -v -cover
```

## 📊 Phase 1 Results

- **Performance**: 9.8x faster with cache
- **Test Coverage**: 95.2%
- **Cache Hit Rate**: 90%
- **Database Load**: ↓ 90% reduction

## 📖 Documentation

- [Learning Path](LEARNING_PATH.md) - Complete 6-phase roadmap
- [Progress Log](PROGRESS_LOG.md) - Daily progress tracking
- [Stakeholder Summaries](STAKEHOLDER_SUMMARIES.md) - Business presentations
- [Phase 1 Theory](phase1/THEORY_NOTES.md) - Caching concepts
- [Phase 1 Demo Guide](phase1/DEMO_GUIDE.md) - How to run demos
- [Phase 1 Summary](phase1/STAKEHOLDER_SUMMARY.md) - Complete results

## 🛠️ Tech Stack

- **Language**: Go
- **Cache**: In-memory (Phase 1), Redis (Phase 2+)
- **Database**: MySQL (simulated)
- **API**: HTTP REST
- **UI**: HTML/CSS/JavaScript

## ✨ Key Features

- LRU eviction policy
- O(1) time complexity
- Thread-safe concurrent access
- TTL support
- Real-time metrics
- Interactive dashboard

## 📈 Next Steps

Ready for Phase 2? See [LEARNING_PATH.md](LEARNING_PATH.md) for details.
