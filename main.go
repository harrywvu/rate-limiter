package main

import (
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

type RateLimiter struct {
	// ip_address -> to its own window struct
	clients map[string]*SlidingWindowCounter
	mu      sync.Mutex
}

const (
	WINDOW_SIZE = 60 * time.Second
	LIMIT       = 5
)

type SlidingWindowCounter struct {
	prevWindowCount int
	currWindowCount int

	// used to calculate how far along the current window is by
	//subtracting current time with timeWindowCreated
	timeWindowCreated time.Time
	mu                sync.Mutex
}

func newRateLimiter() *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*SlidingWindowCounter),
	}
}

func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.mu.Lock()
	value, ok := rl.clients[clientIP]
	if !ok {
		value = &SlidingWindowCounter{timeWindowCreated: time.Now()}
		rl.clients[clientIP] = value
	}
	rl.mu.Unlock()

	value.mu.Lock()
	defer value.mu.Unlock()

	// how many windows have passed since last request
	elapsedWindows := int64(time.Since(value.timeWindowCreated) / WINDOW_SIZE)
	if elapsedWindows >= 1 {
		// identify the proper window
		if elapsedWindows > 1 {
			value.prevWindowCount, value.currWindowCount = 0, 0
			value.timeWindowCreated = value.timeWindowCreated.Add(time.Duration(elapsedWindows) * WINDOW_SIZE)
		} else {
			value.prevWindowCount = value.currWindowCount
			value.currWindowCount = 0
			value.timeWindowCreated = value.timeWindowCreated.Add(WINDOW_SIZE)
		}
	}
	// find how much of the current window progressed
	// say, 25% of the current window is done, that means 75% of the previous window is still counted
	overlapPercentage := 1 - (time.Since(value.timeWindowCreated).Seconds() / WINDOW_SIZE.Seconds())

	// calculate the estimated amount of requests already done within the two windows
	estimated := float64(value.currWindowCount) + float64(value.prevWindowCount)*overlapPercentage

	if estimated < LIMIT {
		value.currWindowCount++
		return true
	}

	return false
}

func RateLimitMiddleware(rl *RateLimiter, next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			ip, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				log.Printf("Error parsing remote address: %v", err)
				http.Error(w, "bad request", http.StatusBadRequest)
				return
			}

			res := rl.Allow(ip)

			if res == false {
				http.Error(w, http.StatusText(http.StatusTooManyRequests), http.StatusTooManyRequests)
			} else {
				next.ServeHTTP(w, r)
			}

		})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func main() {
	mux := http.NewServeMux()

	// create the endpoint and the thing that happens there
	mux.HandleFunc("/hello", helloHandler)

	rl := newRateLimiter()

	wrapped := RateLimitMiddleware(rl, mux)

	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", wrapped)
}
