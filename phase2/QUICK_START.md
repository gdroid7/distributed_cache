# Phase 2 Quick Start

## 🚀 Get Running in 3 Minutes

### Step 1: Start Redis (30 seconds)

```bash
cd phase2
docker compose up -d
```

Verify:
```bash
redis-cli ping
# Should return: PONG
```

### Step 2: Start Servers (1 minute)

**Terminal 1 - Branch A:**
```bash
cd phase2
go run cmd/branch-a/main.go
```

**Terminal 2 - Branch B:**
```bash
cd phase2
go run cmd/branch-b/main.go
```

### Step 3: Open Dashboard (30 seconds)

```
http://localhost:8081/distributed-demo.html
```

Click "Scenario 1: Cross-Branch Sync" to see it in action!

## 🎬 Demo Scenarios

### Scenario 1: Cross-Branch Sync
Shows how data syncs instantly between branches through Redis.

### Scenario 2: Cache Performance
Demonstrates 45x speed improvement with caching.

## 🧪 Manual Testing

```bash
# Add customer at Branch A
curl -X POST http://localhost:8081/api/customer/set \
  -H "Content-Type: application/json" \
  -d '{"id":"alice","name":"Alice","points":100}'

# Lookup at Branch B (should be instant!)
curl http://localhost:8082/api/customer/get?id=alice
```

## 📊 View Statistics

```bash
curl http://localhost:8081/api/stats
curl http://localhost:8082/api/stats
```

## 🛑 Stop Everything

```bash
# Stop servers: Ctrl+C in each terminal

# Stop Redis
docker compose down
```

## 📚 More Info

- Full guide: `DEMO_GUIDE.md`
- Theory: `THEORY_NOTES.md`
- Business summary: `STAKEHOLDER_SUMMARY.md`

## ⚠️ Troubleshooting

**Redis not connecting?**
```bash
docker ps | grep redis
docker compose up -d redis
```

**Port already in use?**
```bash
lsof -i :8081
kill -9 <PID>
```

**Module errors?**
```bash
cd ..
go mod tidy
```

## ✅ Success Checklist

- [ ] Redis running (docker ps shows coffee-shop-redis)
- [ ] Branch A running on port 8081
- [ ] Branch B running on port 8082
- [ ] Dashboard accessible at http://localhost:8081/distributed-demo.html
- [ ] Scenarios run successfully
- [ ] Statistics show cache hits

**All green? You're ready to demo! 🎉**
