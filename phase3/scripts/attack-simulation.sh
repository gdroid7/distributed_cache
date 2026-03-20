#!/usr/bin/env bash
# Attack simulation — 1000 rapid requests from a single client
set -euo pipefail

BASE_URL="${BASE_URL:-http://localhost:8083}"
CLIENT_ID="user:hacker"
REQUESTS="${REQUESTS:-1000}"
CONCURRENCY="${CONCURRENCY:-20}"

echo "Payment API Rate Limiter — Attack Simulation"
echo "════════════════════════════════════════════"
echo "Attacker: $CLIENT_ID"
echo "Sending $REQUESTS requests with concurrency $CONCURRENCY..."
echo ""

TMPDIR_RESULTS=$(mktemp -d)
trap "rm -rf $TMPDIR_RESULTS" EXIT

send_request() {
  local idx=$1
  local code
  code=$(curl -s -o /dev/null -w "%{http_code}" \
    -X POST "$BASE_URL/api/payment" \
    -H "X-API-Key: $CLIENT_ID" \
    -H "Content-Type: application/json" \
    -d '{"amount":500}' 2>/dev/null || echo "000")
  echo "$code" > "$TMPDIR_RESULTS/$idx"
}

# Send requests in parallel batches
start_time=$(date +%s%N)
pids=()
for i in $(seq 1 $REQUESTS); do
  send_request $i &
  pids+=($!)
  # Throttle concurrency
  if (( ${#pids[@]} >= CONCURRENCY )); then
    wait "${pids[0]}"
    pids=("${pids[@]:1}")
  fi
done
wait
end_time=$(date +%s%N)

# Count results
allowed=0
blocked=0
errors=0
for i in $(seq 1 $REQUESTS); do
  code=$(cat "$TMPDIR_RESULTS/$i" 2>/dev/null || echo "000")
  case "$code" in
    200) ((allowed++)) ;;
    429) ((blocked++)) ;;
    *)   ((errors++)) ;;
  esac
done

elapsed_ms=$(( (end_time - start_time) / 1000000 ))
block_pct=0
if (( REQUESTS > 0 )); then
  block_pct=$(( blocked * 100 / REQUESTS ))
fi

echo "Results:"
echo "  Total sent:  $REQUESTS"
echo "  Allowed:     $allowed"
echo "  Blocked:     $blocked (${block_pct}%)"
if (( errors > 0 )); then
  echo "  Errors:      $errors"
fi
echo "  Time:        ${elapsed_ms}ms"
echo ""
if (( block_pct >= 90 )); then
  echo "  Status: 🛡️  PROTECTED — ${block_pct}% of attack blocked!"
else
  echo "  Status: ⚠️  Only ${block_pct}% blocked (is the server running?)"
fi
