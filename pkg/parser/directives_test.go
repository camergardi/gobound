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

// =============================================================================
// EDGE CASE TESTS
// =============================================================================

// TestParseIgnoreDirectives_IgnoreNextInvalidN tests handling of invalid N values
func TestParseIgnoreDirectives_IgnoreNextInvalidN(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantNext bool
	}{
		{
			name: "ignore-next with zero",
			src: `package test
// gobound:ignore-next 0
func test() {}
`,
			wantNext: false, // N=0 is invalid, should not create directive
		},
		{
			name: "ignore-next with negative",
			src: `package test
// gobound:ignore-next -1
func test() {}
`,
			wantNext: false, // Negative N is invalid
		},
		{
			name: "ignore-next without number",
			src: `package test
// gobound:ignore-next
func test() {}
`,
			wantNext: false, // Missing N is invalid
		},
		{
			name: "ignore-next with non-numeric",
			src: `package test
// gobound:ignore-next abc
func test() {}
`,
			wantNext: false, // Non-numeric N is invalid
		},
		{
			name: "ignore-next with valid number",
			src: `package test
// gobound:ignore-next 5
func test() {}
`,
			wantNext: true, // Valid case
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			directives, err := ParseIgnoreDirectives("test.go", []byte(tt.src))
			if err != nil {
				t.Fatalf("ParseIgnoreDirectives failed: %v", err)
			}

			foundNext := false
			for _, d := range directives {
				if d.Kind == "next" {
					foundNext = true
				}
			}

			if foundNext != tt.wantNext {
				t.Errorf("expected ignore-next directive found=%v, got found=%v, directives: %+v",
					tt.wantNext, foundNext, directives)
			}
		})
	}
}

// TestIgnoreMap_OverlappingRanges tests handling of overlapping ignore ranges
func TestIgnoreMap_OverlappingRanges(t *testing.T) {
	im := NewIgnoreMap()
	// Add two overlapping ranges
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 5,
		EndLine:   10,
	})
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 8,
		EndLine:   15,
	})

	tests := []struct {
		line     int
		expected bool
	}{
		{4, false},  // before both ranges
		{5, true},   // start of first range
		{7, true},   // in first range only
		{8, true},   // start of second range, in both
		{10, true},  // end of first range, in both
		{12, true},  // in second range only
		{15, true},  // end of second range
		{16, false}, // after both ranges
	}

	for _, tt := range tests {
		result := im.IsLineInIgnoredRange("test.go", tt.line)
		if result != tt.expected {
			t.Errorf("line %d: expected %v, got %v", tt.line, tt.expected, result)
		}
	}
}

// TestIgnoreMap_MultipleFiles tests ignore maps work correctly across multiple files
func TestIgnoreMap_MultipleFiles(t *testing.T) {
	im := NewIgnoreMap()

	// File ignore for one file
	im.AddFileIgnore("ignored.go")

	// Range ignore for another file
	im.AddRangeIgnore(RangeIgnore{
		File:      "partial.go",
		StartLine: 10,
		EndLine:   20,
	})

	// File-level checks
	if !im.IsFileIgnored("ignored.go") {
		t.Errorf("expected ignored.go to be file-ignored")
	}
	if im.IsFileIgnored("partial.go") {
		t.Errorf("expected partial.go to not be file-ignored")
	}
	if im.IsFileIgnored("other.go") {
		t.Errorf("expected other.go to not be file-ignored")
	}

	// Range checks
	if !im.IsLineInIgnoredRange("partial.go", 15) {
		t.Errorf("expected line 15 in partial.go to be in ignored range")
	}
	if im.IsLineInIgnoredRange("partial.go", 5) {
		t.Errorf("expected line 5 in partial.go to not be in ignored range")
	}
	if im.IsLineInIgnoredRange("ignored.go", 15) {
		t.Errorf("expected no range ignores for ignored.go (it has file ignore)")
	}

	// ShouldIgnore integrates all checks
	if !im.ShouldIgnore("ignored.go", 100, "error") {
		t.Errorf("expected ShouldIgnore for ignored.go line 100")
	}
	if !im.ShouldIgnore("partial.go", 15, "error") {
		t.Errorf("expected ShouldIgnore for partial.go line 15")
	}
	if im.ShouldIgnore("partial.go", 5, "error") {
		t.Errorf("expected not ShouldIgnore for partial.go line 5")
	}
}

// TestParseIgnoreDirectives_NestedBlocks tests handling of nested ignore blocks
func TestParseIgnoreDirectives_NestedBlocks(t *testing.T) {
	src := `package test

// gobound:ignore-block start
func outer1() {}
// gobound:ignore-block start
func nested() {}
// gobound:ignore-block end
func outer2() {}
// gobound:ignore-block end
func afterAll() {}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Should have 2 block-starts and 2 block-ends
	startCount := 0
	endCount := 0
	for _, d := range directives {
		if d.Kind == "block-start" {
			startCount++
		}
		if d.Kind == "block-end" {
			endCount++
		}
	}

	if startCount != 2 {
		t.Errorf("expected 2 block-start directives, got %d", startCount)
	}
	if endCount != 2 {
		t.Errorf("expected 2 block-end directives, got %d", endCount)
	}
}

// TestParseIgnoreDirectives_MixedDirectives tests file with all directive types
func TestParseIgnoreDirectives_MixedDirectives(t *testing.T) {
	src := `package test

// gobound:ignore
func test1() {}

// gobound:ignore all
func test2() {}

// gobound:ignore-next 2
func test3() {}
func test4() {}

// gobound:ignore-block start
func test5() {}
// gobound:ignore-block end
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	// Check we have all expected directive types
	found := map[string]bool{}
	for _, d := range directives {
		found[d.Kind] = true
	}

	expectedKinds := []string{"uncertain", "all", "next", "block-start", "block-end"}
	for _, kind := range expectedKinds {
		if !found[kind] {
			t.Errorf("expected to find directive kind %q, directives: %+v", kind, directives)
		}
	}
}

// TestIgnoreMap_ShouldIgnore_Priority tests the priority order of ignore checks
func TestIgnoreMap_ShouldIgnore_Priority(t *testing.T) {
	im := NewIgnoreMap()

	// Add file ignore
	im.AddFileIgnore("test.go")

	// Add range ignore (should be redundant due to file ignore)
	im.AddRangeIgnore(RangeIgnore{
		File:      "test.go",
		StartLine: 10,
		EndLine:   20,
	})

	// Add line ignore (should be redundant due to file ignore)
	im.Add(IgnoreDirective{
		File: "test.go",
		Line: 50,
		Kind: "all",
	})

	// All lines should be ignored due to file-level ignore
	testLines := []int{5, 10, 15, 20, 50, 51, 100}
	for _, line := range testLines {
		if !im.ShouldIgnore("test.go", line, "error") {
			t.Errorf("expected line %d to be ignored due to file ignore", line)
		}
	}
}

// TestParseIgnoreDirectives_IgnoreNextLargeN tests ignore-next with large N value
func TestParseIgnoreDirectives_IgnoreNextLargeN(t *testing.T) {
	src := `package test

// gobound:ignore-next 100
func test() {}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	found := false
	for _, d := range directives {
		if d.Kind == "next" && d.N == 100 {
			found = true
		}
	}
	if !found {
		t.Errorf("expected ignore-next 100 directive, got: %+v", directives)
	}
}

// TestParseIgnoreDirectives_RegularCommentsIgnored tests that non-gobound comments are ignored
func TestParseIgnoreDirectives_RegularCommentsIgnored(t *testing.T) {
	src := `package test

// This is a regular comment
// ignore this line
// gobound ignore (missing colon)
func test() {}
`
	directives, err := ParseIgnoreDirectives("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseIgnoreDirectives failed: %v", err)
	}

	if len(directives) != 0 {
		t.Errorf("expected no directives from regular comments, got: %+v", directives)
	}
}

// =============================================================================
// BUILD IGNORE MAP TESTS
// =============================================================================

// TestBuildIgnoreMap_FileIgnore tests BuildIgnoreMap with ignore-file directives
func TestBuildIgnoreMap_FileIgnore(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 1, Kind: "file"},
	}

	im := BuildIgnoreMap(directives)

	if !im.IsFileIgnored("test.go") {
		t.Errorf("expected test.go to be file-ignored")
	}
	if im.IsFileIgnored("other.go") {
		t.Errorf("expected other.go to not be file-ignored")
	}
}

// TestBuildIgnoreMap_IgnoreNext tests BuildIgnoreMap with ignore-next directives
func TestBuildIgnoreMap_IgnoreNext(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 10, Kind: "next", N: 3},
	}

	im := BuildIgnoreMap(directives)

	// Lines 11, 12, 13 should be in ignored range (10+1 to 10+3)
	tests := []struct {
		line     int
		expected bool
	}{
		{10, false}, // directive line itself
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

// TestBuildIgnoreMap_IgnoreBlock tests BuildIgnoreMap with ignore-block directives
func TestBuildIgnoreMap_IgnoreBlock(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 5, Kind: "block-start"},
		{File: "test.go", Line: 10, Kind: "block-end"},
	}

	im := BuildIgnoreMap(directives)

	// Lines 5-10 should be in ignored range
	tests := []struct {
		line     int
		expected bool
	}{
		{4, false},  // before block
		{5, true},   // block start
		{7, true},   // inside block
		{10, true},  // block end
		{11, false}, // after block
	}

	for _, tt := range tests {
		result := im.IsLineInIgnoredRange("test.go", tt.line)
		if result != tt.expected {
			t.Errorf("line %d: expected %v, got %v", tt.line, tt.expected, result)
		}
	}
}

// TestBuildIgnoreMap_NestedBlocks tests BuildIgnoreMap with nested blocks
func TestBuildIgnoreMap_NestedBlocks(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 5, Kind: "block-start"},  // outer start
		{File: "test.go", Line: 10, Kind: "block-start"}, // inner start
		{File: "test.go", Line: 15, Kind: "block-end"},   // inner end
		{File: "test.go", Line: 20, Kind: "block-end"},   // outer end
	}

	im := BuildIgnoreMap(directives)

	// Should have two ranges: outer (5-20) and inner (10-15)
	// All lines 5-20 should be covered
	tests := []struct {
		line     int
		expected bool
	}{
		{4, false},  // before outer
		{5, true},   // outer start
		{7, true},   // between outer start and inner start
		{10, true},  // inner start
		{12, true},  // inside inner
		{15, true},  // inner end
		{17, true},  // between inner end and outer end
		{20, true},  // outer end
		{21, false}, // after outer
	}

	for _, tt := range tests {
		result := im.IsLineInIgnoredRange("test.go", tt.line)
		if result != tt.expected {
			t.Errorf("line %d: expected %v, got %v", tt.line, tt.expected, result)
		}
	}
}

// TestBuildIgnoreMap_MixedDirectives tests BuildIgnoreMap with all directive types
func TestBuildIgnoreMap_MixedDirectives(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "ignored.go", Line: 1, Kind: "file"},
		{File: "test.go", Line: 5, Kind: "next", N: 2},
		{File: "test.go", Line: 10, Kind: "block-start"},
		{File: "test.go", Line: 15, Kind: "block-end"},
		{File: "test.go", Line: 20, Kind: "all"},
		{File: "test.go", Line: 25, Kind: "uncertain"},
	}

	im := BuildIgnoreMap(directives)

	// Check file ignore
	if !im.IsFileIgnored("ignored.go") {
		t.Errorf("expected ignored.go to be file-ignored")
	}

	// Check ignore-next range (lines 6, 7)
	if !im.IsLineInIgnoredRange("test.go", 6) {
		t.Errorf("expected line 6 to be in ignored range")
	}
	if !im.IsLineInIgnoredRange("test.go", 7) {
		t.Errorf("expected line 7 to be in ignored range")
	}
	if im.IsLineInIgnoredRange("test.go", 8) {
		t.Errorf("expected line 8 to not be in ignored range")
	}

	// Check block range (lines 10-15)
	if !im.IsLineInIgnoredRange("test.go", 12) {
		t.Errorf("expected line 12 to be in ignored range (block)")
	}

	// Check per-line ignores
	if dir, ok := im.GetIgnoreForLine("test.go", 21); !ok || dir.Kind != "all" {
		t.Errorf("expected per-line 'all' ignore for line 21, got: %+v, found: %v", dir, ok)
	}
	if dir, ok := im.GetIgnoreForLine("test.go", 26); !ok || dir.Kind != "uncertain" {
		t.Errorf("expected per-line 'uncertain' ignore for line 26, got: %+v, found: %v", dir, ok)
	}
}

// TestBuildIgnoreMap_UnclosedBlock tests BuildIgnoreMap gracefully handles unclosed blocks
func TestBuildIgnoreMap_UnclosedBlock(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 5, Kind: "block-start"},
		// No matching block-end
	}

	im := BuildIgnoreMap(directives)

	// Unclosed block should not create a range (graceful handling)
	if im.IsLineInIgnoredRange("test.go", 10) {
		t.Errorf("expected no range for unclosed block")
	}
}

// TestBuildIgnoreMap_UnmatchedBlockEnd tests BuildIgnoreMap handles block-end without start
func TestBuildIgnoreMap_UnmatchedBlockEnd(t *testing.T) {
	directives := []IgnoreDirective{
		{File: "test.go", Line: 10, Kind: "block-end"},
		// No matching block-start
	}

	im := BuildIgnoreMap(directives)

	// Unmatched block-end should not create a range
	if im.IsLineInIgnoredRange("test.go", 5) {
		t.Errorf("expected no range for unmatched block-end")
	}
}

// TestParseAndBuildIgnoreMap tests the convenience function
func TestParseAndBuildIgnoreMap(t *testing.T) {
	src := `// gobound:ignore-file
package test

// requires: x > 0
func needsPositive(x int) {}
`
	im, err := ParseAndBuildIgnoreMap("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseAndBuildIgnoreMap failed: %v", err)
	}

	if !im.IsFileIgnored("test.go") {
		t.Errorf("expected test.go to be file-ignored via ParseAndBuildIgnoreMap")
	}
}

// TestParseAndBuildIgnoreMap_WithIgnoreNext tests the convenience function with ignore-next
func TestParseAndBuildIgnoreMap_WithIgnoreNext(t *testing.T) {
	src := `package test

// gobound:ignore-next 2
func test1() {}
func test2() {}
func test3() {}
`
	im, err := ParseAndBuildIgnoreMap("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseAndBuildIgnoreMap failed: %v", err)
	}

	// ignore-next 2 on line 3 means lines 4 and 5 are ignored
	if !im.IsLineInIgnoredRange("test.go", 4) {
		t.Errorf("expected line 4 to be in ignored range")
	}
	if !im.IsLineInIgnoredRange("test.go", 5) {
		t.Errorf("expected line 5 to be in ignored range")
	}
	if im.IsLineInIgnoredRange("test.go", 6) {
		t.Errorf("expected line 6 to not be in ignored range")
	}
}

// TestParseAndBuildIgnoreMap_WithIgnoreBlock tests the convenience function with ignore-block
func TestParseAndBuildIgnoreMap_WithIgnoreBlock(t *testing.T) {
	src := `package test

// gobound:ignore-block start
func test1() {}
func test2() {}
// gobound:ignore-block end
func test3() {}
`
	im, err := ParseAndBuildIgnoreMap("test.go", []byte(src))
	if err != nil {
		t.Fatalf("ParseAndBuildIgnoreMap failed: %v", err)
	}

	// Block from line 3 to line 6
	if !im.IsLineInIgnoredRange("test.go", 3) {
		t.Errorf("expected line 3 (block start) to be in ignored range")
	}
	if !im.IsLineInIgnoredRange("test.go", 4) {
		t.Errorf("expected line 4 to be in ignored range")
	}
	if !im.IsLineInIgnoredRange("test.go", 5) {
		t.Errorf("expected line 5 to be in ignored range")
	}
	if !im.IsLineInIgnoredRange("test.go", 6) {
		t.Errorf("expected line 6 (block end) to be in ignored range")
	}
	if im.IsLineInIgnoredRange("test.go", 7) {
		t.Errorf("expected line 7 to not be in ignored range")
	}
}

// TestParseAndBuildIgnoreMap_InvalidSource tests error handling for invalid Go source
func TestParseAndBuildIgnoreMap_InvalidSource(t *testing.T) {
	src := `not valid go code {{{}}}}`

	im, err := ParseAndBuildIgnoreMap("test.go", []byte(src))
	if err == nil {
		t.Errorf("expected error for invalid Go source")
	}
	// Should still return a valid (empty) IgnoreMap
	if im == nil {
		t.Errorf("expected non-nil IgnoreMap even on error")
	}
}
