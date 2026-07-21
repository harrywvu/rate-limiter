#!/bin/bash
# Token bucket rate limiter test suite
# Assumes: maxCapacity = 5.0, refillRate = 1/12 tokens/sec (1 token per 12s)
# Run `go run main.go` in another terminal before running this script.

URL="http://localhost:8080/hello"
MAX_CAPACITY=5
REFILL_SECONDS=12   # seconds per single token
FULL_REFILL_SECONDS=$((MAX_CAPACITY * REFILL_SECONDS))  # time to go from 0 -> maxCapacity

# fire N requests, print status codes on one line
burst() {
    local n=$1
    for ((i=1; i<=n; i++)); do
        code=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
        printf "%s " "$code"
    done
    echo
}

count_code() {
    # count_code <code_to_count> <list of codes...>
    local target=$1; shift
    local count=0
    for c in "$@"; do
        [[ "$c" == "$target" ]] && ((count++))
    done
    echo "$count"
}

echo "=========================================="
echo "TEST 1: New client burst (maxCapacity + 3)"
echo "=========================================="
n=$((MAX_CAPACITY + 3))
codes=$(burst "$n")
echo "Results: $codes"
ok=$(count_code 200 $codes)
rejected=$(count_code 429 $codes)
echo "200s: $ok (expected $MAX_CAPACITY) | 429s: $rejected (expected $((n - MAX_CAPACITY)))"
if [[ "$ok" -eq "$MAX_CAPACITY" ]]; then
    echo "PASS"
else
    echo "FAIL"
fi
echo

echo "Restart the server (or wait for full refill) before running Test 2."
echo "Sleeping $FULL_REFILL_SECONDS s to let bucket fully refill/reset naturally..."
sleep "$FULL_REFILL_SECONDS"
echo

echo "=========================================="
echo "TEST 2: Exhaust, wait one refill period, expect exactly 1 success"
echo "=========================================="
echo "Exhausting bucket ($MAX_CAPACITY requests)..."
burst "$MAX_CAPACITY" > /dev/null
echo "Waiting $REFILL_SECONDS s for a single token to refill..."
sleep "$REFILL_SECONDS"
echo "Firing 2 requests..."
codes=$(burst 2)
echo "Results: $codes"
ok=$(count_code 200 $codes)
echo "200s: $ok (expected 1)"
if [[ "$ok" -eq 1 ]]; then
    echo "PASS"
else
    echo "FAIL"
fi
echo

echo "=========================================="
echo "TEST 3: Exhaust, wait full refill period, confirm cap holds"
echo "=========================================="
echo "Exhausting bucket ($MAX_CAPACITY requests)..."
burst "$MAX_CAPACITY" > /dev/null
echo "Waiting $FULL_REFILL_SECONDS s (maxCapacity * refillRate seconds)..."
sleep "$FULL_REFILL_SECONDS"
echo "Firing $((MAX_CAPACITY + 1)) requests..."
codes=$(burst $((MAX_CAPACITY + 1)))
echo "Results: $codes"
ok=$(count_code 200 $codes)
rejected=$(count_code 429 $codes)
echo "200s: $ok (expected $MAX_CAPACITY) | 429s: $rejected (expected 1)"
if [[ "$ok" -eq "$MAX_CAPACITY" && "$rejected" -eq 1 ]]; then
    echo "PASS"
else
    echo "FAIL"
fi
echo "=========================================="
echo "Done."