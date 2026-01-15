package report

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/gobound/gobound/pkg/types"
)

func TestFormatText_SingleError(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "constraint violated: x > 0 (argument is literal -1)",
			File:    "main.go",
			Line:    15,
			Column:  5,
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	if !strings.Contains(result, "main.go:15:5:") {
		t.Errorf("expected file:line:column, got %s", result)
	}
	if !strings.Contains(result, "error:") {
		t.Errorf("expected 'error:', got %s", result)
	}
	if !strings.Contains(result, "constraint violated") {
		t.Errorf("expected 'constraint violated', got %s", result)
	}
}

func TestFormatText_SingleWarning(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "warning",
			Message: "cannot prove constraint: ptr != nil",
			File:    "main.go",
			Line:    23,
			Column:  9,
			Constraint: types.Constraint{
				Raw:  "ptr != nil",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	if !strings.Contains(result, "main.go:23:9:") {
		t.Errorf("expected file:line:column, got %s", result)
	}
	if !strings.Contains(result, "warning:") {
		t.Errorf("expected 'warning:', got %s", result)
	}
	if !strings.Contains(result, "cannot prove") {
		t.Errorf("expected 'cannot prove', got %s", result)
	}
}

func TestFormatText_MultipleDiagnostics_Sorted(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "error in file b",
			File:    "b.go",
			Line:    10,
			Column:  1,
		},
		{
			Level:   "error",
			Message: "error at line 5",
			File:    "a.go",
			Line:    5,
			Column:  1,
		},
		{
			Level:   "warning",
			Message: "warning at line 15",
			File:    "a.go",
			Line:    15,
			Column:  1,
		},
	}

	result := FormatText(diagnostics)
	lines := strings.Split(result, "\n")

	if len(lines) != 3 {
		t.Errorf("expected 3 lines, got %d", len(lines))
	}

	// Should be sorted by file, then line
	if !strings.HasPrefix(lines[0], "a.go:5:") {
		t.Errorf("expected first line to be a.go:5, got %s", lines[0])
	}
	if !strings.HasPrefix(lines[1], "a.go:15:") {
		t.Errorf("expected second line to be a.go:15, got %s", lines[1])
	}
	if !strings.HasPrefix(lines[2], "b.go:10:") {
		t.Errorf("expected third line to be b.go:10, got %s", lines[2])
	}
}

func TestFormatText_NoDiagnostics_EmptyOutput(t *testing.T) {
	diagnostics := []types.Diagnostic{}

	result := FormatText(diagnostics)

	if result != "" {
		t.Errorf("expected empty output for no diagnostics, got %s", result)
	}
}

func TestFormatJSON_SingleDiagnostic(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "constraint violated: x > 0",
			File:    "main.go",
			Line:    15,
			Column:  5,
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
			},
		},
	}

	result, err := FormatJSON(diagnostics)
	if err != nil {
		t.Fatalf("FormatJSON returned error: %v", err)
	}

	// Verify it's valid JSON
	var parsed []jsonDiagnostic
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}

	if len(parsed) != 1 {
		t.Errorf("expected 1 diagnostic, got %d", len(parsed))
	}

	d := parsed[0]
	if d.File != "main.go" {
		t.Errorf("expected file 'main.go', got %s", d.File)
	}
	if d.Line != 15 {
		t.Errorf("expected line 15, got %d", d.Line)
	}
	if d.Column != 5 {
		t.Errorf("expected column 5, got %d", d.Column)
	}
	if d.Level != "error" {
		t.Errorf("expected level 'error', got %s", d.Level)
	}
	if d.Constraint.Raw != "x > 0" {
		t.Errorf("expected constraint raw 'x > 0', got %s", d.Constraint.Raw)
	}
	if d.Constraint.Kind != "requires" {
		t.Errorf("expected constraint kind 'requires', got %s", d.Constraint.Kind)
	}
}

func TestFormatJSON_NoDiagnostics_EmptyArray(t *testing.T) {
	diagnostics := []types.Diagnostic{}

	result, err := FormatJSON(diagnostics)
	if err != nil {
		t.Fatalf("FormatJSON returned error: %v", err)
	}

	if string(result) != "[]" {
		t.Errorf("expected '[]' for no diagnostics, got %s", string(result))
	}
}

func TestFormatJSON_SpecialCharactersEscaped(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: `message with "quotes" and \backslash`,
			File:    "test.go",
			Line:    1,
			Column:  1,
			Constraint: types.Constraint{
				Raw:  `s != ""`,
				Kind: "requires",
			},
		},
	}

	result, err := FormatJSON(diagnostics)
	if err != nil {
		t.Fatalf("FormatJSON returned error: %v", err)
	}

	// Verify it's valid JSON (special chars must be escaped)
	var parsed []jsonDiagnostic
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatalf("result is not valid JSON: %v (result: %s)", err, string(result))
	}

	// Verify the content was preserved correctly
	if !strings.Contains(parsed[0].Message, `"quotes"`) {
		t.Errorf("quotes not preserved, got %s", parsed[0].Message)
	}
}

func TestFormatJSON_MultipleDiagnostics(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "error 1",
			File:    "a.go",
			Line:    1,
			Column:  1,
		},
		{
			Level:   "warning",
			Message: "warning 1",
			File:    "b.go",
			Line:    2,
			Column:  2,
		},
	}

	result, err := FormatJSON(diagnostics)
	if err != nil {
		t.Fatalf("FormatJSON returned error: %v", err)
	}

	var parsed []jsonDiagnostic
	if err := json.Unmarshal(result, &parsed); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}

	if len(parsed) != 2 {
		t.Errorf("expected 2 diagnostics, got %d", len(parsed))
	}
}

func TestFormatText_ColumnSorting(t *testing.T) {
	// Test that diagnostics on the same line are sorted by column
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "second",
			File:    "test.go",
			Line:    10,
			Column:  20,
		},
		{
			Level:   "error",
			Message: "first",
			File:    "test.go",
			Line:    10,
			Column:  5,
		},
	}

	result := FormatText(diagnostics)
	lines := strings.Split(result, "\n")

	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	if !strings.Contains(lines[0], "first") {
		t.Errorf("expected first line to contain 'first', got %s", lines[0])
	}
	if !strings.Contains(lines[1], "second") {
		t.Errorf("expected second line to contain 'second', got %s", lines[1])
	}
}
