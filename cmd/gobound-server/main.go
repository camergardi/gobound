// Package main provides the gobound playground HTTP server.
//
// Endpoints:
//
//	POST /api/analyze - Analyze Go code for constraint violations
//	GET /api/health - Health check endpoint
//	GET /api/examples - List available examples
//	GET /api/examples/{name} - Get example code
//	GET / - Serve static playground files
package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

var (
	port      = flag.String("port", "8080", "HTTP server port")
	staticDir = flag.String("static", "", "Directory to serve static files from (default: playground/web/)")
)

func main() {
	flag.Parse()

	// Set up CORS middleware
	mux := http.NewServeMux()

	// API endpoints
	mux.HandleFunc("/api/analyze", corsMiddleware(analyzeHandler))
	mux.HandleFunc("/api/health", corsMiddleware(healthHandler))
	mux.HandleFunc("/api/examples", corsMiddleware(examplesHandler))
	mux.HandleFunc("/api/examples/", corsMiddleware(exampleHandler))

	// Static files and examples directories
	wd, err := os.Getwd()
	if err != nil {
		log.Fatalf("Failed to get working directory: %v", err)
	}

	staticPath := *staticDir
	if staticPath == "" {
		// Default to playground/web/ relative to working directory
		staticPath = filepath.Join(wd, "playground", "web")
	}

	// Set examples directory
	examplesDir = filepath.Join(wd, "playground", "examples")
	if info, err := os.Stat(examplesDir); err == nil && info.IsDir() {
		log.Printf("Serving examples from: %s", examplesDir)
	} else {
		log.Printf("Examples directory not found: %s", examplesDir)
	}

	// Check if static directory exists
	if info, err := os.Stat(staticPath); err == nil && info.IsDir() {
		fs := http.FileServer(http.Dir(staticPath))
		mux.Handle("/", fs)
		log.Printf("Serving static files from: %s", staticPath)
	} else {
		log.Printf("Static directory not found: %s (serving API only)", staticPath)
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				w.Header().Set("Content-Type", "text/html")
				w.Write([]byte(`<!DOCTYPE html>
<html>
<head><title>Gobound Playground</title></head>
<body>
<h1>Gobound Playground API</h1>
<p>Static files not configured. Available endpoints:</p>
<ul>
<li>POST /api/analyze - Analyze Go code</li>
<li>GET /api/health - Health check</li>
</ul>
</body>
</html>`))
				return
			}
			http.NotFound(w, r)
		})
	}

	addr := ":" + *port
	log.Printf("Starting gobound-server on http://localhost%s", addr)
	log.Printf("Health check: http://localhost%s/api/health", addr)
	log.Printf("Analyze endpoint: http://localhost%s/api/analyze", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// corsMiddleware adds CORS headers for browser access.
func corsMiddleware(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Set CORS headers
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		handler(w, r)
	}
}
