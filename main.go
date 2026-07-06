package main

import (
	"fmt"
	"net/http"
)

func RateLimitMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			fmt.Println("request intercepted:", r.URL.Path)
			next.ServeHTTP(w, r)
		})
}

func helloHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

func main() {
	mux := http.NewServeMux()

	// create the endpoint and the thing that happens there
	mux.HandleFunc("/hello", helloHandler)

	wrapped := RateLimitMiddleware(mux)

	fmt.Println("Listening on :8080")
	http.ListenAndServe(":8080", wrapped)
}
