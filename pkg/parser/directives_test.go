package parser

import (
	"testing"
)

// =============================================================================
// FILE IGNORE DIRECTIVE TESTS
// =============================================================================

// TestParseIgnoreDirectives_IgnoreFile tests parsing gobound:ignore-file directive
func TestParseIgnoreDirectives_IgnoreFile(t *testing.T) {
	src := `// gobound:ignore-file
package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // This should be ignored
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have one directive
	found := false
	for _, d := range directives {
		if d.Kind == "file" {
			found = true
			if d.File != "test.go" {
				t.Errorf("expected file 'test.go', got %q", d.File)
			}
		}
	}
	if !found {
		t.Errorf("expected ignore-file directive, got directives: %+v", directives)
	}
}

// TestParseIgnoreDirectives_IgnoreFileInPackageComment tests ignore-file in package doc
func TestParseIgnoreDirectives_IgnoreFileInPackageComment(t *testing.T) {
	src := `// Package test is a test package.
// gobound:ignore-file
package test

// requires: x > 0
func needsPositive(x int) {}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	found := false
	for _, d := range directives {
		if d.Kind == "file" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected ignore-file directive in package comment, got: %+v", directives)
	}
}

// TestIgnoreMap_IsFileIgnored tests the IsFileIgnored method
func TestIgnoreMap_IsFileIgnored(t *testing.T) {
	im := NewIgnoreMap()
	im.AddFileIgnore("ignored.go")

	if !im.IsFileIgnored("ignored.go") {
		t.Errorf("expected ignored.go to be ignored")
	}
	if im.IsFileIgnored("other.go") {
		t.Errorf("expected other.go to not be ignored")
	}
}

// =============================================================================
// IGNORE-NEXT N DIRECTIVE TESTS
// =============================================================================

// TestParseIgnoreDirectives_IgnoreNext tests parsing gobound:ignore-next N directive
func TestParseIgnoreDirectives_IgnoreNext(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore-next 2
	needsPositive(-1) // line +1: ignored
	needsPositive(-2) // line +2: ignored
	needsPositive(-3) // line +3: NOT ignored
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have one range directive with N=2
	found := false
	for _, d := range directives {
		if d.Kind == "next" && d.N == 2 {
			found = true
			// Directive is on line 7, should ignore lines 8-9
			if d.Line != 7 {
				t.Errorf("expected directive on line 7, got %d", d.Line)
			}
		}
	}
	if !found {
		t.Errorf("expected ignore-next 2 directive, got: %+v", directives)
	}
}

// TestIgnoreMap_IsLineInIgnoredRange_Next tests line checking for ignore-next
func TestIgnoreMap_IsLineInIgnoredRange_Next(t *testing.T) {
	im := NewIgnoreMap()
	// ignore-next 3 on line 10 means lines 11, 12, 13 are ignored
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 11,
		EndLine:   13,
	})

	tests := []struct {
		line     int
		expected bool
	}{
		{10, false}, // before range
		{11, true},  // start of range
		{12, true},  // middle of range
		{13, true},  // end of range
		{14, false}, // after range
	}

	for _, tt := range tests {
		result := im.IsLineInIgnoredRange("test.go", tt.line)
		if result != tt.expected {
			t.Errorf("line %d: expected %v, got %v", tt.line, tt.expected, result)
		}
	}
}

// =============================================================================
// IGNORE-BLOCK START/END DIRECTIVE TESTS
// =============================================================================

// TestParseIgnoreDirectives_IgnoreBlock tests parsing gobound:ignore-block directives
func TestParseIgnoreDirectives_IgnoreBlock(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore-block start
	needsPositive(-1) // ignored
	needsPositive(-2) // ignored
	// gobound:ignore-block end
	needsPositive(-3) // NOT ignored
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have one block range
	foundStart := false
	foundEnd := false
	for _, d := range directives {
		if d.Kind == "block-start" {
			foundStart = true
		}
		if d.Kind == "block-end" {
			foundEnd = true
		}
	}
	if !foundStart || !foundEnd {
		t.Errorf("expected block start and end directives, got: %+v", directives)
	}
}

// TestIgnoreMap_IsLineInIgnoredRange_Block tests line checking for ignore-block
func TestIgnoreMap_IsLineInIgnoredRange_Block(t *testing.T) {
	im := NewIgnoreMap()
	// Block from line 7 to line 10
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 7,
		EndLine:   10,
	})

	tests := []struct {
		line     int
		expected bool
	}{
		{6, false},  // before block
		{7, true},   // start of block (the start directive line itself)
		{8, true},   // inside block
		{9, true},   // inside block
		{10, true},  // end of block (the end directive line itself)
		{11, false}, // after block
	}

	for _, tt := range tests {
		result := im.IsLineInIgnoredRange("test.go", tt.line)
		if result != tt.expected {
			t.Errorf("line %d: expected %v, got %v", tt.line, tt.expected, result)
		}
	}
}

// TestParseIgnoreDirectives_UnclosedBlock tests handling of unclosed ignore-block
func TestParseIgnoreDirectives_UnclosedBlock(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore-block start
	needsPositive(-1) // ignored
	// No matching end - should warn but not crash
}
`
	// Should not crash, but may return incomplete directives
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives should not error on unclosed block: %v", err)
	}

	// The block start should still be recorded
	foundStart := false
	for _, d := range directives {
		if d.Kind == "block-start" {
			foundStart = true
		}
	}
	if !foundStart {
		t.Errorf("expected block-start directive even with unclosed block")
	}
}

// =============================================================================
// INTEGRATION TESTS - IgnoreMap.ShouldIgnore with bulk directives
// =============================================================================

// TestIgnoreMap_ShouldIgnore_WithFileIgnore tests ShouldIgnore respects file ignores
func TestIgnoreMap_ShouldIgnore_WithFileIgnore(t *testing.T) {
	im := NewIgnoreMap()
	im.AddFileIgnore("ignored.go")

	// File ignore should ignore all levels
	if !im.ShouldIgnore("ignored.go", 10, "error") {
		t.Errorf("expected file ignore to suppress errors")
	}
	if !im.ShouldIgnore("ignored.go", 10, "warning") {
		t.Errorf("expected file ignore to suppress warnings")
	}

	// Other files unaffected
	if im.ShouldIgnore("other.go", 10, "error") {
		t.Errorf("expected other.go errors to not be ignored")
	}
}

// TestIgnoreMap_ShouldIgnore_WithRangeIgnore tests ShouldIgnore respects range ignores
func TestIgnoreMap_ShouldIgnore_WithRangeIgnore(t *testing.T) {
	im := NewIgnoreMap()
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 10,
		EndLine:   15,
	})

	// Inside range should be ignored
	if !im.ShouldIgnore("test.go", 12, "error") {
		t.Errorf("expected range ignore to suppress errors at line 12")
	}

	// Outside range should not be ignored
	if im.ShouldIgnore("test.go", 5, "error") {
		t.Errorf("expected line 5 to not be ignored")
	}
	if im.ShouldIgnore("test.go", 20, "error") {
		t.Errorf("expected line 20 to not be ignored")
	}
}

// =============================================================================
// EXISTING IGNORE DIRECTIVE TESTS (verify we didn't break them)
// =============================================================================

// TestParseIgnoreDirectives_ExistingLineIgnore tests existing line ignore still works
func TestParseIgnoreDirectives_ExistingLineIgnore(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore
	needsPositive(-1)
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have one line ignore directive
	found := false
	for _, d := range directives {
		if d.Kind == "uncertain" || d.Kind == "" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected existing line ignore directive, got: %+v", directives)
	}
}

// TestParseIgnoreDirectives_ExistingIgnoreAll tests existing ignore all still works
func TestParseIgnoreDirectives_ExistingIgnoreAll(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore all
	needsPositive(-1)
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have one ignore all directive
	found := false
	for _, d := range directives {
		if d.Kind == "all" {
			found = true
		}
	}
	if !found {
		t.Errorf("expected ignore all directive, got: %+v", directives)
	}
}

// =============================================================================
// IGNORE-FILE POSITION TESTS
// =============================================================================

// TestParseIgnoreDirectives_IgnoreFileNotAtTop tests ignore-file must be at top
func TestParseIgnoreDirectives_IgnoreFileNotAtTop(t *testing.T) {
	src := `package test

// requires: x > 0
func needsPositive(x int) {}

// gobound:ignore-file - this is too late!
func caller() {
	needsPositive(-1)
}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should NOT find an ignore-file directive since it's not at the top
	for _, d := range directives {
		if d.Kind == "file" {
			t.Errorf("ignore-file should only work at top of file, got: %+v", d)
		}
	}
}
