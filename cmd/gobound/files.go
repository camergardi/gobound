package main

import (
	"os"
	"path/filepath"
	"strings"
)

// expandPatterns expands file patterns (like ./...) to actual file paths.
func expandPatterns(patterns []string) ([]string, error) {
	var files []string
	seen := make(map[string]bool)

	for _, pattern := range patterns {
		expanded, err := expandPattern(pattern)
		if err != nil {
			return nil, err
		}

		for _, file := range expanded {
			if !seen[file] {
				seen[file] = true
				files = append(files, file)
			}
		}
	}

	return files, nil
}

// expandPattern expands a single file pattern to actual file paths.
func expandPattern(pattern string) ([]string, error) {
	// Handle ./... and ./pkg/... patterns
	if strings.HasSuffix(pattern, "/...") {
		dir := strings.TrimSuffix(pattern, "/...")
		if dir == "." {
			dir = "."
		}
		return findGoFilesRecursive(dir)
	}

	// Handle *.go glob patterns
	if strings.Contains(pattern, "*") {
		return filepath.Glob(pattern)
	}

	// Check if it's a directory
	info, err := os.Stat(pattern)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil // Pattern doesn't match anything
		}
		return nil, err
	}

	if info.IsDir() {
		// Expand directory to all Go files in it (non-recursive)
		return findGoFilesInDir(pattern)
	}

	// Single file
	if strings.HasSuffix(pattern, ".go") {
		return []string{pattern}, nil
	}

	return nil, nil
}

// findGoFilesRecursive finds all .go files recursively in a directory.
// Excludes vendor/ and testdata/ directories.
func findGoFilesRecursive(root string) ([]string, error) {
	var files []string

	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip excluded directories
		if info.IsDir() {
			name := info.Name()
			if name == "vendor" || name == "testdata" || name == ".git" {
				return filepath.SkipDir
			}
			return nil
		}

		// Include .go files (skip test files if they're in testdata)
		if strings.HasSuffix(path, ".go") {
			files = append(files, path)
		}

		return nil
	})

	return files, err
}

// findGoFilesInDir finds all .go files in a single directory (non-recursive).
func findGoFilesInDir(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".go") {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}

	return files, nil
}
