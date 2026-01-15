// Package report formats diagnostics for output.
package report

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/gobound/gobound/pkg/types"
)

// FormatText formats diagnostics as human-readable text.
// Output format: {file}:{line}:{column}: {level}: {message}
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

	var lines []string
	for _, d := range sorted {
		// Make file path relative to current directory if possible
		file := d.File
		if absPath, err := filepath.Abs(file); err == nil {
			if cwd, err := filepath.Abs("."); err == nil {
				if relPath, err := filepath.Rel(cwd, absPath); err == nil {
					file = relPath
				}
			}
		}

		line := fmt.Sprintf("%s:%d:%d: %s: %s",
			file,
			d.Line,
			d.Column,
			d.Level,
			d.Message,
		)
		lines = append(lines, line)
	}

	return strings.Join(lines, "\n")
}
