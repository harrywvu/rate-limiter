package main

import (
	"sync"
	"testing"
)

// TestAllowConcurrent hammers a single client's fixed window counter from
// many goroutines at once and verifies the allowed count never exceeds
// whatever limit constant fixed-window-counter uses (adjust name if needed).
func TestAllowConcurrent(t *testing.T) {
	rl := newRateLimiter()
	clientIP := "1.2.3.4"

	const numGoroutines = 100
	var wg sync.WaitGroup
	var mu sync.Mutex
	allowedCount := 0

	wg.Add(numGoroutines)

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done()

			allowed := rl.Allow(clientIP)
			if allowed {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if allowedCount > Limit {
		t.Errorf("expected at most %d requests allowed, got %d", Limit, allowedCount)
	} else {
		t.Logf("allowed %d out of %d concurrent requests (limit %d)", allowedCount, numGoroutines, Limit)
	}
}
