// Package main provides the analysis wrapper for gobound-server.
package main

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/packages"

	gobound "github.com/gobound/gobound/pkg/analyzer"
)

// analysisTimeout is the maximum time allowed for analysis.
const analysisTimeout = 10 * time.Second

// Diagnostic represents a single analysis finding.
type Diagnostic struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
	Level   string `json:"level"` // "error" or "warning"
}

// maxCodeSize is the maximum allowed code size (1MB).
const maxCodeSize = 1 * 1024 * 1024

// AnalyzeCode takes Go source code and returns diagnostics.
// It creates a temporary directory, writes the code to a temp file,
// runs the gobound analyzer, and returns the parsed diagnostics.
func AnalyzeCode(code, filename string) ([]Diagnostic, error) {
	// Security: limit code size
	if len(code) > maxCodeSize {
		return nil, fmt.Errorf("code exceeds maximum size of %d bytes", maxCodeSize)
	}

	// Security: sanitize filename to prevent path traversal
	filename = filepath.Base(filename)
	if filename == "" || filename == "." || filename == ".." {
		filename = "main.go"
	}

	// Create context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), analysisTimeout)
	defer cancel()

	// Create temp directory
	tmpDir, err := os.MkdirTemp("", "gobound-analyze-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	// Write code to temp file
	tmpFile := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(tmpFile, []byte(code), 0644); err != nil {
		return nil, fmt.Errorf("failed to write temp file: %w", err)
	}

	// Create a go.mod file for the temporary package
	goModContent := "module playground\n\ngo 1.21\n"
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte(goModContent), 0644); err != nil {
		return nil, fmt.Errorf("failed to write go.mod: %w", err)
	}

	// Run analysis with timeout
	resultCh := make(chan analysisResult, 1)
	go func() {
		diagnostics, err := runAnalysis(tmpDir, filename)
		resultCh <- analysisResult{diagnostics: diagnostics, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, fmt.Errorf("analysis timed out after %v", analysisTimeout)
	case result := <-resultCh:
		return result.diagnostics, result.err
	}
}

type analysisResult struct {
	diagnostics []Diagnostic
	err         error
}

// runAnalysis executes the gobound analyzer on the given directory.
func runAnalysis(dir, filename string) ([]Diagnostic, error) {
	// Load the package using go/packages
	// Security: disable network access to prevent downloading dependencies
	cfg := &packages.Config{
		Mode: packages.NeedName |
			packages.NeedFiles |
			packages.NeedCompiledGoFiles |
			packages.NeedImports |
			packages.NeedTypes |
			packages.NeedTypesSizes |
			packages.NeedSyntax |
			packages.NeedTypesInfo,
		Dir: dir,
		Env: append(os.Environ(),
			"GOPROXY=off",           // Disable module proxy
			"GOFLAGS=-mod=readonly", // Don't modify go.mod
		),
	}

	pkgs, err := packages.Load(cfg, ".")
	if err != nil {
		return nil, fmt.Errorf("failed to load package: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, fmt.Errorf("no packages found")
	}

	pkg := pkgs[0]

	// Check for load errors
	if len(pkg.Errors) > 0 {
		// Return syntax errors as diagnostics
		var diagnostics []Diagnostic
		for _, e := range pkg.Errors {
			diagnostics = append(diagnostics, Diagnostic{
				File:    filename,
				Line:    1, // Package errors don't always have position
				Column:  1,
				Message: e.Msg,
				Level:   "error",
			})
		}
		return diagnostics, nil
	}

	// Create the analysis pass
	pass := &analysis.Pass{
		Analyzer:   gobound.Analyzer,
		Fset:       pkg.Fset,
		Files:      pkg.Syntax,
		OtherFiles: nil,
		Pkg:        pkg.Types,
		TypesInfo:  pkg.TypesInfo,
		TypesSizes: pkg.TypesSizes,
		Report: func(d analysis.Diagnostic) {
			// This will be captured below
		},
		ResultOf: make(map[*analysis.Analyzer]interface{}),
	}

	// Run the inspect analyzer first (required by gobound)
	inspectResult, err := runInspect(pass)
	if err != nil {
		return nil, fmt.Errorf("failed to run inspect: %w", err)
	}
	pass.ResultOf[inspect.Analyzer] = inspectResult

	// Collect diagnostics
	var diagnostics []Diagnostic
	pass.Report = func(d analysis.Diagnostic) {
		pos := pkg.Fset.Position(d.Pos)
		level := "warning"
		// Check if the message indicates a violation vs warning
		if contains(d.Message, "violated") {
			level = "error"
		}
		diagnostics = append(diagnostics, Diagnostic{
			File:    filename,
			Line:    pos.Line,
			Column:  pos.Column,
			Message: d.Message,
			Level:   level,
		})
	}

	// Run the gobound analyzer
	_, err = gobound.Analyzer.Run(pass)
	if err != nil {
		return nil, fmt.Errorf("analysis failed: %w", err)
	}

	return diagnostics, nil
}

// runInspect runs the inspect analyzer to produce the inspector result.
func runInspect(pass *analysis.Pass) (*inspector.Inspector, error) {
	// Build the inspector from the AST
	var allNodes []ast.Node
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			if n != nil {
				allNodes = append(allNodes, n)
			}
			return true
		})
	}

	return inspector.New(pass.Files), nil
}

// contains checks if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsHelper(s, substr))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Alternative simpler approach using just go/parser for basic parsing validation
func parseAndValidate(code, filename string) ([]Diagnostic, error) {
	fset := token.NewFileSet()
	_, err := parser.ParseFile(fset, filename, code, parser.ParseComments)
	if err != nil {
		return []Diagnostic{{
			File:    filename,
			Line:    1,
			Column:  1,
			Message: err.Error(),
			Level:   "error",
		}}, nil
	}
	return nil, nil
}
