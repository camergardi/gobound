package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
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

// =============================================================================
// EDGE CASE TESTS
// =============================================================================

// TestParseEdgeCase_EmptySource tests parsing empty source
func TestParseEdgeCase_EmptySource(t *testing.T) {
	t.Run("empty source returns error", func(t *testing.T) {
		_, err := Parse("test.go", []byte(""))
		if err == nil {
			t.Error("expected error for empty source")
		}
	})

	t.Run("nil source returns error", func(t *testing.T) {
		// gobound:ignore all - intentionally testing nil handling
		_, err := Parse("test.go", nil)
		if err == nil {
			t.Error("expected error for nil source")
		}
	})
}

// TestParseEdgeCase_NoConstraints tests parsing source with no constraints
func TestParseEdgeCase_NoConstraints(t *testing.T) {
	src := `package test

func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 0 {
		t.Errorf("expected 0 constraints for file with no constraint comments, got %d", len(cs.Constraints))
	}
}

// TestParseEdgeCase_MalformedConstraints tests parsing malformed constraint syntax
// NOTE: The parser currently accepts some malformed constraints and stores
// them with incomplete fields. This is documented behavior - the solver
// will handle these gracefully by skipping constraints it can't process.
func TestParseEdgeCase_MalformedConstraints(t *testing.T) {
	tests := []struct {
		name        string
		src         string
		expectParse bool // whether the file should parse (not whether constraints are valid)
	}{
		{
			name: "missing operator - parsed but incomplete",
			src: `package test
// requires: x 0
func foo(x int) {}
`,
			expectParse: true, // File parses, constraint is incomplete
		},
		{
			name: "missing value - parsed but incomplete",
			src: `package test
// requires: x >
func foo(x int) {}
`,
			expectParse: true, // File parses, constraint is incomplete
		},
		{
			name: "missing variable - parsed but incomplete",
			src: `package test
// requires: > 0
func foo(x int) {}
`,
			expectParse: true, // File parses, constraint is incomplete
		},
		{
			name: "empty constraint",
			src: `package test
// requires:
func foo(x int) {}
`,
			expectParse: true, // File parses, empty constraint ignored
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, err := Parse("test.go", []byte(tt.src))
			if tt.expectParse {
				if err != nil {
					t.Errorf("expected file to parse, got error: %v", err)
				}
			} else {
				if err == nil {
					t.Errorf("expected parse error for malformed input")
				}
			}
			_ = cs // Constraints may be incomplete but file parses
		})
	}
}

// TestParseEdgeCase_ValidOperators tests all valid operators are parsed
func TestParseEdgeCase_ValidOperators(t *testing.T) {
	operators := []string{">", "<", ">=", "<=", "==", "!="}

	for _, op := range operators {
		t.Run("operator_"+op, func(t *testing.T) {
			src := `package test
// requires: x ` + op + ` 0
func foo(x int) {}
`
			cs, err := Parse("test.go", []byte(src))
			if err != nil {
				t.Fatalf("Parse failed for operator %s: %v", op, err)
			}
			if len(cs.Constraints) != 1 {
				t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
			}
			if cs.Constraints[0].Operator != op {
				t.Errorf("expected operator %s, got %s", op, cs.Constraints[0].Operator)
			}
		})
	}
}

// TestParseEdgeCase_NilConstraint tests nil constraint value
func TestParseEdgeCase_NilConstraint(t *testing.T) {
	src := `package test

// requires: ptr != nil
func foo(ptr *int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Variable != "ptr" {
		t.Errorf("expected variable 'ptr', got %q", c.Variable)
	}
	if c.Operator != "!=" {
		t.Errorf("expected operator '!=', got %q", c.Operator)
	}
	if c.Value != "nil" {
		t.Errorf("expected value 'nil', got %q", c.Value)
	}
}

// TestParseEdgeCase_StringConstraint tests string constraint value
func TestParseEdgeCase_StringConstraint(t *testing.T) {
	src := `package test

// requires: name != ""
func foo(name string) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Variable != "name" {
		t.Errorf("expected variable 'name', got %q", c.Variable)
	}
	if c.Value != `""` {
		t.Errorf("expected value '\"\"', got %q", c.Value)
	}
}

// TestParseEdgeCase_NegativeNumber tests negative number constraint value
func TestParseEdgeCase_NegativeNumber(t *testing.T) {
	src := `package test

// requires: x > -10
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
	if c.Value != "-10" {
		t.Errorf("expected value '-10', got %q", c.Value)
	}
}

// TestParseEdgeCase_FloatConstraint tests float constraint value
func TestParseEdgeCase_FloatConstraint(t *testing.T) {
	src := `package test

// requires: x > 3.14
func foo(x float64) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Value != "3.14" {
		t.Errorf("expected value '3.14', got %q", c.Value)
	}
}

// TestParseEdgeCase_LenConstraint tests len() function in constraint
func TestParseEdgeCase_LenConstraint(t *testing.T) {
	src := `package test

// requires: len(s) > 0
func foo(s string) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	c := cs.Constraints[0]
	if c.Variable != "len(s)" {
		t.Errorf("expected variable 'len(s)', got %q", c.Variable)
	}
}

// TestParseEdgeCase_MultipleKinds tests different constraint kinds
func TestParseEdgeCase_MultipleKinds(t *testing.T) {
	src := `package test

// requires: x > 0
// returns: result > 0
func foo(x int) int {
	// assumes: x < 100
	return x
}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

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

// TestParseEdgeCase_OrConstraint tests OR constraint
func TestParseEdgeCase_OrConstraint(t *testing.T) {
	src := `package test

// requires: x == 0 || x > 10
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
	if c.Logic != "||" {
		t.Errorf("expected logic '||', got %q", c.Logic)
	}
	if len(c.Children) != 2 {
		t.Errorf("expected 2 children, got %d", len(c.Children))
	}
}

// TestParseEdgeCase_WhitespaceVariations tests various whitespace patterns
func TestParseEdgeCase_WhitespaceVariations(t *testing.T) {
	tests := []struct {
		name string
		src  string
	}{
		{
			name: "extra spaces",
			src: `package test
// requires:   x   >   0
func foo(x int) {}
`,
		},
		{
			name: "tabs",
			src: `package test
// requires:	x	>	0
func foo(x int) {}
`,
		},
		{
			name: "no space after colon",
			src: `package test
// requires:x > 0
func foo(x int) {}
`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cs, err := Parse("test.go", []byte(tt.src))
			if err != nil {
				t.Fatalf("Parse failed: %v", err)
			}
			if len(cs.Constraints) != 1 {
				t.Errorf("expected 1 constraint, got %d", len(cs.Constraints))
			}
		})
	}
}

// TestParseEdgeCase_BlockComments tests block comment style constraints
func TestParseEdgeCase_BlockComments(t *testing.T) {
	src := `package test

/* requires: x > 0 */
func foo(x int) {}
`
	cs, err := Parse("test.go", []byte(src))
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if len(cs.Constraints) != 1 {
		t.Errorf("expected 1 constraint from block comment, got %d", len(cs.Constraints))
	}
}

// =============================================================================
// CONDITIONAL RETURN CONSTRAINT TESTS (Task 1.3)
// =============================================================================

// TestParseConditionalReturn tests parsing conditional return constraints.
// Syntax: "returns: x != nil (when err == nil)"
func TestParseConditionalReturn(t *testing.T) {
	t.Run("basic conditional return - nil when no error", func(t *testing.T) {
		src := `package test

// returns: cs != nil (when err == nil)
func Parse(filename string, src []byte) (*ConstraintSet, error) {
	return nil, nil
}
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
		// Raw should contain the full original text
		if c.Raw != "cs != nil (when err == nil)" {
			t.Errorf("expected raw 'cs != nil (when err == nil)', got %q", c.Raw)
		}
		// Main constraint should be parsed
		if c.Variable != "cs" {
			t.Errorf("expected variable 'cs', got %q", c.Variable)
		}
		if c.Operator != "!=" {
			t.Errorf("expected operator '!=', got %q", c.Operator)
		}
		if c.Value != "nil" {
			t.Errorf("expected value 'nil', got %q", c.Value)
		}
		// Condition should be populated
		if c.Condition == nil {
			t.Fatal("expected Condition to be populated, got nil")
		}
		if c.Condition.Variable != "err" {
			t.Errorf("expected condition variable 'err', got %q", c.Condition.Variable)
		}
		if c.Condition.Operator != "==" {
			t.Errorf("expected condition operator '==', got %q", c.Condition.Operator)
		}
		if c.Condition.Value != "nil" {
			t.Errorf("expected condition value 'nil', got %q", c.Condition.Value)
		}
	})

	t.Run("conditional return with boolean condition", func(t *testing.T) {
		src := `package test

// returns: result > 0 (when ok == true)
func GetValue() (int, bool) {
	return 0, false
}
`
		cs, err := Parse("test.go", []byte(src))
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if len(cs.Constraints) != 1 {
			t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
		}

		c := cs.Constraints[0]
		if c.Variable != "result" {
			t.Errorf("expected variable 'result', got %q", c.Variable)
		}
		if c.Operator != ">" {
			t.Errorf("expected operator '>', got %q", c.Operator)
		}
		if c.Value != "0" {
			t.Errorf("expected value '0', got %q", c.Value)
		}
		if c.Condition == nil {
			t.Fatal("expected Condition to be populated, got nil")
		}
		if c.Condition.Variable != "ok" {
			t.Errorf("expected condition variable 'ok', got %q", c.Condition.Variable)
		}
		if c.Condition.Operator != "==" {
			t.Errorf("expected condition operator '==', got %q", c.Condition.Operator)
		}
		if c.Condition.Value != "true" {
			t.Errorf("expected condition value 'true', got %q", c.Condition.Value)
		}
	})

	t.Run("unconditional return - backward compatibility", func(t *testing.T) {
		src := `package test

// returns: x != nil
func NewFoo() *Foo {
	return &Foo{}
}
`
		cs, err := Parse("test.go", []byte(src))
		if err != nil {
			t.Fatalf("Parse failed: %v", err)
		}

		if len(cs.Constraints) != 1 {
			t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
		}

		c := cs.Constraints[0]
		if c.Variable != "x" {
			t.Errorf("expected variable 'x', got %q", c.Variable)
		}
		if c.Operator != "!=" {
			t.Errorf("expected operator '!=', got %q", c.Operator)
		}
		if c.Value != "nil" {
			t.Errorf("expected value 'nil', got %q", c.Value)
		}
		// Condition should be nil for unconditional constraints
		if c.Condition != nil {
			t.Errorf("expected Condition to be nil for unconditional constraint, got %+v", c.Condition)
		}
	})

	t.Run("conditional requires constraint", func(t *testing.T) {
		src := `package test

// requires: data != nil (when format == "json")
func Process(data []byte, format string) {}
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
		if c.Variable != "data" {
			t.Errorf("expected variable 'data', got %q", c.Variable)
		}
		if c.Condition == nil {
			t.Fatal("expected Condition to be populated, got nil")
		}
		if c.Condition.Variable != "format" {
			t.Errorf("expected condition variable 'format', got %q", c.Condition.Variable)
		}
		if c.Condition.Value != `"json"` {
			t.Errorf("expected condition value '\"json\"', got %q", c.Condition.Value)
		}
	})

	t.Run("conditional with whitespace variations", func(t *testing.T) {
		tests := []struct {
			name       string
			constraint string
			wantVar    string
			wantCondVar string
		}{
			{
				name:        "no space before when",
				constraint:  "x != nil(when err == nil)",
				wantVar:     "x",
				wantCondVar: "err",
			},
			{
				name:        "extra spaces",
				constraint:  "x != nil  (when  err == nil)",
				wantVar:     "x",
				wantCondVar: "err",
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				src := `package test

// returns: ` + tt.constraint + `
func foo() (*int, error) { return nil, nil }
`
				cs, err := Parse("test.go", []byte(src))
				if err != nil {
					t.Fatalf("Parse failed: %v", err)
				}

				if len(cs.Constraints) != 1 {
					t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
				}

				c := cs.Constraints[0]
				if c.Variable != tt.wantVar {
					t.Errorf("expected variable %q, got %q", tt.wantVar, c.Variable)
				}
				if c.Condition == nil {
					t.Fatal("expected Condition to be populated, got nil")
				}
				if c.Condition.Variable != tt.wantCondVar {
					t.Errorf("expected condition variable %q, got %q", tt.wantCondVar, c.Condition.Variable)
				}
			})
		}
	})
}

// =============================================================================
// ParseFile AND ParseFiles TESTS
// =============================================================================

// TestParseFile tests parsing from pre-parsed AST.
func TestParseFile(t *testing.T) {
	src := `package test

// requires: x > 0
func foo(x int) {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "test.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile failed: %v", err)
	}

	cs, err := ParseFile(fset, file)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if cs == nil {
		t.Fatal("expected non-nil ConstraintSet")
	}

	if len(cs.Constraints) != 1 {
		t.Fatalf("expected 1 constraint, got %d", len(cs.Constraints))
	}

	if cs.Constraints[0].Kind != "requires" {
		t.Errorf("expected kind 'requires', got %q", cs.Constraints[0].Kind)
	}
}

// TestParseFiles tests parsing multiple files from pre-parsed AST.
func TestParseFiles(t *testing.T) {
	src1 := `package test

// requires: x > 0
func foo(x int) {}
`
	src2 := `package test

// requires: y != nil
func bar(y *int) {}
`
	fset := token.NewFileSet()
	file1, err := parser.ParseFile(fset, "test1.go", src1, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile failed for file1: %v", err)
	}
	file2, err := parser.ParseFile(fset, "test2.go", src2, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile failed for file2: %v", err)
	}

	results, err := ParseFiles(fset, []*ast.File{file1, file2})
	if err != nil {
		t.Fatalf("ParseFiles failed: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 ConstraintSets, got %d", len(results))
	}

	// Check first file
	if len(results[0].Constraints) != 1 {
		t.Errorf("expected 1 constraint in file1, got %d", len(results[0].Constraints))
	}

	// Check second file
	if len(results[1].Constraints) != 1 {
		t.Errorf("expected 1 constraint in file2, got %d", len(results[1].Constraints))
	}
}

// TestParseFile_PreservesFilename tests that ParseFile extracts filename from FileSet.
func TestParseFile_PreservesFilename(t *testing.T) {
	src := `package test
func foo() {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "mydir/myfile.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile failed: %v", err)
	}

	cs, err := ParseFile(fset, file)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if cs.File != "mydir/myfile.go" {
		t.Errorf("expected file 'mydir/myfile.go', got %q", cs.File)
	}
}

// TestParseFile_ExtractsPackageName tests that ParseFile extracts package name.
func TestParseFile_ExtractsPackageName(t *testing.T) {
	src := `package mypackage
func foo() {}
`
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "test.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parser.ParseFile failed: %v", err)
	}

	cs, err := ParseFile(fset, file)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if cs.Package != "mypackage" {
		t.Errorf("expected package 'mypackage', got %q", cs.Package)
	}
}

// =============================================================================
// CONDITIONAL RETURN CONSTRAINT TESTS (Task 1.3)
// =============================================================================

// TestParseExpression_Conditional tests the ParseExpression function directly for conditionals.
func TestParseExpression_Conditional(t *testing.T) {
	t.Run("parse conditional expression directly", func(t *testing.T) {
		c, err := ParseExpression("x != nil (when err == nil)")
		if err != nil {
			t.Fatalf("ParseExpression failed: %v", err)
		}

		if c.Variable != "x" {
			t.Errorf("expected variable 'x', got %q", c.Variable)
		}
		if c.Operator != "!=" {
			t.Errorf("expected operator '!=', got %q", c.Operator)
		}
		if c.Value != "nil" {
			t.Errorf("expected value 'nil', got %q", c.Value)
		}
		if c.Condition == nil {
			t.Fatal("expected Condition to be populated, got nil")
		}
		if c.Condition.Variable != "err" {
			t.Errorf("expected condition variable 'err', got %q", c.Condition.Variable)
		}
	})

	t.Run("parse simple expression without condition", func(t *testing.T) {
		c, err := ParseExpression("x > 0")
		if err != nil {
			t.Fatalf("ParseExpression failed: %v", err)
		}

		if c.Variable != "x" {
			t.Errorf("expected variable 'x', got %q", c.Variable)
		}
		if c.Condition != nil {
			t.Errorf("expected Condition to be nil, got %+v", c.Condition)
		}
	})

	t.Run("compound expression does not support condition", func(t *testing.T) {
		// Compound expressions with (when ...) are not supported initially
		// The (when ...) should not be parsed from compound expressions
		c, err := ParseExpression("x > 0 && x < 100")
		if err != nil {
			t.Fatalf("ParseExpression failed: %v", err)
		}

		if c.Logic != "&&" {
			t.Errorf("expected logic '&&', got %q", c.Logic)
		}
		if c.Condition != nil {
			t.Errorf("expected Condition to be nil for compound, got %+v", c.Condition)
		}
	})
}
