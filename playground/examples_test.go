package playground_test

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gobound/gobound/pkg/analyzer"
)

// TestPlaygroundExamples verifies that all playground examples produce
// the expected diagnostics as specified in their // want comments.
// This ensures the examples shown to users always work correctly.
func TestPlaygroundExamples(t *testing.T) {
	// Find the examples directory relative to the test file
	// analysistest expects testdata/src/<package>/ structure
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	// The examples are in playground/examples/, we need testdata/src/examples/
	// Create a temporary testdata structure that points to examples
	testdata := filepath.Join(wd, "testdata")

	// Create testdata/src/ if it doesn't exist
	srcDir := filepath.Join(testdata, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatalf("Failed to create testdata/src: %v", err)
	}

	// Create symlink from testdata/src/examples -> examples
	linkPath := filepath.Join(srcDir, "examples")
	targetPath := filepath.Join(wd, "examples")

	// Remove existing link if present
	os.Remove(linkPath)

	// Create symlink
	if err := os.Symlink(targetPath, linkPath); err != nil {
		t.Fatalf("Failed to create symlink: %v", err)
	}
	defer os.RemoveAll(testdata) // Cleanup after test

	// Run analysistest on the examples package
	analysistest.Run(t, testdata, analyzer.Analyzer, "examples")
}
