#!/bin/bash

# Coffee Shop Cache Demo Script
# This script demonstrates the cache performance

echo "☕ Coffee Shop Cache Demo"
echo "=========================="
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if server is running
if ! curl -s http://localhost:8080/api/cache/stats > /dev/null; then
    echo "❌ Server is not running!"
    echo "Please start the server first:"
    echo "  cd phase1 && go run cmd/server/main.go"
    exit 1
fi

echo "✅ Server is running"
echo ""

# Clear cache
echo "${BLUE}Clearing cache...${NC}"
curl -s -X POST http://localhost:8080/api/cache/clear > /dev/null
echo "✅ Cache cleared"
echo ""

# Demo 1: Cache Miss
echo "${YELLOW}Demo 1: First lookup (Cache Miss)${NC}"
echo "Looking up Customer 123..."
RESPONSE=$(curl -s "http://localhost:8080/api/demo/customer?id=123&use_cache=true")
echo "$RESPONSE" | jq '.'
echo ""

# Demo 2: Cache Hit
echo "${YELLOW}Demo 2: Second lookup (Cache Hit)${NC}"
echo "Looking up Customer 123 again..."
RESPONSE=$(curl -s "http://localhost:8080/api/demo/customer?id=123&use_cache=true")
echo "$RESPONSE" | jq '.'
echo ""

# Demo 3: Multiple customers
echo "${YELLOW}Demo 3: Multiple customers${NC}"
for i in {1..5}; do
    echo "Looking up Customer $i..."
    curl -s "http://localhost:8080/api/demo/customer?id=$i&use_cache=true" > /dev/null
done
echo "✅ Looked up 5 customers"
echo ""

# Show stats
echo "${GREEN}Cache Statistics:${NC}"
curl -s http://localhost:8080/api/cache/stats | jq '.'
echo ""

# Demo 4: Load test
echo "${YELLOW}Demo 4: Load Test (100 requests)${NC}"
echo "Running performance comparison..."
RESPONSE=$(curl -s "http://localhost:8080/api/demo/load-test?requests=100")
echo "$RESPONSE" | jq '.'
echo ""

echo "${GREEN}✅ Demo complete!${NC}"
echo ""
echo "📊 Open the dashboard to see visual results:"
echo "   http://localhost:8080"
