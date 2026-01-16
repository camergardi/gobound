// Package main provides HTTP handlers for the gobound playground API.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

// Version is the server version.
const Version = "1.0.0"

// AnalyzeRequest is the JSON request body for /api/analyze.
type AnalyzeRequest struct {
	Code     string `json:"code"`
	Filename string `json:"filename"`
}

// AnalyzeResponse is the JSON response for /api/analyze.
type AnalyzeResponse struct {
	Diagnostics []Diagnostic `json:"diagnostics"`
	Success     bool         `json:"success"`
	Error       string       `json:"error,omitempty"`
}

// HealthResponse is the JSON response for /api/health.
type HealthResponse struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

// Example represents a single example file.
type Example struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Filename    string `json:"filename"`
}

// ExampleContent includes the example metadata and code.
type ExampleContent struct {
	Example
	Code string `json:"code"`
}

// analyzeHandler handles POST /api/analyze.
// Request: {"code": "package main...", "filename": "main.go"}
// Response: {"diagnostics": [...], "success": bool, "error": string}
func analyzeHandler(w http.ResponseWriter, r *http.Request) {
	// Only accept POST requests
	if r.Method != http.MethodPost {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Method not allowed. Use POST.",
		})
		return
	}

	// Parse request body
	var req AnalyzeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Failed to decode request: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Invalid JSON request body: " + err.Error(),
		})
		return
	}

	// Validate request
	if req.Code == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Code field is required",
		})
		return
	}

	// Security: validate UTF-8 and check for null bytes
	if !utf8.ValidString(req.Code) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Code must be valid UTF-8",
		})
		return
	}
	if strings.ContainsRune(req.Code, '\x00') {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Code contains invalid characters",
		})
		return
	}

	// Set default filename
	filename := req.Filename
	if filename == "" {
		filename = "main.go"
	}

	// Log the request
	log.Printf("Analyzing code (%d bytes, filename: %s)", len(req.Code), filename)

	// Run analysis
	diagnostics, err := AnalyzeCode(req.Code, filename)
	if err != nil {
		log.Printf("Analysis failed: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(AnalyzeResponse{
			Success: false,
			Error:   "Analysis failed: " + err.Error(),
		})
		return
	}

	// Return results
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(AnalyzeResponse{
		Diagnostics: diagnostics,
		Success:     true,
	})

	log.Printf("Analysis complete: %d diagnostics", len(diagnostics))
}

// healthHandler handles GET /api/health.
// Response: {"status": "ok", "version": "1.0.0"}
func healthHandler(w http.ResponseWriter, r *http.Request) {
	// Accept both GET and HEAD
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{
			"error": "Method not allowed. Use GET.",
		})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(HealthResponse{
		Status:  "ok",
		Version: Version,
	})
}

// examplesDir is the path to example files, set in main.go
var examplesDir string

// examplesHandler handles GET /api/examples.
// Response: [{"name": "01_basic", "title": "Basic Constraints", ...}, ...]
func examplesHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}

	examples, err := listExamples()
	if err != nil {
		log.Printf("Failed to list examples: %v", err)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(examples)
}

// exampleHandler handles GET /api/examples/{name}.
// Response: {"name": "01_basic", "title": "Basic Constraints", "code": "..."}
func exampleHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusMethodNotAllowed)
		json.NewEncoder(w).Encode(map[string]string{"error": "Method not allowed"})
		return
	}

	// Extract example name from path: /api/examples/{name}
	name := strings.TrimPrefix(r.URL.Path, "/api/examples/")
	if name == "" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Example name required"})
		return
	}

	example, err := getExample(name)
	if err != nil {
		log.Printf("Failed to get example %s: %v", name, err)
		status := http.StatusInternalServerError
		if os.IsNotExist(err) {
			status = http.StatusNotFound
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(example)
}

// listExamples returns metadata for all example files.
func listExamples() ([]Example, error) {
	entries, err := os.ReadDir(examplesDir)
	if err != nil {
		return nil, err
	}

	var examples []Example
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}

		name := strings.TrimSuffix(entry.Name(), ".go")
		title, desc := parseExampleHeader(filepath.Join(examplesDir, entry.Name()))

		examples = append(examples, Example{
			Name:        name,
			Title:       title,
			Description: desc,
			Filename:    entry.Name(),
		})
	}

	// Sort by filename (which starts with number prefix)
	sort.Slice(examples, func(i, j int) bool {
		return examples[i].Filename < examples[j].Filename
	})

	return examples, nil
}

// getExample returns the full content of an example file.
func getExample(name string) (*ExampleContent, error) {
	// Sanitize name to prevent path traversal
	name = filepath.Base(name)
	if !strings.HasSuffix(name, ".go") {
		name += ".go"
	}

	path := filepath.Join(examplesDir, name)
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	title, desc := parseExampleHeader(path)
	return &ExampleContent{
		Example: Example{
			Name:        strings.TrimSuffix(name, ".go"),
			Title:       title,
			Description: desc,
			Filename:    name,
		},
		Code: string(content),
	}, nil
}

// parseExampleHeader extracts title and description from a Go file's header comment.
func parseExampleHeader(path string) (title, description string) {
	content, err := os.ReadFile(path)
	if err != nil {
		return filepath.Base(path), ""
	}

	lines := strings.Split(string(content), "\n")
	var inHeader bool
	var descLines []string

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Skip package declaration
		if strings.HasPrefix(line, "package ") {
			continue
		}

		// Look for header comment
		if strings.HasPrefix(line, "//") {
			text := strings.TrimPrefix(line, "//")
			text = strings.TrimSpace(text)

			if title == "" && text != "" {
				// First non-empty comment line is the title
				title = text
				inHeader = true
				continue
			}

			if inHeader && text != "" {
				descLines = append(descLines, text)
			}
		} else if line != "" && !strings.HasPrefix(line, "//") {
			// Non-comment, non-empty line ends header
			break
		}
	}

	if title == "" {
		// Fall back to filename
		title = strings.TrimSuffix(filepath.Base(path), ".go")
	}

	description = strings.Join(descLines, " ")
	return title, description
}
