package main

import (
	"sync"
	"testing"
)

// TestAllowConcurrent hammers a single client's rate limiter from many
// goroutines at once and verifies the limiter never allows more than
// LIMIT requests through, even under concurrent access.
func TestAllowConcurrent(t *testing.T) {
	rl := newRateLimiter()
	clientIP := "1.2.3.4"

	const numGoroutines = 100
	var wg sync.WaitGroup
	var mu sync.Mutex // protects allowedCount below (test-local, not the limiter's own locking)
	allowedCount := 0

	wg.Add(numGoroutines) // tell the board there are 100 pending tasks, BEFORE launching any

	for i := 0; i < numGoroutines; i++ {
		go func() {
			defer wg.Done() // crosses this task off the board when this goroutine returns, no matter what

			allowed := rl.Allow(clientIP)
			if allowed {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait() // block here until all 100 goroutines have called Done()

	if allowedCount > LIMIT {
		t.Errorf("expected at most %d requests allowed, got %d", LIMIT, allowedCount)
	} else {
		t.Logf("allowed %d out of %d concurrent requests (limit %d)", allowedCount, numGoroutines, LIMIT)
	}
}
