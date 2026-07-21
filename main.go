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
	clients map[string]*TokenBucket
	mu      sync.Mutex
}

const (
	maxCapacity = 5.0

	// 1 token every 12 seconds
	refillRate = float64(1) / 12
)

type TokenBucket struct {
	//maxCapacity     float64
	//refillRate      float64    how many tokens fill the bucket per second
	tokensLastCheck float64   // the amount of tokens in the bucket the last time checked
	timeLastCheck   time.Time // timestamp of when we last checked
	mu              sync.Mutex
}

func newRateLimiter() *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*TokenBucket),
	}
}

func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.mu.Lock()
	value, ok := rl.clients[clientIP]
	if !ok {
		// explicitly fill the token bucket
		value = &TokenBucket{}
		value.timeLastCheck = time.Now()
		value.tokensLastCheck = maxCapacity
		rl.clients[clientIP] = value
	}
	rl.mu.Unlock()

	value.mu.Lock()
	defer value.mu.Unlock()

	elapsed := time.Since(value.timeLastCheck)
	value.tokensLastCheck += elapsed.Seconds() * refillRate
	value.tokensLastCheck = min(value.tokensLastCheck, maxCapacity)
	value.timeLastCheck = time.Now()

	if value.tokensLastCheck >= 1 {
		value.tokensLastCheck--
	} else {
		return false
	}

	return true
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
