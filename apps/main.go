package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

// handler is the main HTTP handler function.
func handler(w http.ResponseWriter, r *http.Request) {
	// Log the incoming request path
	log.Printf("Received request for path: %s", r.URL.Path)

	// Get the PORT environment variable, default to 8080 if not set
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// Set the Content-Type header
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")

	// Write the response
	message := fmt.Sprintf("Hello from Go running inside Minikube!\nI am listening on port %s.\n", port)
	if _, err := w.Write([]byte(message)); err != nil {
		log.Printf("Error writing response: %v", err)
	}
}

// helloHandler responds to /hello with a short greeting.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("hello go.."))
}

func main() {
	// Define the port to listen on. K8s often exposes this via PORT environment variable.
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Default port if not specified
	}

	// Register the handlers
	http.HandleFunc("/", handler)
	http.HandleFunc("/hello", helloHandler)

	log.Printf("Starting server on :%s", port)
	// Start the HTTP server. The address is ":port" to listen on all available interfaces.
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
