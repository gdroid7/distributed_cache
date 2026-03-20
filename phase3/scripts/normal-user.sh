#!/usr/bin/env bash
# Normal user simulation — 10 requests spaced 6 seconds apart (10/min)
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8083}"
CLIENT_ID="user:alice"
REQUESTS=10

echo "Payment API Rate Limiter — Normal User Demo"
echo "════════════════════════════════════════════"
echo "Client: $CLIENT_ID   Limit: 10/min, 100/hour"
echo ""
printf "  %-4s %-10s %-10s %s\n" "Req" "Status" "Remaining" "Window"
printf "  %-4s %-10s %-10s %s\n" "───" "────────" "─────────" "──────"

for i in $(seq 1 $REQUESTS); do
  response=$(curl -s -o /dev/null -w "%{http_code}|%{header_json}" \
    -X POST "$BASE_URL/api/payment" \
    -H "X-API-Key: $CLIENT_ID" \
    -H "Content-Type: application/json" \
    -d '{"amount":100}' 2>/dev/null || echo "000|{}")

  http_code=$(echo "$response" | cut -d'|' -f1)

  # Extract remaining from response headers via separate curl call
  headers=$(curl -s -D - -o /dev/null \
    -X POST "$BASE_URL/api/payment" \
    -H "X-API-Key: $CLIENT_ID" \
    -H "Content-Type: application/json" \
    -d '{"amount":100}' 2>/dev/null || echo "")

  remaining=$(echo "$headers" | grep -i "x-ratelimit-remaining:" | awk '{print $2}' | tr -d '\r' || echo "?")
  http_code=$(echo "$headers" | head -1 | awk '{print $2}' || echo "?")

  if [ "$http_code" = "200" ]; then
    status="✓ ALLOW"
  elif [ "$http_code" = "429" ]; then
    status="✗ BLOCK"
  else
    status="? $http_code"
  fi

  printf "  %-4s %-10s %-10s %s\n" "$i" "$status" "${remaining:-?}/10" "minute"

  if [ $i -lt $REQUESTS ]; then
    sleep 6
  fi
done

echo ""
echo "Done. All $REQUESTS requests sent."
