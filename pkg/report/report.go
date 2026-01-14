// Package report formats diagnostics for output.
package report

import "github.com/gobound/gobound/pkg/types"

// FormatText formats diagnostics as human-readable text.
func FormatText(diagnostics []types.Diagnostic) string {
	return ""
}

// FormatJSON formats diagnostics as JSON.
func FormatJSON(diagnostics []types.Diagnostic) ([]byte, error) {
	return nil, nil
}
