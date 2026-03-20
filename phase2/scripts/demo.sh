#!/bin/bash

# Phase 2 Demo Script
# Demonstrates distributed caching with Redis

echo "🎬 Phase 2: Distributed Cache Demo"
echo "===================================="
echo ""

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Check if Redis is running
echo -e "${BLUE}Checking Redis...${NC}"
if ! redis-cli ping > /dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  Redis is not running!${NC}"
    echo "Please start Redis first:"
    echo "  cd phase2"
    echo "  docker compose up -d"
    exit 1
fi
echo -e "${GREEN}✓ Redis is running${NC}"
echo ""

# Branch A URL
BRANCH_A="http://localhost:8081"
BRANCH_B="http://localhost:8082"

echo "📋 Scenario 1: Cross-Branch Data Sync"
echo "--------------------------------------"
echo ""

echo "Step 1: Sarah visits Branch A and earns 100 points"
curl -s -X POST "$BRANCH_A/api/customer/set" \
    -H "Content-Type: application/json" \
    -d '{"id":"sarah","name":"Sarah","points":100}' | jq '.'
echo ""
sleep 1

echo "Step 2: Sarah visits Branch B (different location)"
echo "Branch B should see her points from Redis cache!"
curl -s "$BRANCH_B/api/customer/get?id=sarah" | jq '.'
echo ""
sleep 2

echo "📋 Scenario 2: Cache Performance"
echo "--------------------------------------"
echo ""

echo "First lookup (cache miss - slow):"
curl -s "$BRANCH_A/api/customer/get?id=john" | jq '.latency_ms, .from_cache'
echo ""
sleep 1

echo "Second lookup (cache hit - fast):"
curl -s "$BRANCH_A/api/customer/get?id=john" | jq '.latency_ms, .from_cache'
echo ""
sleep 1

echo "Third lookup (cache hit - fast):"
curl -s "$BRANCH_A/api/customer/get?id=john" | jq '.latency_ms, .from_cache'
echo ""
sleep 1

echo "📊 Cache Statistics"
echo "--------------------------------------"
echo ""

echo "Branch A Stats:"
curl -s "$BRANCH_A/api/stats" | jq '.stats'
echo ""

echo "Branch B Stats:"
curl -s "$BRANCH_B/api/stats" | jq '.stats'
echo ""

echo -e "${GREEN}✅ Demo complete!${NC}"
echo ""
echo "Open the visual dashboard:"
echo "  http://localhost:8081/distributed-demo.html"
