package report

import (
	"encoding/json"
	"os"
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

// =============================================================================
// SOURCE CONTEXT TESTS
// =============================================================================

func TestFormatText_WithSourceContext(t *testing.T) {
	// Create a temp file with known content
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/source.go"
	content := `package main

func example() {
	processValue(-1)
}
`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	// Clear cache to ensure fresh read
	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "constraint violated: x > 0",
			File:    tmpFile,
			Line:    4,
			Column:  2,
		},
	}

	result := FormatText(diagnostics)

	// Should contain the source line
	if !strings.Contains(result, "processValue(-1)") {
		t.Errorf("expected source line in output, got:\n%s", result)
	}

	// Should contain the pointer
	if !strings.Contains(result, "^") {
		t.Errorf("expected pointer in output, got:\n%s", result)
	}
}

func TestFormatText_PointerAlignmentWithTabs(t *testing.T) {
	// Create a temp file with tab indentation
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/tabs.go"
	content := "package main\n\nfunc f() {\n\t\tcall()\n}\n"
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "error",
			File:    tmpFile,
			Line:    4,
			Column:  3, // After the two tabs
		},
	}

	result := FormatText(diagnostics)

	// The pointer line should preserve tab characters for alignment
	lines := strings.Split(result, "\n")
	foundPointer := false
	for _, line := range lines {
		if strings.Contains(line, "^") {
			foundPointer = true
			// Should have tabs before the caret for proper alignment
			if !strings.Contains(line, "\t\t^") {
				t.Errorf("expected tabs before pointer for alignment, got: %q", line)
			}
		}
	}
	if !foundPointer {
		t.Errorf("expected pointer line in output")
	}
}

func TestFormatText_WithConstraintNote(t *testing.T) {
	// Create temp files
	tmpDir := t.TempDir()
	callerFile := tmpDir + "/caller.go"
	apiFile := tmpDir + "/api.go"

	// Create files (content doesn't matter for this test)
	if err := os.WriteFile(callerFile, []byte("package main\n\nfunc f() { call() }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(apiFile, []byte("package main\n\n// requires: x > 0\nfunc call() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "constraint violated: x > 0",
			File:    callerFile,
			Line:    3,
			Column:  12,
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
				File: apiFile,
				Line: 3,
			},
		},
	}

	result := FormatText(diagnostics)

	// Should contain note about constraint location
	if !strings.Contains(result, "note:") {
		t.Errorf("expected note in output, got:\n%s", result)
	}
	if !strings.Contains(result, "constraint 'x > 0' defined at") {
		t.Errorf("expected constraint location note, got:\n%s", result)
	}
	if !strings.Contains(result, "api.go:3") {
		t.Errorf("expected constraint file:line in note, got:\n%s", result)
	}
}

func TestFormatText_NoNoteWhenSameLocation(t *testing.T) {
	// When constraint is on the same line as the error, no note is needed
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/same.go"
	if err := os.WriteFile(tmpFile, []byte("package main\n\nfunc f() { call() }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "constraint violated",
			File:    tmpFile,
			Line:    3,
			Column:  12,
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
				File: tmpFile, // Same file
				Line: 3,       // Same line
			},
		},
	}

	result := FormatText(diagnostics)

	// Should NOT contain note (same location)
	if strings.Contains(result, "note:") {
		t.Errorf("expected no note when constraint is at same location, got:\n%s", result)
	}
}

func TestFormatText_NonExistentFile(t *testing.T) {
	// Source context should be gracefully skipped for non-existent files
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "error message",
			File:    "/nonexistent/path/file.go",
			Line:    10,
			Column:  5,
		},
	}

	result := FormatText(diagnostics)

	// Should still have the main diagnostic line
	if !strings.Contains(result, "error:") {
		t.Errorf("expected error level, got:\n%s", result)
	}
	if !strings.Contains(result, "error message") {
		t.Errorf("expected message, got:\n%s", result)
	}
	// Should not crash and should only have the diagnostic line
	lines := strings.Split(result, "\n")
	if len(lines) != 1 {
		t.Errorf("expected 1 line for non-existent file, got %d:\n%s", len(lines), result)
	}
}

func TestClearSourceCache(t *testing.T) {
	// Create a temp file
	tmpDir := t.TempDir()
	tmpFile := tmpDir + "/cache_test.go"
	if err := os.WriteFile(tmpFile, []byte("original content\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Read it once to populate cache
	lines1 := getSourceLines(tmpFile)
	if len(lines1) == 0 {
		t.Fatal("expected lines from first read")
	}

	// Modify the file
	if err := os.WriteFile(tmpFile, []byte("modified content\nline 2\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Read again without clearing - should get cached version
	lines2 := getSourceLines(tmpFile)
	if len(lines2) != len(lines1) {
		t.Errorf("expected cached version with %d lines, got %d", len(lines1), len(lines2))
	}

	// Clear cache
	ClearSourceCache()

	// Read again - should get new content
	lines3 := getSourceLines(tmpFile)
	if len(lines3) != 2 {
		t.Errorf("expected 2 lines after cache clear, got %d", len(lines3))
	}
}

// =============================================================================
// SUGGESTION DISPLAY TESTS
// =============================================================================

func TestFormatText_WarningSuggestion(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:      "warning",
			Message:    "cannot prove constraint: x > 0",
			File:       "main.go",
			Line:       15,
			Column:     5,
			Suggestion: "add '// assumes: x > 0' before line 15 if you've validated this elsewhere",
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	// Should contain the suggestion
	if !strings.Contains(result, "suggestion:") {
		t.Errorf("expected 'suggestion:' in output, got:\n%s", result)
	}
	if !strings.Contains(result, "// assumes: x > 0") {
		t.Errorf("expected constraint text in suggestion, got:\n%s", result)
	}
}

func TestFormatText_ErrorNoSuggestion(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:      "error",
			Message:    "constraint violated: x > 0 (argument is -1)",
			File:       "main.go",
			Line:       15,
			Column:     5,
			Suggestion: "add '// assumes: x > 0' before line 15 if you've validated this elsewhere", // Suggestion provided but should not be displayed
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	// Should NOT contain the suggestion for errors
	if strings.Contains(result, "suggestion:") {
		t.Errorf("errors should not display suggestions, got:\n%s", result)
	}
}

func TestFormatText_EmptySuggestionNotDisplayed(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:      "warning",
			Message:    "cannot prove constraint: x > 0",
			File:       "main.go",
			Line:       15,
			Column:     5,
			Suggestion: "", // Empty suggestion
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	// Should NOT contain suggestion line if suggestion is empty
	if strings.Contains(result, "suggestion:") {
		t.Errorf("empty suggestions should not be displayed, got:\n%s", result)
	}
}

func TestFormatText_NilCheckSuggestion(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:      "warning",
			Message:    "cannot prove constraint: ptr != nil",
			File:       "caller.go",
			Line:       25,
			Column:     9,
			Suggestion: "add '// assumes: ptr != nil' before line 25 if you've validated this elsewhere",
			Constraint: types.Constraint{
				Raw:  "ptr != nil",
				Kind: "requires",
			},
		},
	}

	result := FormatText(diagnostics)

	// Should contain nil check suggestion
	if !strings.Contains(result, "suggestion:") {
		t.Errorf("expected 'suggestion:' in output, got:\n%s", result)
	}
	if !strings.Contains(result, "ptr != nil") {
		t.Errorf("expected nil check in suggestion, got:\n%s", result)
	}
}

func TestFormatText_MultipleDiagnosticsWithSuggestions(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:      "warning",
			Message:    "cannot prove constraint: x > 0",
			File:       "a.go",
			Line:       10,
			Column:     1,
			Suggestion: "add '// assumes: x > 0' before line 10 if you've validated this elsewhere",
		},
		{
			Level:      "error",
			Message:    "constraint violated: y != nil",
			File:       "a.go",
			Line:       20,
			Column:     1,
			Suggestion: "add '// assumes: y != nil' before line 20 if you've validated this elsewhere", // Should not be shown
		},
		{
			Level:      "warning",
			Message:    "cannot prove constraint: z > 0",
			File:       "b.go",
			Line:       5,
			Column:     1,
			Suggestion: "add '// assumes: z > 0' before line 5 if you've validated this elsewhere",
		},
	}

	result := FormatText(diagnostics)

	// Should have suggestions for warnings only
	// Count occurrences of "suggestion:"
	suggestionCount := strings.Count(result, "suggestion:")
	if suggestionCount != 2 {
		t.Errorf("expected 2 suggestions (for warnings only), got %d in:\n%s", suggestionCount, result)
	}

	// Should contain specific suggestions
	if !strings.Contains(result, "x > 0") {
		t.Errorf("expected x > 0 suggestion, got:\n%s", result)
	}
	if !strings.Contains(result, "z > 0") {
		t.Errorf("expected z > 0 suggestion, got:\n%s", result)
	}
}

// =============================================================================
// CALL CHAIN TESTS (Task 4.2: Better Error Messages with Call Chain)
// =============================================================================

func TestFormatText_WithCallExpr(t *testing.T) {
	// Create temp file
	tmpDir := t.TempDir()
	callerFile := tmpDir + "/caller.go"
	apiFile := tmpDir + "/api.go"

	// Create files
	if err := os.WriteFile(callerFile, []byte("package main\n\nfunc f() { Process(value) }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(apiFile, []byte("package main\n\n// requires: x > 0\nfunc Process(x int) {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:    "error",
			Message:  "constraint violated: x > 0 (argument is value)",
			File:     callerFile,
			Line:     3,
			Column:   12,
			FuncName: "Process",
			CallExpr: "Process(value)",
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
				File: apiFile,
				Line: 3,
			},
		},
	}

	result := FormatText(diagnostics)

	// Should contain "in call to:" line
	if !strings.Contains(result, "in call to: Process(value)") {
		t.Errorf("expected 'in call to: Process(value)' in output, got:\n%s", result)
	}
	// Should also contain note about constraint location
	if !strings.Contains(result, "note: constraint 'x > 0' defined at") {
		t.Errorf("expected constraint location note, got:\n%s", result)
	}
	if !strings.Contains(result, "api.go:3") {
		t.Errorf("expected constraint file:line in note, got:\n%s", result)
	}
}

func TestFormatText_WithCallExprMultipleArgs(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:    "error",
			Message:  "constraint violated: x > 0",
			File:     "test.go",
			Line:     10,
			Column:   5,
			FuncName: "ProcessData",
			CallExpr: "ProcessData(-1, \"hello\", ctx)",
		},
	}

	result := FormatText(diagnostics)

	// Should contain the full call expression with all arguments
	if !strings.Contains(result, "in call to: ProcessData(-1, \"hello\", ctx)") {
		t.Errorf("expected full call expression in output, got:\n%s", result)
	}
}

func TestFormatText_NoCallExprWhenEmpty(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "some error",
			File:    "test.go",
			Line:    5,
			Column:  1,
			// FuncName and CallExpr are empty
		},
	}

	result := FormatText(diagnostics)

	// Should NOT contain "in call to:" when CallExpr is empty
	if strings.Contains(result, "in call to:") {
		t.Errorf("expected no 'in call to:' when CallExpr is empty, got:\n%s", result)
	}
}

func TestFormatText_FullChainOutput(t *testing.T) {
	// Test the full expected output format from the task:
	//   caller.go:5: error: constraint violated: x > 0
	//     in call to: Process(value)
	//     note: constraint 'x > 0' defined at api.go:10

	tmpDir := t.TempDir()
	callerFile := tmpDir + "/caller.go"
	apiFile := tmpDir + "/api.go"

	// Create caller file with content at line 5
	callerContent := "package main\n\nimport \"fmt\"\n\nfunc main() { Process(value) }\n"
	if err := os.WriteFile(callerFile, []byte(callerContent), 0644); err != nil {
		t.Fatal(err)
	}
	// Create api file with constraint at line 10
	apiContent := "package main\n\nimport \"fmt\"\n\nfunc helper() {}\n\nfunc other() {}\n\n// requires: x > 0\nfunc Process(x int) {}\n"
	if err := os.WriteFile(apiFile, []byte(apiContent), 0644); err != nil {
		t.Fatal(err)
	}

	ClearSourceCache()

	diagnostics := []types.Diagnostic{
		{
			Level:    "error",
			Message:  "constraint violated: x > 0",
			File:     callerFile,
			Line:     5,
			Column:   15,
			FuncName: "Process",
			CallExpr: "Process(value)",
			Constraint: types.Constraint{
				Raw:  "x > 0",
				Kind: "requires",
				File: apiFile,
				Line: 9,
			},
		},
	}

	result := FormatText(diagnostics)

	// Verify all expected lines are present
	if !strings.Contains(result, "error: constraint violated: x > 0") {
		t.Errorf("expected main error line, got:\n%s", result)
	}
	if !strings.Contains(result, "in call to: Process(value)") {
		t.Errorf("expected 'in call to:' line, got:\n%s", result)
	}
	if !strings.Contains(result, "note: constraint 'x > 0' defined at") {
		t.Errorf("expected 'note:' line, got:\n%s", result)
	}

	// Verify the order: error line comes before "in call to:" which comes before "note:"
	lines := strings.Split(result, "\n")
	var errorLineIdx, callLineIdx, noteLineIdx int = -1, -1, -1
	for i, line := range lines {
		if strings.Contains(line, "error: constraint violated") {
			errorLineIdx = i
		}
		if strings.Contains(line, "in call to:") {
			callLineIdx = i
		}
		if strings.Contains(line, "note:") {
			noteLineIdx = i
		}
	}

	if errorLineIdx == -1 || callLineIdx == -1 || noteLineIdx == -1 {
		t.Errorf("missing expected lines, got:\n%s", result)
	}

	if errorLineIdx >= callLineIdx {
		t.Errorf("expected error line before 'in call to:' line")
	}
	if callLineIdx >= noteLineIdx {
		t.Errorf("expected 'in call to:' line before 'note:' line")
	}
}

func TestFormatJSON_WithCallExpr(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:    "error",
			Message:  "constraint violated: x > 0",
			File:     "test.go",
			Line:     10,
			Column:   5,
			FuncName: "Process",
			CallExpr: "Process(value)",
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
		t.Fatalf("expected 1 diagnostic, got %d", len(parsed))
	}

	// Check the new fields are present
	if parsed[0].FuncName != "Process" {
		t.Errorf("expected FuncName 'Process', got %s", parsed[0].FuncName)
	}
	if parsed[0].CallExpr != "Process(value)" {
		t.Errorf("expected CallExpr 'Process(value)', got %s", parsed[0].CallExpr)
	}
}

func TestFormatJSON_OmitEmptyCallExpr(t *testing.T) {
	diagnostics := []types.Diagnostic{
		{
			Level:   "error",
			Message: "some error",
			File:    "test.go",
			Line:    10,
			Column:  5,
			// FuncName and CallExpr are empty
		},
	}

	result, err := FormatJSON(diagnostics)
	if err != nil {
		t.Fatalf("FormatJSON returned error: %v", err)
	}

	// When FuncName and CallExpr are empty, they should be omitted from JSON (omitempty)
	resultStr := string(result)
	if strings.Contains(resultStr, "func_name") {
		t.Errorf("expected func_name to be omitted when empty, got: %s", resultStr)
	}
	if strings.Contains(resultStr, "call_expr") {
		t.Errorf("expected call_expr to be omitted when empty, got: %s", resultStr)
	}
}
