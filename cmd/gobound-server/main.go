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
	"sync"
	"time"
)

var (
	port      = flag.String("port", "8080", "HTTP server port")
	staticDir = flag.String("static", "", "Directory to serve static files from (default: playground/web/)")
)

// Rate limiter: simple token bucket per IP
var (
	rateLimitMu    sync.Mutex
	rateLimitStore = make(map[string]*rateLimitBucket)
)

type rateLimitBucket struct {
	tokens    int
	lastReset time.Time
}

const (
	rateLimitMax      = 30              // max requests per window
	rateLimitWindow   = 1 * time.Minute // reset window
	maxRequestBodySize = 2 * 1024 * 1024 // 2MB max request body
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

	// Create server with timeouts
	srv := &http.Server{
		Addr:              addr,
		Handler:           securityHeadersMiddleware(mux),
		ReadTimeout:       15 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1MB
	}

	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// securityHeadersMiddleware adds security headers to all responses.
func securityHeadersMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Security headers
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("X-XSS-Protection", "1; mode=block")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'")

		next.ServeHTTP(w, r)
	})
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

		// Rate limiting for API endpoints
		if !checkRateLimit(r) {
			http.Error(w, "Rate limit exceeded. Try again later.", http.StatusTooManyRequests)
			return
		}

		handler(w, r)
	}
}

// checkRateLimit returns true if the request is within rate limits.
func checkRateLimit(r *http.Request) bool {
	// Get client IP
	ip := r.RemoteAddr
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		ip = forwarded
	}

	rateLimitMu.Lock()
	defer rateLimitMu.Unlock()

	bucket, exists := rateLimitStore[ip]
	now := time.Now()

	if !exists {
		rateLimitStore[ip] = &rateLimitBucket{tokens: rateLimitMax - 1, lastReset: now}
		return true
	}

	// Reset bucket if window has passed
	if now.Sub(bucket.lastReset) > rateLimitWindow {
		bucket.tokens = rateLimitMax - 1
		bucket.lastReset = now
		return true
	}

	// Check if tokens available
	if bucket.tokens <= 0 {
		return false
	}

	bucket.tokens--
	return true
}

// getClientIP extracts client IP for logging.
func getClientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return forwarded
	}
	return r.RemoteAddr
}
