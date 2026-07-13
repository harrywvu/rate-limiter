#!/bin/bash
# Sliding window counter rate limiter test suite
# Assumes: LIMIT = 5, WINDOW_SIZE = 60s
# Run `go run main.go` in another terminal before running this script.

URL="http://localhost:8080/hello"
LIMIT=5
WINDOW_SIZE=60

burst() {
    local n=$1
    for ((i=1; i<=n; i++)); do
        code=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
        printf "%s " "$code"
    done
    echo
}

count_code() {
    local target=$1; shift
    local count=0
    for c in "$@"; do
        [[ "$c" == "$target" ]] && ((count++))
    done
    echo "$count"
}

echo "=========================================="
echo "TEST 1: One request every 5s, exhaust the limit, confirm rejection"
echo "        then confirm it eventually allows again after ~1 window"
echo "=========================================="
echo "Sending $LIMIT requests, 5s apart..."
codes=""
for ((i=1; i<=LIMIT; i++)); do
    code=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
    codes="$codes $code"
    echo "  request $i -> $code"
    sleep 5
done
echo "Now sending 1 more immediately (should be rejected, limit reached):"
extra=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
echo "  extra request -> $extra"
if [[ "$extra" == "429" ]]; then echo "PASS (rejected as expected)"; else echo "FAIL"; fi
echo
echo "Waiting $WINDOW_SIZE s for the window to roll forward..."
sleep "$WINDOW_SIZE"
echo "Sending 1 more request (should be allowed now):"
after=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
echo "  after-wait request -> $after"
if [[ "$after" == "200" ]]; then echo "PASS"; else echo "FAIL"; fi
echo

echo "Waiting $WINDOW_SIZE s to let state fully clear before next test..."
sleep "$WINDOW_SIZE"
echo

echo "=========================================="
echo "TEST 2: Max requests concurrently, then 1 more, expect rejection"
echo "        until roughly a window's worth of time passes"
echo "=========================================="
echo "Firing $LIMIT concurrent requests..."
pids=()
results_file=$(mktemp)
for ((i=1; i<=LIMIT; i++)); do
    (curl -s -o /dev/null -w "%{http_code}\n" "$URL" >> "$results_file") &
    pids+=($!)
done
for pid in "${pids[@]}"; do wait "$pid"; done
echo "Concurrent results: $(cat "$results_file" | tr '\n' ' ')"
ok=$(count_code 200 $(cat "$results_file"))
echo "200s: $ok (expected $LIMIT)"
rm "$results_file"

echo "Sending 1 more immediately (should be rejected):"
extra=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
echo "  -> $extra"
if [[ "$extra" == "429" ]]; then echo "PASS (rejected as expected)"; else echo "FAIL"; fi
echo

echo "Waiting $WINDOW_SIZE s..."
sleep "$WINDOW_SIZE"
echo "Sending 1 more request (should be allowed):"
after=$(curl -s -o /dev/null -w "%{http_code}" "$URL")
echo "  -> $after"
if [[ "$after" == "200" ]]; then echo "PASS"; else echo "FAIL"; fi
echo

echo "Waiting $WINDOW_SIZE s to clear state before next test..."
sleep "$WINDOW_SIZE"
echo

echo "=========================================="
echo "TEST 3: Boundary-straddle burst (proves the fixed-window bug is fixed)"
echo "        Burst LIMIT requests, wait until just before window rolls,"
echo "        burst LIMIT again right at the boundary."
echo "        Fixed window would let ~2x LIMIT through near-instantly."
echo "        Sliding window counter should allow closer to LIMIT total,"
echo "        not 2x LIMIT, across that boundary."
echo "=========================================="
echo "First burst of $LIMIT requests (starts a fresh window):"
codes1=$(burst "$LIMIT")
echo "  $codes1"
ok1=$(count_code 200 $codes1)
echo "  200s: $ok1 (expected $LIMIT)"

wait_time=$((WINDOW_SIZE - 2))
echo "Waiting $wait_time s to land just before the window boundary..."
sleep "$wait_time"

echo "Second burst of $LIMIT requests, right at/near the boundary:"
codes2=$(burst "$LIMIT")
echo "  $codes2"
ok2=$(count_code 200 $codes2)
echo "  200s: $ok2"

total_ok=$((ok1 + ok2))
echo
echo "Total allowed across both bursts: $total_ok (out of $((LIMIT * 2)) attempted)"
echo "Fixed-window-counter would have let close to $((LIMIT * 2)) through here."
echo "Sliding window counter should allow noticeably fewer than $((LIMIT * 2)),"
echo "since the second burst's overlap weighting should still count much of the first window."
if [[ "$total_ok" -lt $((LIMIT * 2)) ]]; then
    echo "PASS (boundary burst dampened)"
else
    echo "FAIL (behaved like fixed window - no dampening)"
fi
echo "=========================================="
echo "Done."