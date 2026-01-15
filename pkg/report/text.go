// Package report formats diagnostics for output.
package report

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gobound/gobound/pkg/types"
)

// sourceCache caches file contents to avoid re-reading files
var sourceCache = make(map[string][]string)

// getSourceLines returns the lines of a source file, using cache if available.
// Returns nil if file cannot be read.
func getSourceLines(filePath string) []string {
	if lines, ok := sourceCache[filePath]; ok {
		return lines
	}

	file, err := os.Open(filePath)
	if err != nil {
		return nil
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	sourceCache[filePath] = lines
	return lines
}

// formatSourceContext returns the source line and pointer for a diagnostic
func formatSourceContext(filePath string, line, column int) string {
	lines := getSourceLines(filePath)
	if lines == nil || line < 1 || line > len(lines) {
		return ""
	}

	sourceLine := lines[line-1]
	if sourceLine == "" {
		return ""
	}

	// Build the pointer line
	var pointer strings.Builder
	for i := 0; i < column-1 && i < len(sourceLine); i++ {
		if sourceLine[i] == '\t' {
			pointer.WriteByte('\t')
		} else {
			pointer.WriteByte(' ')
		}
	}
	pointer.WriteString("^")

	return fmt.Sprintf("    %s\n    %s", sourceLine, pointer.String())
}

// FormatText formats diagnostics as human-readable text with source context.
// Output format:
//
//	{file}:{line}:{column}: {level}: {message}
//	    {source line}
//	    {pointer}
//	  in call to: {function}({args})
//	  note: constraint '{constraint}' defined at {constraint_file}:{constraint_line}
//	  suggestion: {suggestion text} (warnings only)
//
// Diagnostics are sorted by file, then line number.
// Empty output for no diagnostics.
func FormatText(diagnostics []types.Diagnostic) string {
	if len(diagnostics) == 0 {
		return ""
	}

	// Sort diagnostics by file, then line number
	sorted := make([]types.Diagnostic, len(diagnostics))
	copy(sorted, diagnostics)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].File != sorted[j].File {
			return sorted[i].File < sorted[j].File
		}
		if sorted[i].Line != sorted[j].Line {
			return sorted[i].Line < sorted[j].Line
		}
		return sorted[i].Column < sorted[j].Column
	})

	var output []string
	for _, d := range sorted {
		// Make file path relative to current directory if possible
		file := d.File
		absPath := file
		if abs, err := filepath.Abs(file); err == nil {
			absPath = abs
			if cwd, err := filepath.Abs("."); err == nil {
				if relPath, err := filepath.Rel(cwd, abs); err == nil {
					file = relPath
				}
			}
		}

		// Main diagnostic line
		diagLine := fmt.Sprintf("%s:%d:%d: %s: %s",
			file,
			d.Line,
			d.Column,
			d.Level,
			d.Message,
		)
		output = append(output, diagLine)

		// Add source context for the call site
		context := formatSourceContext(absPath, d.Line, d.Column)
		if context != "" {
			output = append(output, context)
		}

		// Add "in call to:" line showing the function being called
		if d.CallExpr != "" {
			callLine := fmt.Sprintf("  in call to: %s", d.CallExpr)
			output = append(output, callLine)
		}

		// Add note about where the constraint is defined (if different from call site)
		if d.Constraint.File != "" && d.Constraint.Line > 0 {
			constraintFile := d.Constraint.File
			if cwd, err := filepath.Abs("."); err == nil {
				if abs, err := filepath.Abs(constraintFile); err == nil {
					if relPath, err := filepath.Rel(cwd, abs); err == nil {
						constraintFile = relPath
					}
				}
			}
			// Show constraint location if it's in a different file or different line
			if constraintFile != file || d.Constraint.Line != d.Line {
				note := fmt.Sprintf("  note: constraint '%s' defined at %s:%d",
					d.Constraint.Raw,
					constraintFile,
					d.Constraint.Line,
				)
				output = append(output, note)
			}
		}

		// Add suggestion for warnings (not errors - those require code changes)
		if d.Suggestion != "" && d.Level == "warning" {
			suggestion := fmt.Sprintf("  suggestion: %s", d.Suggestion)
			output = append(output, suggestion)
		}
	}

	return strings.Join(output, "\n")
}

// ClearSourceCache clears the cached source files (useful for testing)
func ClearSourceCache() {
	sourceCache = make(map[string][]string)
}
