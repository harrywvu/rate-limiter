package main

import (
	"sync"
	"testing"
)

// TestAllowConcurrent hammers a single client's token bucket from many
// goroutines at once. Since the bucket starts full at maxCapacity, the
// correct expectation is that at most maxCapacity requests are allowed
// (not a separate LIMIT constant, since token bucket has no such const).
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

	// bucket starts full at maxCapacity tokens; that's the ceiling for a burst
	// of concurrent requests against a fresh client.
	if float64(allowedCount) > maxCapacity {
		t.Errorf("expected at most %.0f requests allowed, got %d", maxCapacity, allowedCount)
	} else {
		t.Logf("allowed %d out of %d concurrent requests (capacity %.0f)", allowedCount, numGoroutines, maxCapacity)
	}
}
