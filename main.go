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
	clients map[string]*Window
	mu      sync.Mutex
}

// for individual clients
type Window struct {
	windowID int64
	count    int
	mu       sync.Mutex
}

const (
	WindowSizeSeconds = 60
	Limit             = 5
)

func newRateLimiter() *RateLimiter {
	return &RateLimiter{
		clients: make(map[string]*Window),
	}
}

func (rl *RateLimiter) Allow(clientIP string) bool {
	rl.mu.Lock()
	value, ok := rl.clients[clientIP]
	if !ok {
		value = &Window{}
		rl.clients[clientIP] = value
	}
	rl.mu.Unlock()

	value.mu.Lock()
	defer value.mu.Unlock()

	currentWindowID := time.Now().Unix() / WindowSizeSeconds

	if value.windowID == currentWindowID {
		// user already used up all requests within the window, return false
		if value.count == Limit {
			return false
		}
		// can increment
		value.count++
	} else {
		// re-calculate the window once window current window has passed
		value.windowID = currentWindowID
		value.count = 1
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
	// this creates a new multiplexer (had to google what the fuck this is)
	mux := http.NewServeMux()

	// create the endpoint and the thing that happens there
	mux.HandleFunc("/hello", helloHandler)

	rl := newRateLimiter()

	// create the http handler
	wrapped := RateLimitMiddleware(rl, mux)

	fmt.Println("Listening on :8080")

	// i believe this runs the server? and listens for any requests that route to the endpoint
	http.ListenAndServe(":8080", wrapped)
}
