package parser

import (
	"testing"
)

// TestParseSingleRequires tests parsing a single requires constraint.
func TestParseSingleRequires(t *testing.T) {
	src := `package test

// requires: x > 0
func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Kind != "requires" {
		t.Errorf("expected kind 'requires', got %q", c.Kind)
	}
	if c.Raw != "x > 0" {
		t.Errorf("expected raw 'x > 0', got %q", c.Raw)
	}
	if c.Variable != "x" {
		t.Errorf("expected variable 'x', got %q", c.Variable)
	}
	if c.Operator != ">" {
		t.Errorf("expected operator '>', got %q", c.Operator)
	}
	if c.Value != "0" {
		t.Errorf("expected value '0', got %q", c.Value)
	}
}

// TestParseMultipleRequires tests parsing multiple requires constraints on one function.
func TestParseMultipleRequires(t *testing.T) {
	src := `package test

// requires: x > 0
// requires: name != ""
func foo(x int, name string) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 2 {
		t.Fatalf("expected 2 constraints, got %d", len(cs.Constraints))
	}

	// First constraint
	if cs.Constraints[0].Raw != "x > 0" {
		t.Errorf("expected first raw 'x > 0', got %q", cs.Constraints[0].Raw)
	}

	// Second constraint
	if cs.Constraints[1].Raw != `name != ""` {
		t.Errorf("expected second raw 'name != \"\"', got %q", cs.Constraints[1].Raw)
	}
}

// TestParseReturns tests parsing a returns constraint.
func TestParseReturns(t *testing.T) {
	src := `package test

// returns: result >= 0
func abs(x int) int { return x }
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Kind != "returns" {
		t.Errorf("expected kind 'returns', got %q", c.Kind)
	}
	if c.Raw != "result >= 0" {
		t.Errorf("expected raw 'result >= 0', got %q", c.Raw)
	}
}

// TestParseAssumes tests parsing assumes constraint inside function body.
func TestParseAssumes(t *testing.T) {
	src := `package test

func foo() {
	val := getVal()
	// assumes: val != nil
	val.Method()
}

func getVal() *int { return nil }
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Kind != "assumes" {
		t.Errorf("expected kind 'assumes', got %q", c.Kind)
	}
	if c.Raw != "val != nil" {
		t.Errorf("expected raw 'val != nil', got %q", c.Raw)
	}
}

// TestParseMixedConstraints tests parsing mixed constraints on one function.
func TestParseMixedConstraints(t *testing.T) {
	src := `package test

// requires: x > 0
// returns: result != nil
func foo(x int) *int {
	// assumes: x < 100
	return nil
}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 3 {
		t.Fatalf("expected 3 constraints, got %d", len(cs.Constraints))
	}

	// Check kinds
	kinds := make(map[string]int)
	for _, c := range cs.Constraints {
		kinds[c.Kind]++
	}
	if kinds["requires"] != 1 {
		t.Errorf("expected 1 requires, got %d", kinds["requires"])
	}
	if kinds["returns"] != 1 {
		t.Errorf("expected 1 returns, got %d", kinds["returns"])
	}
	if kinds["assumes"] != 1 {
		t.Errorf("expected 1 assumes, got %d", kinds["assumes"])
	}
}

// TestParseNoConstraints tests that functions without constraints return empty.
func TestParseNoConstraints(t *testing.T) {
	src := `package test

// This is just a regular comment
func foo(x int) int {
	// Another regular comment
	return x
}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 0 {
		t.Errorf("expected 0 constraints, got %d", len(cs.Constraints))
	}
}

// TestParseRegularCommentsIgnored tests that regular comments are ignored.
func TestParseRegularCommentsIgnored(t *testing.T) {
	src := `package test

// This function does something
// It has multiple comment lines
// None of which are constraints
func foo() {}

func bar() {
	// Some internal comment
	x := 1
	_ = x
}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 0 {
		t.Errorf("expected 0 constraints, got %d", len(cs.Constraints))
	}
}

// TestParseCorrectLineNumbers tests that line numbers are correctly associated.
func TestParseCorrectLineNumbers(t *testing.T) {
	src := `package test

// requires: x > 0
func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	// The comment is on line 3
	if cs.Constraints[0].Line != 3 {
		t.Errorf("expected line 3, got %d", cs.Constraints[0].Line)
	}
}

// TestParsePackageName tests that package name is correctly extracted.
func TestParsePackageName(t *testing.T) {
	src := `package mypackage

func foo() {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if cs.Package != "mypackage" {
		t.Errorf("expected package 'mypackage', got %q", cs.Package)
	}
}

// TestParseFileName tests that file name is correctly stored.
func TestParseFileName(t *testing.T) {
	src := `package test

func foo() {}
`
	cs, err := Parse("example/test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if cs.File != "example/test.go" {
		t.Errorf("expected file 'example/test.go', got %q", cs.File)
	}
}

// TestParseInvalidGoSyntax tests that invalid Go syntax returns an error.
func TestParseInvalidGoSyntax(t *testing.T) {
	src := `package test

func foo( {  // Invalid syntax
`
	_, err := Parse("test.go", []byte(src))
	if err == nil {
		t.Error("expected error for invalid Go syntax, got nil")
	}
}

// TestParseBlockComment tests parsing constraints in block comments.
func TestParseBlockComment(t *testing.T) {
	src := `package test

/* requires: x > 0 */
func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Raw != "x > 0" {
		t.Errorf("expected raw 'x > 0', got %q", c.Raw)
	}
}

// TestParseCompoundConstraint tests parsing compound constraints.
func TestParseCompoundConstraint(t *testing.T) {
	src := `package test

// requires: x > 0 && x < 100
func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Logic != "&&" {
		t.Errorf("expected logic '&&', got %q", c.Logic)
	}
	if len(c.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(c.Children))
	}
	if c.Children[0].Variable != "x" || c.Children[0].Operator != ">" {
		t.Errorf("first child incorrect: %+v", c.Children[0])
	}
	if c.Children[1].Variable != "x" || c.Children[1].Operator != "<" {
		t.Errorf("second child incorrect: %+v", c.Children[1])
	}
}
