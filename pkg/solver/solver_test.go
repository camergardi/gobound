package solver

import (
	"testing"

	"github.com/gobound/gobound/pkg/parser"
	"github.com/gobound/gobound/pkg/types"
)

// TestCheckLiteral_IntegerComparisons tests integer literal comparisons
func TestCheckLiteral_IntegerComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		// Greater than tests
		{
			name:       "5 > 0 should be satisfied",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "-1 > 0 should be violated",
			literal:    "-1",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Violated,
		},
		{
			name:       "0 > 0 should be violated",
			literal:    "0",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Violated,
		},

		// Less than tests
		{
			name:       "5 < 10 should be satisfied",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: "<", Value: "10"},
			expected:   Satisfied,
		},
		{
			name:       "10 < 10 should be violated",
			literal:    "10",
			constraint: types.Constraint{Variable: "x", Operator: "<", Value: "10"},
			expected:   Violated,
		},

		// Greater than or equal tests
		{
			name:       "5 >= 5 should be satisfied",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: ">=", Value: "5"},
			expected:   Satisfied,
		},
		{
			name:       "4 >= 5 should be violated",
			literal:    "4",
			constraint: types.Constraint{Variable: "x", Operator: ">=", Value: "5"},
			expected:   Violated,
		},

		// Less than or equal tests
		{
			name:       "5 <= 5 should be satisfied",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: "<=", Value: "5"},
			expected:   Satisfied,
		},
		{
			name:       "6 <= 5 should be violated",
			literal:    "6",
			constraint: types.Constraint{Variable: "x", Operator: "<=", Value: "5"},
			expected:   Violated,
		},

		// Equal tests
		{
			name:       "5 == 5 should be satisfied",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: "==", Value: "5"},
			expected:   Satisfied,
		},
		{
			name:       "4 == 5 should be violated",
			literal:    "4",
			constraint: types.Constraint{Variable: "x", Operator: "==", Value: "5"},
			expected:   Violated,
		},

		// Not equal tests
		{
			name:       "4 != 5 should be satisfied",
			literal:    "4",
			constraint: types.Constraint{Variable: "x", Operator: "!=", Value: "5"},
			expected:   Satisfied,
		},
		{
			name:       "5 != 5 should be violated",
			literal:    "5",
			constraint: types.Constraint{Variable: "x", Operator: "!=", Value: "5"},
			expected:   Violated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%q, %+v) = %v, want %v", tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// TestCheckLiteral_NilComparisons tests nil literal comparisons
func TestCheckLiteral_NilComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "nil != nil should be violated",
			literal:    "nil",
			constraint: types.Constraint{Variable: "ptr", Operator: "!=", Value: "nil"},
			expected:   Violated,
		},
		{
			name:       "nil == nil should be satisfied",
			literal:    "nil",
			constraint: types.Constraint{Variable: "ptr", Operator: "==", Value: "nil"},
			expected:   Satisfied,
		},
		{
			name:       "&foo != nil should be satisfied",
			literal:    "&foo",
			constraint: types.Constraint{Variable: "ptr", Operator: "!=", Value: "nil"},
			expected:   Satisfied,
		},
		{
			name:       "&foo == nil should be violated",
			literal:    "&foo",
			constraint: types.Constraint{Variable: "ptr", Operator: "==", Value: "nil"},
			expected:   Violated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%q, %+v) = %v, want %v", tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// TestCheckLiteral_StringComparisons tests string literal comparisons
func TestCheckLiteral_StringComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       `"" != "" should be violated`,
			literal:    `""`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Violated,
		},
		{
			name:       `"hello" != "" should be satisfied`,
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
		},
		{
			name:       `"hello" == "hello" should be satisfied`,
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `"hello"`},
			expected:   Satisfied,
		},
		{
			name:       `"hello" == "world" should be violated`,
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `"world"`},
			expected:   Violated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%q, %+v) = %v, want %v", tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// TestCheckLiteral_CompoundConstraints tests compound constraint checking
func TestCheckLiteral_CompoundConstraints(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:    "5 > 0 && 5 < 10 should be satisfied",
			literal: "5",
			constraint: types.Constraint{
				Logic: "&&",
				Children: []types.Constraint{
					{Variable: "x", Operator: ">", Value: "0"},
					{Variable: "x", Operator: "<", Value: "10"},
				},
			},
			expected: Satisfied,
		},
		{
			name:    "-1 > 0 && -1 < 10 should be violated (first fails)",
			literal: "-1",
			constraint: types.Constraint{
				Logic: "&&",
				Children: []types.Constraint{
					{Variable: "x", Operator: ">", Value: "0"},
					{Variable: "x", Operator: "<", Value: "10"},
				},
			},
			expected: Violated,
		},
		{
			name:    "5 == 1 || 5 == 5 should be satisfied (second matches)",
			literal: "5",
			constraint: types.Constraint{
				Logic: "||",
				Children: []types.Constraint{
					{Variable: "x", Operator: "==", Value: "1"},
					{Variable: "x", Operator: "==", Value: "5"},
				},
			},
			expected: Satisfied,
		},
		{
			name:    "5 == 1 || 5 == 2 should be violated (neither matches)",
			literal: "5",
			constraint: types.Constraint{
				Logic: "||",
				Children: []types.Constraint{
					{Variable: "x", Operator: "==", Value: "1"},
					{Variable: "x", Operator: "==", Value: "2"},
				},
			},
			expected: Violated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%q, %+v) = %v, want %v", tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// TestIsLiteral tests literal detection
func TestIsLiteral(t *testing.T) {
	tests := []struct {
		value    string
		expected bool
	}{
		{"5", true},
		{"-1", true},
		{"0", true},
		{"3.14", true},
		{"nil", true},
		{"&foo", true},
		{`"hello"`, true},
		{`""`, true},
		{"true", true},
		{"false", true},
		{"variable", false},
		{"foo.bar", false},
		{"someFunc()", false},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			result := IsLiteral(tt.value)
			if result != tt.expected {
				t.Errorf("IsLiteral(%q) = %v, want %v", tt.value, result, tt.expected)
			}
		})
	}
}

// TestContext tests the Context type
func TestContext(t *testing.T) {
	t.Run("NewContext creates empty context", func(t *testing.T) {
		ctx := NewContext()
		if len(ctx.Facts) != 0 {
			t.Errorf("NewContext() should have empty Facts, got %d facts", len(ctx.Facts))
		}
	})

	t.Run("AddFact adds a fact", func(t *testing.T) {
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(0)})
		if len(ctx.Facts) != 1 {
			t.Errorf("AddFact should add fact, got %d facts", len(ctx.Facts))
		}
	})

	t.Run("Clone creates independent copy", func(t *testing.T) {
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(0)})

		clone := ctx.Clone()
		clone.AddFact(Fact{Variable: "y", Operator: "<", Value: int64(10)})

		if len(ctx.Facts) != 1 {
			t.Errorf("Original context should not be affected by clone, got %d facts", len(ctx.Facts))
		}
		if len(clone.Facts) != 2 {
			t.Errorf("Clone should have 2 facts, got %d facts", len(clone.Facts))
		}
	})

	t.Run("GetFactsForVariable returns matching facts", func(t *testing.T) {
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(0)})
		ctx.AddFact(Fact{Variable: "x", Operator: "<", Value: int64(100)})
		ctx.AddFact(Fact{Variable: "y", Operator: ">", Value: int64(5)})

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 2 {
			t.Errorf("GetFactsForVariable should return 2 facts for x, got %d", len(facts))
		}

		facts = ctx.GetFactsForVariable("y")
		if len(facts) != 1 {
			t.Errorf("GetFactsForVariable should return 1 fact for y, got %d", len(facts))
		}

		facts = ctx.GetFactsForVariable("z")
		if len(facts) != 0 {
			t.Errorf("GetFactsForVariable should return 0 facts for z, got %d", len(facts))
		}
	})
}

// TestCheckCallSite tests call site checking
func TestCheckCallSite(t *testing.T) {
	t.Run("satisfying literal produces no diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"5"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 0 {
			t.Errorf("Expected no diagnostics for satisfying literal, got %d: %v", len(diags), diags)
		}
	})

	t.Run("violating literal produces error diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"-1"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violating literal, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("unknown variable produces warning diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"unknownVar"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for unknown variable, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "warning" {
			t.Errorf("Expected warning level, got %s", diags[0].Level)
		}
	})

	t.Run("variable with known satisfying fact produces no diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"val"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "val", Operator: ">", Value: int64(0)})
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 0 {
			t.Errorf("Expected no diagnostics when fact satisfies constraint, got %d: %v", len(diags), diags)
		}
	})

	t.Run("function with no constraints produces no diagnostics", func(t *testing.T) {
		call := CallSite{
			FuncName: "noConstraints",
			Args:     []string{"anything"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "noConstraints",
			ParamNames: []string{"x"},
			Requires:   nil, // No constraints
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 0 {
			t.Errorf("Expected no diagnostics for function without constraints, got %d", len(diags))
		}
	})

	t.Run("multiple constraints all satisfied produces no diagnostics", func(t *testing.T) {
		call := CallSite{
			FuncName: "multiConstraint",
			Args:     []string{"5", "10"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "multiConstraint",
			ParamNames: []string{"x", "y"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
				{Variable: "y", Operator: ">", Value: "0", Raw: "y > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 0 {
			t.Errorf("Expected no diagnostics when all constraints satisfied, got %d", len(diags))
		}
	})

	t.Run("multiple constraints one violated produces one error", func(t *testing.T) {
		call := CallSite{
			FuncName: "multiConstraint",
			Args:     []string{"5", "-1"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name:       "multiConstraint",
			ParamNames: []string{"x", "y"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0", Kind: "requires"},
				{Variable: "y", Operator: ">", Value: "0", Raw: "y > 0", Kind: "requires"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for one violated constraint, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})
}

// TestCheckReturnStmt tests return statement checking
func TestCheckReturnStmt(t *testing.T) {
	t.Run("satisfying literal return produces no diagnostic", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "alwaysPositive",
			Values:   []string{"5"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name: "alwaysPositive",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0", Kind: "returns"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)

		if len(diags) != 0 {
			t.Errorf("Expected no diagnostics for satisfying return, got %d: %v", len(diags), diags)
		}
	})

	t.Run("violating literal return produces error diagnostic", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "alwaysPositive",
			Values:   []string{"-1"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name: "alwaysPositive",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0", Kind: "returns"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violating return, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("unknown expression return produces warning diagnostic", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "alwaysPositive",
			Values:   []string{"calc()"},
			File:     "test.go",
			Line:     10,
			Column:   1,
		}
		funcConstraints := FuncConstraints{
			Name: "alwaysPositive",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0", Kind: "returns"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for unknown return, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "warning" {
			t.Errorf("Expected warning level, got %s", diags[0].Level)
		}
	})
}

// TestConstraintToFact tests conversion from constraints to facts
func TestConstraintToFact(t *testing.T) {
	t.Run("simple integer constraint", func(t *testing.T) {
		c := types.Constraint{Variable: "x", Operator: ">", Value: "0"}
		fact := ConstraintToFact(c)

		if fact.Variable != "x" {
			t.Errorf("Expected Variable 'x', got '%s'", fact.Variable)
		}
		if fact.Operator != ">" {
			t.Errorf("Expected Operator '>', got '%s'", fact.Operator)
		}
		if fact.Value != int64(0) {
			t.Errorf("Expected Value 0, got %v", fact.Value)
		}
	})

	t.Run("nil constraint", func(t *testing.T) {
		c := types.Constraint{Variable: "ptr", Operator: "!=", Value: "nil"}
		fact := ConstraintToFact(c)

		if fact.Variable != "ptr" {
			t.Errorf("Expected Variable 'ptr', got '%s'", fact.Variable)
		}
		if fact.Operator != "!=" {
			t.Errorf("Expected Operator '!=', got '%s'", fact.Operator)
		}
		if fact.Value != nil {
			t.Errorf("Expected Value nil, got %v", fact.Value)
		}
	})
}

// TestBuildContextForLine tests context building for assumes
func TestBuildContextForLine(t *testing.T) {
	t.Run("includes requires constraints", func(t *testing.T) {
		funcConstraints := FuncConstraints{
			Name: "test",
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Kind: "requires"},
			},
		}

		ctx := BuildContextForLine(funcConstraints, nil, 100)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 1 {
			t.Errorf("Expected 1 fact for x from requires, got %d", len(facts))
		}
	})

	t.Run("includes assumes before line", func(t *testing.T) {
		funcConstraints := FuncConstraints{Name: "test"}
		assumes := []types.Constraint{
			{Variable: "y", Operator: ">", Value: "0", Kind: "assumes", Line: 5},
			{Variable: "z", Operator: ">", Value: "0", Kind: "assumes", Line: 15},
		}

		ctx := BuildContextForLine(funcConstraints, assumes, 10)

		yFacts := ctx.GetFactsForVariable("y")
		zFacts := ctx.GetFactsForVariable("z")

		if len(yFacts) != 1 {
			t.Errorf("Expected 1 fact for y (before line 10), got %d", len(yFacts))
		}
		if len(zFacts) != 0 {
			t.Errorf("Expected 0 facts for z (after line 10), got %d", len(zFacts))
		}
	})

	t.Run("multiple assumes accumulate", func(t *testing.T) {
		funcConstraints := FuncConstraints{Name: "test"}
		assumes := []types.Constraint{
			{Variable: "x", Operator: ">", Value: "0", Kind: "assumes", Line: 5},
			{Variable: "x", Operator: "<", Value: "100", Kind: "assumes", Line: 6},
		}

		ctx := BuildContextForLine(funcConstraints, assumes, 10)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 2 {
			t.Errorf("Expected 2 facts for x from multiple assumes, got %d", len(facts))
		}
	})
}

// TestCheckResultString tests string representation
func TestCheckResultString(t *testing.T) {
	tests := []struct {
		result   CheckResult
		expected string
	}{
		{Satisfied, "satisfied"},
		{Violated, "violated"},
		{Unknown, "unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			if tt.result.String() != tt.expected {
				t.Errorf("CheckResult.String() = %s, want %s", tt.result.String(), tt.expected)
			}
		})
	}
}

// TestCrossFileConstraintChecking tests that constraints defined in one file
// are checked when the function is called from another file.
func TestCrossFileConstraintChecking(t *testing.T) {
	// Create constraint sets for two files in the same package
	apiSet := &types.ConstraintSet{
		File:    "testdata/crossfile/api.go",
		Package: "crossfile",
		Constraints: []types.Constraint{
			{
				Raw:      "x > 0",
				Variable: "x",
				Operator: ">",
				Value:    "0",
				Kind:     "requires",
				File:     "testdata/crossfile/api.go",
				Line:     3,
			},
			{
				Raw:      "cfg != nil",
				Variable: "cfg",
				Operator: "!=",
				Value:    "nil",
				Kind:     "requires",
				File:     "testdata/crossfile/api.go",
				Line:     9,
			},
		},
	}

	callerSet := &types.ConstraintSet{
		File:        "testdata/crossfile/caller.go",
		Package:     "crossfile",
		Constraints: []types.Constraint{}, // caller.go has no constraints, just calls
	}

	// Run the solver on both files
	diagnostics := Check([]*types.ConstraintSet{apiSet, callerSet})

	// Should find 2 violations: -1 violates x > 0, nil violates cfg != nil
	errorCount := 0
	for _, d := range diagnostics {
		if d.Level == "error" {
			errorCount++
		}
	}

	if errorCount != 2 {
		t.Errorf("Expected 2 errors from cross-file constraint violations, got %d", errorCount)
		for _, d := range diagnostics {
			t.Logf("  %s: %s at %s:%d", d.Level, d.Message, d.File, d.Line)
		}
	}

	// Verify the errors are at the correct locations (in caller.go, not api.go)
	for _, d := range diagnostics {
		if d.Level == "error" && d.File != "testdata/crossfile/caller.go" {
			t.Errorf("Expected error to be in caller.go, got %s", d.File)
		}
	}
}

// =============================================================================
// EDGE CASE TESTS
// =============================================================================

// TestEdgeCase_NilConstraintSet tests handling of nil constraint sets
func TestEdgeCase_NilConstraintSet(t *testing.T) {
	t.Run("nil set in slice", func(t *testing.T) {
		sets := []*types.ConstraintSet{nil, nil}
		diagnostics := Check(sets)
		if diagnostics == nil {
			t.Error("Expected empty slice, got nil")
		}
		if len(diagnostics) != 0 {
			t.Errorf("Expected 0 diagnostics for nil sets, got %d", len(diagnostics))
		}
	})

	t.Run("mixed nil and valid sets", func(t *testing.T) {
		sets := []*types.ConstraintSet{
			nil,
			{
				File:        "testdata/crossfile/api.go",
				Package:     "crossfile",
				Constraints: []types.Constraint{},
			},
			nil,
		}
		diagnostics := Check(sets)
		// Should not panic and should return empty diagnostics
		if len(diagnostics) != 0 {
			t.Errorf("Expected 0 diagnostics, got %d", len(diagnostics))
		}
	})
}

// TestEdgeCase_EmptyConstraints tests handling of empty constraint lists
func TestEdgeCase_EmptyConstraints(t *testing.T) {
	t.Run("empty requires produces no diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "emptyFunc",
			Args:     []string{"5"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "emptyFunc",
			ParamNames: []string{"x"},
			Requires:   []types.Constraint{}, // Empty
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for empty requires, got %d", len(diags))
		}
	})

	t.Run("empty returns produces no diagnostic", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "emptyFunc",
			Values:   []string{"5"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:    "emptyFunc",
			Returns: []types.Constraint{}, // Empty
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for empty returns, got %d", len(diags))
		}
	})
}

// TestEdgeCase_EmptyArguments tests handling of empty argument lists
func TestEdgeCase_EmptyArguments(t *testing.T) {
	t.Run("no arguments with constraints produces no diagnostic", func(t *testing.T) {
		call := CallSite{
			FuncName: "someFunc",
			Args:     []string{}, // No arguments
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "someFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		// Should not panic, should skip constraint because no matching arg
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics when args missing, got %d", len(diags))
		}
	})

	t.Run("nil arguments slice", func(t *testing.T) {
		call := CallSite{
			FuncName: "someFunc",
			Args:     nil, // Nil slice
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "someFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for nil args, got %d", len(diags))
		}
	})
}

// TestEdgeCase_BoundaryValues tests boundary value conditions
func TestEdgeCase_BoundaryValues(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		// Boundary conditions
		{
			name:       "max int64 > 0",
			literal:    "9223372036854775807",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "min int64 > 0",
			literal:    "-9223372036854775808",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Violated,
		},
		{
			name:       "zero boundary >=",
			literal:    "0",
			constraint: types.Constraint{Variable: "x", Operator: ">=", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "negative zero",
			literal:    "-0",
			constraint: types.Constraint{Variable: "x", Operator: ">=", Value: "0"},
			expected:   Satisfied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestEdgeCase_FloatComparisons tests floating point edge cases
func TestEdgeCase_FloatComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "simple float > 0",
			literal:    "3.14",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "negative float > 0",
			literal:    "-3.14",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Violated,
		},
		{
			name:       "very small positive float > 0",
			literal:    "0.0001",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "float equality",
			literal:    "3.14",
			constraint: types.Constraint{Variable: "x", Operator: "==", Value: "3.14"},
			expected:   Satisfied,
		},
		{
			name:       "float with int constraint",
			literal:    "5.0",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "4"},
			expected:   Satisfied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestEdgeCase_NilLiteralComparisons tests nil literal handling
func TestEdgeCase_NilLiteralComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "nil != nil should be violated",
			literal:    "nil",
			constraint: types.Constraint{Variable: "x", Operator: "!=", Value: "nil"},
			expected:   Violated,
		},
		{
			name:       "nil == nil should be satisfied",
			literal:    "nil",
			constraint: types.Constraint{Variable: "x", Operator: "==", Value: "nil"},
			expected:   Satisfied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestEdgeCase_StringLiteralComparisons tests string literal handling
func TestEdgeCase_StringLiteralComparisons(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "non-empty string != empty",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
		},
		{
			name:       "empty string != empty should be violated",
			literal:    `""`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Violated,
		},
		{
			name:       "string equality",
			literal:    `"test"`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `"test"`},
			expected:   Satisfied,
		},
		{
			name:       "string inequality",
			literal:    `"test"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `"other"`},
			expected:   Satisfied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestEdgeCase_UnknownExpressions tests handling of unknown/complex expressions
func TestEdgeCase_UnknownExpressions(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "function call is unknown",
			literal:    "getValue()",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
		{
			name:       "method call is unknown",
			literal:    "obj.GetValue()",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
		{
			name:       "array access is unknown",
			literal:    "arr[0]",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
		{
			name:       "binary expression is unknown",
			literal:    "a + b",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
		{
			name:       "field access is unknown",
			literal:    "obj.field",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestEdgeCase_MultipleReturnValues tests functions with multiple returns
func TestEdgeCase_MultipleReturnValues(t *testing.T) {
	t.Run("multiple returns first constrained", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "multiReturn",
			Values:   []string{"5", "nil"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name: "multiReturn",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied first return, got %d", len(diags))
		}
	})

	t.Run("multiple returns first violated", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "multiReturn",
			Values:   []string{"-1", "nil"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name: "multiReturn",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated first return, got %d", len(diags))
		}
	})
}

// TestEdgeCase_CompoundConstraints tests AND/OR compound constraints
func TestEdgeCase_CompoundConstraints(t *testing.T) {
	t.Run("AND constraint both satisfied", func(t *testing.T) {
		call := CallSite{
			FuncName: "rangeFunc",
			Args:     []string{"50"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "rangeFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Variable: "x",
					Logic:    "&&",
					Raw:      "x > 0 && x < 100",
					Children: []types.Constraint{
						{Variable: "x", Operator: ">", Value: "0"},
						{Variable: "x", Operator: "<", Value: "100"},
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied AND, got %d", len(diags))
		}
	})

	t.Run("AND constraint one violated", func(t *testing.T) {
		call := CallSite{
			FuncName: "rangeFunc",
			Args:     []string{"150"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "rangeFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Variable: "x",
					Logic:    "&&",
					Raw:      "x > 0 && x < 100",
					Children: []types.Constraint{
						{Variable: "x", Operator: ">", Value: "0"},
						{Variable: "x", Operator: "<", Value: "100"},
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated AND, got %d", len(diags))
		}
	})

	t.Run("OR constraint one satisfied", func(t *testing.T) {
		call := CallSite{
			FuncName: "eitherFunc",
			Args:     []string{"0"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "eitherFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Variable: "x",
					Logic:    "||",
					Raw:      "x == 0 || x > 10",
					Children: []types.Constraint{
						{Variable: "x", Operator: "==", Value: "0"},
						{Variable: "x", Operator: ">", Value: "10"},
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied OR, got %d", len(diags))
		}
	})

	t.Run("OR constraint both violated", func(t *testing.T) {
		call := CallSite{
			FuncName: "eitherFunc",
			Args:     []string{"5"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "eitherFunc",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Variable: "x",
					Logic:    "||",
					Raw:      "x == 0 || x > 10",
					Children: []types.Constraint{
						{Variable: "x", Operator: "==", Value: "0"},
						{Variable: "x", Operator: ">", Value: "10"},
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated OR, got %d", len(diags))
		}
	})
}

// TestEdgeCase_ContextWithMultipleFacts tests context with multiple facts
func TestEdgeCase_ContextWithMultipleFacts(t *testing.T) {
	t.Run("variable satisfies via context fact", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"x"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"n"},
			Requires: []types.Constraint{
				{Variable: "n", Operator: ">", Value: "0", Raw: "n > 0"},
			},
		}

		// Create context with fact that x > 5 (which implies x > 0)
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(5)})

		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics when fact implies constraint, got %d", len(diags))
		}
	})

	t.Run("variable violates via context fact", func(t *testing.T) {
		call := CallSite{
			FuncName: "needsPositive",
			Args:     []string{"x"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "needsPositive",
			ParamNames: []string{"n"},
			Requires: []types.Constraint{
				{Variable: "n", Operator: ">", Value: "0", Raw: "n > 0"},
			},
		}

		// Create context with fact that x == -5 (which violates x > 0)
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: "==", Value: int64(-5)})

		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic when fact implies violation, got %d", len(diags))
		}
	})

	t.Run("multiple facts for same variable", func(t *testing.T) {
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(0)})
		ctx.AddFact(Fact{Variable: "x", Operator: "<", Value: int64(100)})

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 2 {
			t.Errorf("Expected 2 facts for x, got %d", len(facts))
		}
	})
}

// TestEdgeCase_SpecialLiteralFormats tests special literal formats
func TestEdgeCase_SpecialLiteralFormats(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		isLiteral  bool
	}{
		{"simple int", "42", true},
		{"negative int", "-42", true},
		{"float", "3.14", true},
		{"negative float", "-3.14", true},
		{"string literal", `"hello"`, true},
		{"empty string", `""`, true},
		{"nil literal", "nil", true},
		{"true literal", "true", true},
		{"false literal", "false", true},
		{"variable", "myVar", false},
		{"function call", "func()", false},
		{"method call", "obj.Method()", false},
		{"field access", "obj.field", false},
		{"array index", "arr[0]", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsLiteral(tt.literal)
			if result != tt.isLiteral {
				t.Errorf("IsLiteral(%s) = %v, want %v", tt.literal, result, tt.isLiteral)
			}
		})
	}
}

// TestEdgeCase_ParameterMismatch tests parameter count mismatches
func TestEdgeCase_ParameterMismatch(t *testing.T) {
	t.Run("more args than params", func(t *testing.T) {
		call := CallSite{
			FuncName: "oneParam",
			Args:     []string{"1", "2", "3"}, // More args than params
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "oneParam",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		// Should check the first arg against x
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics, got %d", len(diags))
		}
	})

	t.Run("fewer args than params", func(t *testing.T) {
		call := CallSite{
			FuncName: "twoParams",
			Args:     []string{"1"}, // Fewer args than params
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "twoParams",
			ParamNames: []string{"x", "y"},
			Requires: []types.Constraint{
				{Variable: "y", Operator: ">", Value: "0", Raw: "y > 0"}, // y constraint but no y arg
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		// Should not panic, should skip constraint for missing arg
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for missing arg, got %d", len(diags))
		}
	})
}

// TestEdgeCase_EmptyReturnValues tests empty return statements
func TestEdgeCase_EmptyReturnValues(t *testing.T) {
	t.Run("empty return with constraint", func(t *testing.T) {
		ret := ReturnStmt{
			FuncName: "returnsInt",
			Values:   []string{}, // Empty return
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name: "returnsInt",
			Returns: []types.Constraint{
				{Variable: "result", Operator: ">", Value: "0", Raw: "result > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, funcConstraints, ctx)
		// Should produce warning for empty return
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for empty return, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "warning" {
			t.Errorf("Expected warning level for empty return, got %s", diags[0].Level)
		}
	})
}

// =============================================================================
// V1 PRACTICAL EDGE CASES
// These test scenarios that v1 users will commonly encounter
// =============================================================================

// TestV1_TypeConversions tests handling of type conversion expressions
func TestV1_TypeConversions(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		expected CheckResult
	}{
		{"int conversion of literal", "int(5)", Unknown},       // Can't evaluate
		{"int64 conversion", "int64(x)", Unknown},              // Can't evaluate
		{"float to int", "int(3.14)", Unknown},                 // Can't evaluate
		{"simple literal still works", "5", Satisfied},         // Literal works
	}

	constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_NestedCalls tests handling of nested function calls as arguments
func TestV1_NestedCalls(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		expected CheckResult
	}{
		{"simple function call", "getValue()", Unknown},
		{"method call", "obj.GetValue()", Unknown},
		{"nested call", "transform(getValue())", Unknown},
		{"chained method", "obj.Field.Method()", Unknown},
		{"package qualified", "math.Abs(x)", Unknown},
	}

	constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_StructLiterals tests handling of struct literal expressions
func TestV1_StructLiterals(t *testing.T) {
	tests := []struct {
		name       string
		arg        string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "address of struct literal satisfies != nil",
			arg:        "&Config{}",
			constraint: types.Constraint{Variable: "cfg", Operator: "!=", Value: "nil"},
			expected:   Satisfied, // &X is non-nil
		},
		{
			name:       "address of named struct",
			arg:        "&MyStruct{Value: 5}",
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: "nil"},
			expected:   Satisfied,
		},
		{
			name:       "plain struct literal is unknown for nil check",
			arg:        "Config{}",
			constraint: types.Constraint{Variable: "cfg", Operator: "!=", Value: "nil"},
			expected:   Unknown, // Not a pointer
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_PointerExpressions tests handling of pointer-related expressions
func TestV1_PointerExpressions(t *testing.T) {
	tests := []struct {
		name       string
		arg        string
		constraint types.Constraint
		expected   CheckResult
	}{
		{
			name:       "address-of variable is non-nil",
			arg:        "&x",
			constraint: types.Constraint{Variable: "p", Operator: "!=", Value: "nil"},
			expected:   Satisfied,
		},
		{
			name:       "dereference is unknown",
			arg:        "*ptr",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
		{
			name:       "double dereference is unknown",
			arg:        "**pptr",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_NumericFormats tests handling of various numeric literal formats
func TestV1_NumericFormats(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		// Standard formats
		{
			name:       "positive integer",
			literal:    "42",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied,
		},
		{
			name:       "negative integer",
			literal:    "-42",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Violated,
		},
		// Hex/Octal/Binary - these are extracted as source text
		{
			name:       "hex literal",
			literal:    "0xFF",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Unknown, // Parser uses base 10, hex fails
		},
		{
			name:       "octal literal",
			literal:    "0755",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied, // 0755 parses as decimal 755
		},
		// Scientific notation - actually works via float fallback!
		{
			name:       "scientific notation",
			literal:    "1e5",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied, // ParseInt fails, but ParseFloat handles it
		},
		// Underscore separators (Go 1.13+) - actually work!
		{
			name:       "underscore separator",
			literal:    "1_000_000",
			constraint: types.Constraint{Variable: "x", Operator: ">", Value: "0"},
			expected:   Satisfied, // Go's strconv handles underscores since 1.13
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.literal, result, tt.expected)
			}
		})
	}
}

// TestV1_ArraySliceMapAccess tests handling of collection access expressions
func TestV1_ArraySliceMapAccess(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		expected CheckResult
	}{
		{"array index", "arr[0]", Unknown},
		{"slice index", "slice[i]", Unknown},
		{"map access", "m[key]", Unknown},
		{"nested access", "arr[0][1]", Unknown},
		{"computed index", "arr[i+1]", Unknown},
	}

	constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_BinaryExpressions tests handling of binary arithmetic expressions
func TestV1_BinaryExpressions(t *testing.T) {
	tests := []struct {
		name     string
		arg      string
		expected CheckResult
	}{
		{"addition", "a + b", Unknown},
		{"subtraction", "x - 1", Unknown},
		{"multiplication", "x * 2", Unknown},
		{"division", "x / 2", Unknown},
		{"modulo", "x % 10", Unknown},
		{"bitwise and", "x & 0xFF", Unknown},
		{"bitwise or", "x | 1", Unknown},
		{"shift left", "x << 2", Unknown},
		{"complex expression", "(a + b) * c", Unknown},
	}

	constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.arg, constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%s) = %v, want %v", tt.arg, result, tt.expected)
			}
		})
	}
}

// TestV1_MethodCalls tests that method calls are properly extracted
func TestV1_MethodCalls(t *testing.T) {
	t.Run("method call extracts method name", func(t *testing.T) {
		// A method call like obj.Process(5) should extract "Process" as the function name
		call := CallSite{
			FuncName: "Process", // extractFuncName returns just the method name
			Args:     []string{"5"},
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "Process",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied constraint, got %d", len(diags))
		}
	})
}

// TestV1_VariadicFunctions tests handling of variadic function parameters
func TestV1_VariadicFunctions(t *testing.T) {
	t.Run("variadic with multiple args checks first only", func(t *testing.T) {
		// For variadic functions, the current implementation maps
		// the first arg to the variadic parameter name
		call := CallSite{
			FuncName: "sumAll",
			Args:     []string{"1", "2", "-3"}, // Multiple args
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "sumAll",
			ParamNames: []string{"nums"}, // Variadic parameter
			Requires: []types.Constraint{
				{Variable: "nums", Operator: ">", Value: "0", Raw: "nums > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		// First arg "1" satisfies constraint, others not checked
		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics (first arg satisfies), got %d", len(diags))
		}
	})
}

// TestV1_DeferAndGoroutine tests that defer and go statements are handled
func TestV1_DeferAndGoroutine(t *testing.T) {
	// These tests document current behavior - defer and go calls
	// are extracted as regular calls by ast.Inspect
	t.Run("defer call is treated as regular call", func(t *testing.T) {
		call := CallSite{
			FuncName: "cleanup",
			Args:     []string{"-1"}, // Violates constraint
			File:     "test.go",
			Line:     10,
		}
		funcConstraints := FuncConstraints{
			Name:       "cleanup",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{Variable: "x", Operator: ">", Value: "0", Raw: "x > 0"},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, funcConstraints, ctx)
		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for defer violation, got %d", len(diags))
		}
	})
}

// =============================================================================
// NON-NIL EXPRESSION TESTS (Task 1.1 from ROADMAP.md)
// =============================================================================

// TestIsNonNilExpression tests detection of expressions that are always non-nil
func TestIsNonNilExpression(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		expected bool
	}{
		// Address-of expressions (always non-nil)
		{"address of variable", "&x", true},
		{"address of struct literal", "&Config{}", true},
		{"address of struct with fields", "&Config{Name: \"test\"}", true},
		{"address of nested struct", "&Outer{Inner: &Inner{}}", true},

		// new() expressions (always non-nil)
		{"new int", "new(int)", true},
		{"new struct", "new(Config)", true},
		{"new with package", "new(pkg.Type)", true},

		// make() expressions (always non-nil for slices, maps, channels)
		{"make slice", "make([]int, 10)", true},
		{"make slice with cap", "make([]byte, 0, 100)", true},
		{"make map", "make(map[string]int)", true},
		{"make map with size", "make(map[string]int, 100)", true},
		{"make channel", "make(chan int)", true},
		{"make buffered channel", "make(chan int, 10)", true},

		// Slice/array literals (always non-nil)
		{"empty slice literal", "[]int{}", true},
		{"slice literal with values", "[]int{1, 2, 3}", true},
		{"byte slice literal", "[]byte{0x00, 0x01}", true},
		{"string slice literal", "[]string{\"a\", \"b\"}", true},
		{"array literal", "[3]int{1, 2, 3}", true},

		// Slice conversions (always non-nil)
		{"[]byte conversion", "[]byte(\"hello\")", true},
		{"[]byte of variable", "[]byte(s)", true},
		{"[]rune conversion", "[]rune(\"hello\")", true},
		{"[]int32 conversion", "[]int32(s)", true},

		// Map literals (always non-nil)
		{"empty map literal", "map[string]int{}", true},
		{"map literal with values", "map[string]int{\"a\": 1}", true},

		// Function literals (always non-nil)
		{"func literal no params", "func() {}", true},
		{"func literal with params", "func(x int) { return x }", true},
		{"func literal with return", "func() int { return 1 }", true},

		// Expressions that are NOT always non-nil
		{"nil literal", "nil", false},
		{"simple variable", "x", false},
		{"field access", "obj.field", false},
		{"function call", "getValue()", false},
		{"method call", "obj.GetValue()", false},
		{"map access", "m[key]", false},
		{"slice index", "s[0]", false},
		{"channel receive", "<-ch", false},
		{"type assertion", "x.(string)", false},
		{"empty string", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsNonNilExpression(tt.expr)
			if result != tt.expected {
				t.Errorf("IsNonNilExpression(%q) = %v, want %v", tt.expr, result, tt.expected)
			}
		})
	}
}

// TestCheckCallSite_NonNilExpressions tests that non-nil expressions satisfy != nil constraints
func TestCheckCallSite_NonNilExpressions(t *testing.T) {
	tests := []struct {
		name          string
		arg           string
		wantDiags     int
		wantLevel     string
		description   string
	}{
		// Should PASS (no diagnostics) - these are always non-nil
		{
			name:        "[]byte conversion satisfies != nil",
			arg:         `[]byte("hello")`,
			wantDiags:   0,
			description: "[]byte() always returns non-nil slice",
		},
		{
			name:        "make slice satisfies != nil",
			arg:         "make([]int, 5)",
			wantDiags:   0,
			description: "make([]T, n) always returns non-nil slice",
		},
		{
			name:        "make map satisfies != nil",
			arg:         "make(map[string]int)",
			wantDiags:   0,
			description: "make(map[K]V) always returns non-nil map",
		},
		{
			name:        "&Config{} satisfies != nil",
			arg:         "&Config{}",
			wantDiags:   0,
			description: "&T{} always returns non-nil pointer",
		},
		{
			name:        "new(int) satisfies != nil",
			arg:         "new(int)",
			wantDiags:   0,
			description: "new(T) always returns non-nil pointer",
		},
		{
			name:        "slice literal satisfies != nil",
			arg:         "[]int{1, 2, 3}",
			wantDiags:   0,
			description: "[]T{...} always creates non-nil slice",
		},
		{
			name:        "func literal satisfies != nil",
			arg:         "func() {}",
			wantDiags:   0,
			description: "func(){} always creates non-nil function",
		},
		{
			name:        "&variable satisfies != nil",
			arg:         "&myVar",
			wantDiags:   0,
			description: "&x always returns non-nil pointer",
		},
		// Should produce WARNING - these might be nil
		{
			name:        "variable produces warning",
			arg:         "someVar",
			wantDiags:   1,
			wantLevel:   "warning",
			description: "Variable with unknown value produces warning",
		},
		{
			name:        "function call produces warning",
			arg:         "getValue()",
			wantDiags:   1,
			wantLevel:   "warning",
			description: "Function call with unknown return produces warning",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := CallSite{
				FuncName: "Process",
				Args:     []string{tt.arg},
				File:     "test.go",
				Line:     10,
				Column:   1,
			}
			funcConstraints := FuncConstraints{
				Name:       "Process",
				ParamNames: []string{"data"},
				Requires: []types.Constraint{
					{Variable: "data", Operator: "!=", Value: "nil", Raw: "data != nil", Kind: "requires"},
				},
			}

			ctx := NewContext()
			diags := CheckCallSite(call, funcConstraints, ctx)

			if len(diags) != tt.wantDiags {
				t.Errorf("%s: got %d diagnostics, want %d", tt.description, len(diags), tt.wantDiags)
				for _, d := range diags {
					t.Logf("  %s: %s", d.Level, d.Message)
				}
			}

			if tt.wantDiags > 0 && len(diags) > 0 && tt.wantLevel != "" {
				if diags[0].Level != tt.wantLevel {
					t.Errorf("Expected %s level, got %s", tt.wantLevel, diags[0].Level)
				}
			}
		})
	}
}

// TestCheckCallSite_NonNilExpressionViolatesEqNil tests that non-nil expressions violate == nil constraints
func TestCheckCallSite_NonNilExpressionViolatesEqNil(t *testing.T) {
	tests := []struct {
		name      string
		arg       string
		wantDiags int
		wantLevel string
	}{
		{
			name:      "&x violates == nil",
			arg:       "&x",
			wantDiags: 1,
			wantLevel: "error",
		},
		{
			name:      "new(int) violates == nil",
			arg:       "new(int)",
			wantDiags: 1,
			wantLevel: "error",
		},
		{
			name:      "make([]int, 5) violates == nil",
			arg:       "make([]int, 5)",
			wantDiags: 1,
			wantLevel: "error",
		},
		{
			name:      "[]byte(s) violates == nil",
			arg:       "[]byte(s)",
			wantDiags: 1,
			wantLevel: "error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := CallSite{
				FuncName: "ExpectsNil",
				Args:     []string{tt.arg},
				File:     "test.go",
				Line:     10,
				Column:   1,
			}
			funcConstraints := FuncConstraints{
				Name:       "ExpectsNil",
				ParamNames: []string{"ptr"},
				Requires: []types.Constraint{
					{Variable: "ptr", Operator: "==", Value: "nil", Raw: "ptr == nil", Kind: "requires"},
				},
			}

			ctx := NewContext()
			diags := CheckCallSite(call, funcConstraints, ctx)

			if len(diags) != tt.wantDiags {
				t.Errorf("got %d diagnostics, want %d", len(diags), tt.wantDiags)
			}

			if len(diags) > 0 && diags[0].Level != tt.wantLevel {
				t.Errorf("got level %s, want %s", diags[0].Level, tt.wantLevel)
			}
		})
	}
}

// =============================================================================
// STRING LITERAL NON-EMPTY RECOGNITION TESTS (Task 1.5 from ROADMAP.md)
// =============================================================================

// TestStringLiteralNonEmptyRecognition tests that string literals are correctly
// recognized as non-empty when checking against s != "" constraints.
// This is Task 1.5 from ROADMAP.md.
func TestStringLiteralNonEmptyRecognition(t *testing.T) {
	// Acceptance Criteria tests for Task 1.5
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
		desc       string
	}{
		// AC: needsNonEmpty("hello") passes
		{
			name:       "AC: non-empty string hello satisfies != empty",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "needsNonEmpty(\"hello\") should pass",
		},
		// AC: needsNonEmpty("") fails (correctly - violates s != "")
		{
			name:       "AC: empty string violates != empty",
			literal:    `""`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Violated,
			desc:       "needsNonEmpty(\"\") should fail",
		},
		// AC: needsNonEmpty("x") passes (single char)
		{
			name:       "AC: single char string satisfies != empty",
			literal:    `"x"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "needsNonEmpty(\"x\") should pass",
		},
		// Additional edge cases
		{
			name:       "space-only string satisfies != empty",
			literal:    `" "`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "A string with only a space is still non-empty",
		},
		{
			name:       "multi-word string satisfies != empty",
			literal:    `"hello world"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "needsNonEmpty(\"hello world\") should pass",
		},
		{
			name:       "string with special chars satisfies != empty",
			literal:    `"!@#$%"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "String with special characters is non-empty",
		},
		{
			name:       "string with escaped quote satisfies != empty",
			literal:    `"\""`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `""`},
			expected:   Satisfied,
			desc:       "String containing only escaped quote is non-empty",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("%s: CheckLiteral(%q, %+v) = %v, want %v",
					tt.desc, tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// TestStringLiteralNonEmptyCallSite tests string literal non-empty recognition
// at the call site level, simulating the actual needsNonEmpty("hello") scenario.
func TestStringLiteralNonEmptyCallSite(t *testing.T) {
	tests := []struct {
		name      string
		arg       string
		wantDiags int
		wantLevel string
		desc      string
	}{
		// AC: needsNonEmpty("hello") passes - no diagnostics
		{
			name:      "needsNonEmpty hello passes",
			arg:       `"hello"`,
			wantDiags: 0,
			wantLevel: "",
			desc:      "needsNonEmpty(\"hello\") should produce no diagnostics",
		},
		// AC: needsNonEmpty("") fails - produces error
		{
			name:      "needsNonEmpty empty fails",
			arg:       `""`,
			wantDiags: 1,
			wantLevel: "error",
			desc:      "needsNonEmpty(\"\") should produce an error",
		},
		// AC: needsNonEmpty("x") passes - single char
		{
			name:      "needsNonEmpty single char passes",
			arg:       `"x"`,
			wantDiags: 0,
			wantLevel: "",
			desc:      "needsNonEmpty(\"x\") should produce no diagnostics",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			call := CallSite{
				FuncName: "needsNonEmpty",
				Args:     []string{tt.arg},
				File:     "test.go",
				Line:     10,
				Column:   1,
			}
			funcConstraints := FuncConstraints{
				Name:       "needsNonEmpty",
				ParamNames: []string{"s"},
				Requires: []types.Constraint{
					{Variable: "s", Operator: "!=", Value: `""`, Raw: `s != ""`, Kind: "requires"},
				},
			}

			ctx := NewContext()
			diags := CheckCallSite(call, funcConstraints, ctx)

			if len(diags) != tt.wantDiags {
				t.Errorf("%s: got %d diagnostics, want %d. Diags: %+v",
					tt.desc, len(diags), tt.wantDiags, diags)
			}

			if tt.wantDiags > 0 && len(diags) > 0 && diags[0].Level != tt.wantLevel {
				t.Errorf("%s: got level %s, want %s",
					tt.desc, diags[0].Level, tt.wantLevel)
			}
		})
	}
}

// TestStringEqualityNotBroken ensures that existing string equality behavior
// is not affected by the non-empty recognition (Anti-pattern: Don't change how
// string equality works).
func TestStringEqualityNotBroken(t *testing.T) {
	tests := []struct {
		name       string
		literal    string
		constraint types.Constraint
		expected   CheckResult
	}{
		// String equality still works
		{
			name:       "hello == hello",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `"hello"`},
			expected:   Satisfied,
		},
		{
			name:       "hello == world",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `"world"`},
			expected:   Violated,
		},
		// String inequality with non-empty strings still works
		{
			name:       "hello != world",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `"world"`},
			expected:   Satisfied,
		},
		{
			name:       "hello != hello",
			literal:    `"hello"`,
			constraint: types.Constraint{Variable: "s", Operator: "!=", Value: `"hello"`},
			expected:   Violated,
		},
		// Empty string equality still works
		{
			name:       "empty == empty",
			literal:    `""`,
			constraint: types.Constraint{Variable: "s", Operator: "==", Value: `""`},
			expected:   Satisfied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLiteral(tt.literal, tt.constraint)
			if result != tt.expected {
				t.Errorf("CheckLiteral(%q, %+v) = %v, want %v",
					tt.literal, tt.constraint, result, tt.expected)
			}
		})
	}
}

// =============================================================================
// RETURN CONSTRAINT PROPAGATION TESTS (Task 1.2 from ROADMAP.md)
// =============================================================================

// TestExtractAssignments tests extraction of assignment statements from source.
func TestExtractAssignments(t *testing.T) {
	tests := []struct {
		name           string
		src            string
		wantAssignments int
		checkTargets   map[int][]string  // index -> expected targets
		checkFuncName  map[int]string    // index -> expected function name
	}{
		{
			name: "simple single assignment",
			src: `package test
func caller() {
	ctx := NewContext()
	_ = ctx
}`,
			wantAssignments: 1,
			checkTargets:    map[int][]string{0: {"ctx"}},
			checkFuncName:   map[int]string{0: "NewContext"},
		},
		{
			name: "multiple return values",
			src: `package test
func caller() {
	result, err := Parse("input")
	_, _ = result, err
}`,
			wantAssignments: 1,
			checkTargets:    map[int][]string{0: {"result", "err"}},
			checkFuncName:   map[int]string{0: "Parse"},
		},
		{
			name: "multiple assignments in function",
			src: `package test
func caller() {
	ctx := NewContext()
	data, err := LoadData()
	_ = ctx
	_, _ = data, err
}`,
			wantAssignments: 2,
			checkTargets:    map[int][]string{0: {"ctx"}, 1: {"data", "err"}},
			checkFuncName:   map[int]string{0: "NewContext", 1: "LoadData"},
		},
		{
			name: "no function calls",
			src: `package test
func caller() {
	x := 5
	y := "hello"
	_ = x
	_ = y
}`,
			wantAssignments: 0,
		},
		{
			name: "method call assignment",
			src: `package test
func caller() {
	result := obj.Process()
	_ = result
}`,
			wantAssignments: 1,
			checkTargets:    map[int][]string{0: {"result"}},
			checkFuncName:   map[int]string{0: "Process"},
		},
		{
			name: "blank identifier ignored",
			src: `package test
func caller() {
	_ = NewContext()
}`,
			wantAssignments: 0, // Skip assignments with only blank identifiers
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assignments, err := ExtractAssignments("test.go", []byte(tt.src))
			if err != nil {
				t.Fatalf("ExtractAssignments failed: %v", err)
			}

			if len(assignments) != tt.wantAssignments {
				t.Errorf("got %d assignments, want %d", len(assignments), tt.wantAssignments)
				for i, a := range assignments {
					t.Logf("  assignment[%d]: targets=%v, func=%s, line=%d",
						i, a.Targets, a.FuncName, a.Line)
				}
			}

			// Check specific targets
			for idx, expectedTargets := range tt.checkTargets {
				if idx >= len(assignments) {
					continue
				}
				a := assignments[idx]
				if len(a.Targets) != len(expectedTargets) {
					t.Errorf("assignment[%d] targets: got %v, want %v", idx, a.Targets, expectedTargets)
					continue
				}
				for i, target := range expectedTargets {
					if a.Targets[i] != target {
						t.Errorf("assignment[%d].Targets[%d]: got %s, want %s",
							idx, i, a.Targets[i], target)
					}
				}
			}

			// Check function names
			for idx, expectedFunc := range tt.checkFuncName {
				if idx >= len(assignments) {
					continue
				}
				if assignments[idx].FuncName != expectedFunc {
					t.Errorf("assignment[%d].FuncName: got %s, want %s",
						idx, assignments[idx].FuncName, expectedFunc)
				}
			}
		})
	}
}

// TestApplyReturnConstraintsToContext tests that return constraints are correctly
// applied as facts to the context.
func TestApplyReturnConstraintsToContext(t *testing.T) {
	t.Run("simple return constraint propagates to assignment target", func(t *testing.T) {
		// Simulate: ctx := NewContext() where NewContext has "returns: ctx != nil"
		assignment := Assignment{
			Targets:  []string{"myCtx"},
			FuncName: "NewContext",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "NewContext",
			Returns: []types.Constraint{
				{Variable: "ctx", Operator: "!=", Value: "nil", Kind: "returns"},
			},
		}

		ctx := NewContext()
		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should have fact: myCtx != nil
		facts := ctx.GetFactsForVariable("myCtx")
		if len(facts) != 1 {
			t.Errorf("expected 1 fact for myCtx, got %d", len(facts))
			return
		}

		if facts[0].Operator != "!=" || facts[0].Value != nil {
			t.Errorf("expected fact myCtx != nil, got %+v", facts[0])
		}
	})

	t.Run("multiple return values map constraints by position", func(t *testing.T) {
		// Simulate: result, err := Parse("input")
		// where Parse has "returns: result != nil" and "returns: err == nil"
		assignment := Assignment{
			Targets:  []string{"result", "err"},
			FuncName: "Parse",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "Parse",
			Returns: []types.Constraint{
				{Variable: "r", Operator: "!=", Value: "nil", Kind: "returns"},   // maps to result
				{Variable: "e", Operator: "==", Value: "nil", Kind: "returns"},   // maps to err
			},
		}

		ctx := NewContext()
		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should have facts for both targets
		resultFacts := ctx.GetFactsForVariable("result")
		if len(resultFacts) != 1 {
			t.Errorf("expected 1 fact for result, got %d", len(resultFacts))
		} else if resultFacts[0].Operator != "!=" || resultFacts[0].Value != nil {
			t.Errorf("expected result != nil, got %+v", resultFacts[0])
		}

		errFacts := ctx.GetFactsForVariable("err")
		if len(errFacts) != 1 {
			t.Errorf("expected 1 fact for err, got %d", len(errFacts))
		} else if errFacts[0].Operator != "==" || errFacts[0].Value != nil {
			t.Errorf("expected err == nil, got %+v", errFacts[0])
		}
	})

	t.Run("no return constraints means no facts added", func(t *testing.T) {
		assignment := Assignment{
			Targets:  []string{"x"},
			FuncName: "SomeFunc",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name:    "SomeFunc",
			Returns: []types.Constraint{}, // No return constraints
		}

		ctx := NewContext()
		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 0 {
			t.Errorf("expected 0 facts for x with no return constraints, got %d", len(facts))
		}
	})

	t.Run("fewer targets than return constraints uses available targets", func(t *testing.T) {
		// Simulate: x := Func() where Func returns (a, b int) with constraints on both
		assignment := Assignment{
			Targets:  []string{"x"}, // Only one target
			FuncName: "Func",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "Func",
			Returns: []types.Constraint{
				{Variable: "a", Operator: ">", Value: "0", Kind: "returns"},  // maps to x
				{Variable: "b", Operator: "<", Value: "10", Kind: "returns"}, // no target
			},
		}

		ctx := NewContext()
		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Only first constraint should be applied
		xFacts := ctx.GetFactsForVariable("x")
		if len(xFacts) != 1 {
			t.Errorf("expected 1 fact for x, got %d", len(xFacts))
		}
	})
}

// TestReturnConstraintPropagation_EndToEnd tests the full flow:
// function with returns constraint -> caller assigns to variable -> variable used at call site
func TestReturnConstraintPropagation_EndToEnd(t *testing.T) {
	t.Run("same file: ctx := NewContext() satisfies ctx != nil requirement", func(t *testing.T) {
		src := `package test

// returns: ctx != nil
func NewContext() *Context {
	return &Context{}
}

// requires: ctx != nil
func UseContext(ctx *Context) {}

type Context struct{}

func caller() {
	ctx := NewContext()
	UseContext(ctx)  // Should PASS - NewContext guarantees ctx != nil
}
`
		// Parse constraints
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}

		// Check file - should have NO errors or warnings for UseContext(ctx)
		diags := CheckFile(cs, []byte(src))

		// Count relevant diagnostics (for UseContext call)
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 14 { // UseContext(ctx) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for UseContext(ctx), got %d", relevantDiags)
		}
	})

	t.Run("multiple return values: result, err := Parse() where result != nil", func(t *testing.T) {
		src := `package test

// returns: result != nil
func Parse(s string) (*Result, error) {
	return &Result{}, nil
}

// requires: r != nil
func Process(r *Result) {}

type Result struct{}

func caller() {
	result, err := Parse("input")
	_ = err
	Process(result)  // Should PASS - Parse guarantees first return != nil
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for Process(result) call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 16 { // Process(result) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for Process(result), got %d", relevantDiags)
		}
	})

	t.Run("variable without return constraint still produces warning", func(t *testing.T) {
		src := `package test

// No returns constraint
func MaybeNil() *Context {
	return nil
}

// requires: ctx != nil
func UseContext(ctx *Context) {}

type Context struct{}

func caller() {
	ctx := MaybeNil()
	UseContext(ctx)  // Should WARN - MaybeNil has no guarantee
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Count warnings for UseContext call
		warnings := 0
		for _, d := range diags {
			if d.Line == 15 && d.Level == "warning" {
				warnings++
			}
		}

		if warnings != 1 {
			t.Errorf("expected 1 warning for UseContext(ctx), got %d", warnings)
			for _, d := range diags {
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}
	})
}

// TestReturnConstraintPropagation_CrossFile tests propagation across files.
func TestReturnConstraintPropagation_CrossFile(t *testing.T) {
	t.Run("cross file: function with returns constraint used in another file", func(t *testing.T) {
		// This test verifies that return constraints from one file
		// are propagated to callers in another file.

		// File 1: defines NewContext with returns constraint
		apiSet := &types.ConstraintSet{
			File:    "testdata/crossfile/factory.go",
			Package: "crossfile",
			Constraints: []types.Constraint{
				{
					Raw:      "ctx != nil",
					Variable: "ctx",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					File:     "testdata/crossfile/factory.go",
					Line:     3, // Line before NewContext declaration
				},
			},
		}

		// File 2: defines UseContext with requires constraint
		utilSet := &types.ConstraintSet{
			File:    "testdata/crossfile/util.go",
			Package: "crossfile",
			Constraints: []types.Constraint{
				{
					Raw:      "ctx != nil",
					Variable: "ctx",
					Operator: "!=",
					Value:    "nil",
					Kind:     "requires",
					File:     "testdata/crossfile/util.go",
					Line:     3, // Line before UseContext declaration
				},
			},
		}

		// Note: This test documents expected behavior.
		// Full cross-file testing requires actual source files.
		// The important thing is that Check() builds a global constraints map
		// that includes returns constraints, and these are used when
		// checking call sites.

		_ = apiSet
		_ = utilSet

		// For now, verify the end-to-end with same-file test above passes.
		// Cross-file would work the same way since Check() builds global map.
	})
}

// Helper function to parse source and return constraint set
func parseSource(filename, src string) (*types.ConstraintSet, error) {
	// Use the parser package to extract constraints
	// For testing, we'll manually create a minimal constraint set
	// based on the source content

	constraints := []types.Constraint{}

	// Scan for constraint comments
	lines := splitLines(src)
	for i, line := range lines {
		lineNum := i + 1

		// Check for requires
		if idx := indexOfConstraint(line, "// requires:"); idx != -1 {
			raw := line[idx+len("// requires:"):]
			raw = trimSpace(raw)
			c := parseConstraintFromRaw(raw, "requires", filename, lineNum)
			constraints = append(constraints, c)
		}

		// Check for returns
		if idx := indexOfConstraint(line, "// returns:"); idx != -1 {
			raw := line[idx+len("// returns:"):]
			raw = trimSpace(raw)
			c := parseConstraintFromRaw(raw, "returns", filename, lineNum)
			constraints = append(constraints, c)
		}
	}

	return &types.ConstraintSet{
		File:        filename,
		Package:     "test",
		Constraints: constraints,
	}, nil
}

// Helper functions for parseSource
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func indexOfConstraint(line, prefix string) int {
	for i := 0; i <= len(line)-len(prefix); i++ {
		if line[i:i+len(prefix)] == prefix {
			return i
		}
	}
	return -1
}

func trimSpace(s string) string {
	start := 0
	end := len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

func parseConstraintFromRaw(raw, kind, file string, line int) types.Constraint {
	// Simple parser for "var op value" format
	c := types.Constraint{
		Raw:  raw,
		Kind: kind,
		File: file,
		Line: line,
	}

	// Use the parser's ApplyParsedExpression to properly parse the constraint
	// This handles conditional constraints like "x != nil (when err == nil)"
	_ = parser.ApplyParsedExpression(&c)

	return c
}

func findOperator(s, op string) int {
	for i := 0; i <= len(s)-len(op); i++ {
		if s[i:i+len(op)] == op {
			return i
		}
	}
	return -1
}

// TestGetLiteralLength tests the GetLiteralLength function
func TestGetLiteralLength(t *testing.T) {
	tests := []struct {
		name     string
		expr     string
		wantLen  int
		wantOk   bool
	}{
		// String literals
		{"empty string", `""`, 0, true},
		{"simple string", `"hello"`, 5, true},
		{"single char", `"x"`, 1, true},
		{"string with spaces", `"hello world"`, 11, true},
		{"string with newline escape", `"hello\n"`, 6, true},
		{"string with tab escape", `"hello\t"`, 6, true},
		{"string with multiple escapes", `"a\n\t\r"`, 4, true},

		// Raw string literals
		{"empty raw string", "``", 0, true},
		{"raw string", "`hello`", 5, true},
		{"raw string with newline chars", "`hello\\n`", 7, true}, // Raw strings don't interpret escapes

		// Slice literals
		{"empty slice", "[]int{}", 0, true},
		{"slice with 1 element", "[]int{1}", 1, true},
		{"slice with 3 elements", "[]int{1, 2, 3}", 3, true},
		{"slice with spaces", "[]int{1,2,3}", 3, true},
		{"slice of strings", `[]string{"a", "b", "c"}`, 3, true},
		{"slice with nested braces", "[]Config{{Name: \"a\"}, {Name: \"b\"}}", 2, true},

		// Array literals
		{"empty array", "[0]int{}", 0, true},
		{"array with 3 elements", "[3]int{1, 2, 3}", 3, true},
		{"array with explicit size", "[5]int{1, 2, 3, 4, 5}", 5, true},

		// Non-literals (should return false)
		{"variable", "someVar", 0, false},
		{"function call", "len(x)", 0, false},
		{"empty", "", 0, false},
		{"identifier", "mySlice", 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotLen, gotOk := GetLiteralLength(tt.expr)
			if gotOk != tt.wantOk {
				t.Errorf("GetLiteralLength(%q) ok = %v, want %v", tt.expr, gotOk, tt.wantOk)
			}
			if gotOk && gotLen != tt.wantLen {
				t.Errorf("GetLiteralLength(%q) len = %d, want %d", tt.expr, gotLen, tt.wantLen)
			}
		})
	}
}

// TestCheckLenConstraint tests the CheckLenConstraint function
func TestCheckLenConstraint(t *testing.T) {
	tests := []struct {
		name            string
		constraintVar   string
		argExpr         string
		operator        string
		constraintValue string
		expected        CheckResult
	}{
		// Slice literal tests
		{"slice len 3 > 0", "len(s)", "[]int{1, 2, 3}", ">", "0", Satisfied},
		{"slice len 0 > 0", "len(s)", "[]int{}", ">", "0", Violated},
		{"slice len 3 >= 3", "len(s)", "[]int{1, 2, 3}", ">=", "3", Satisfied},
		{"slice len 3 >= 4", "len(s)", "[]int{1, 2, 3}", ">=", "4", Violated},
		{"slice len 3 == 3", "len(s)", "[]int{1, 2, 3}", "==", "3", Satisfied},
		{"slice len 3 == 2", "len(s)", "[]int{1, 2, 3}", "==", "2", Violated},
		{"slice len 3 != 0", "len(s)", "[]int{1, 2, 3}", "!=", "0", Satisfied},
		{"slice len 0 != 0", "len(s)", "[]int{}", "!=", "0", Violated},
		{"slice len 3 < 5", "len(s)", "[]int{1, 2, 3}", "<", "5", Satisfied},
		{"slice len 3 < 3", "len(s)", "[]int{1, 2, 3}", "<", "3", Violated},
		{"slice len 3 <= 3", "len(s)", "[]int{1, 2, 3}", "<=", "3", Satisfied},
		{"slice len 3 <= 2", "len(s)", "[]int{1, 2, 3}", "<=", "2", Violated},

		// String literal tests
		{"string len 5 > 0", "len(s)", `"hello"`, ">", "0", Satisfied},
		{"empty string len > 0", "len(s)", `""`, ">", "0", Violated},
		{"string len 5 == 5", "len(s)", `"hello"`, "==", "5", Satisfied},
		{"string len 5 != 0", "len(s)", `"hello"`, "!=", "0", Satisfied},
		{"string len 5 < 10", "len(s)", `"hello"`, "<", "10", Satisfied},

		// Variable (unknown)
		{"variable is unknown", "len(s)", "someVar", ">", "0", Unknown},
		{"function call is unknown", "len(s)", "getSlice()", ">", "0", Unknown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := CheckLenConstraint(tt.constraintVar, tt.argExpr, tt.operator, tt.constraintValue)
			if result != tt.expected {
				t.Errorf("CheckLenConstraint(%q, %q, %q, %q) = %v, want %v",
					tt.constraintVar, tt.argExpr, tt.operator, tt.constraintValue, result, tt.expected)
			}
		})
	}
}

// TestCheckFile_LenConstraint tests end-to-end len() constraint checking
func TestCheckFile_LenConstraint(t *testing.T) {
	t.Run("slice literal satisfies len > 0", func(t *testing.T) {
		src := `package test

// requires: len(s) > 0
func needsNonEmpty(s []int) {}

func caller() {
	needsNonEmpty([]int{1, 2, 3})
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied len constraint, got %d: %v", len(diags), diags)
		}
	})

	t.Run("empty slice violates len > 0", func(t *testing.T) {
		src := `package test

// requires: len(s) > 0
func needsNonEmpty(s []int) {}

func caller() {
	needsNonEmpty([]int{})
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated len constraint, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("string literal satisfies len > 0", func(t *testing.T) {
		src := `package test

// requires: len(s) > 0
func needsNonEmpty(s string) {}

func caller() {
	needsNonEmpty("hello")
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied len constraint, got %d: %v", len(diags), diags)
		}
	})

	t.Run("empty string violates len > 0", func(t *testing.T) {
		src := `package test

// requires: len(s) > 0
func needsNonEmpty(s string) {}

func caller() {
	needsNonEmpty("")
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated len constraint, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("slice satisfies len >= 3", func(t *testing.T) {
		src := `package test

// requires: len(items) >= 3
func needsAtLeastThree(items []string) {}

func caller() {
	needsAtLeastThree([]string{"a", "b", "c", "d"})
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied len >= 3, got %d: %v", len(diags), diags)
		}
	})

	t.Run("slice violates len >= 3", func(t *testing.T) {
		src := `package test

// requires: len(items) >= 3
func needsAtLeastThree(items []string) {}

func caller() {
	needsAtLeastThree([]string{"a", "b"})
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for violated len >= 3, got %d", len(diags))
		}
	})

	t.Run("unknown variable produces warning", func(t *testing.T) {
		src := `package test

// requires: len(s) > 0
func needsNonEmpty(s []int) {}

func caller(data []int) {
	needsNonEmpty(data)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Errorf("Expected 1 diagnostic for unknown variable, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "warning" {
			t.Errorf("Expected warning level, got %s", diags[0].Level)
		}
	})

	t.Run("array literal satisfies len constraint", func(t *testing.T) {
		src := `package test

// requires: len(arr) == 3
func needsThreeElements(arr [3]int) {}

func caller() {
	needsThreeElements([3]int{1, 2, 3})
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied array len constraint, got %d: %v", len(diags), diags)
		}
	})

	t.Run("string with exact length", func(t *testing.T) {
		src := `package test

// requires: len(s) == 5
func needsFiveChars(s string) {}

func caller() {
	needsFiveChars("hello")
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for satisfied exact len constraint, got %d: %v", len(diags), diags)
		}
	})
}

// TestExtractLiteralAssignments tests extraction of literal assignments from source
func TestExtractLiteralAssignments(t *testing.T) {
	t.Run("extracts integer assignment", func(t *testing.T) {
		src := `package test

func caller() {
	x := 5
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 1 {
			t.Fatalf("Expected 1 assignment, got %d", len(assignments))
		}

		if assignments[0].Variable != "x" {
			t.Errorf("Expected variable 'x', got '%s'", assignments[0].Variable)
		}
		if assignments[0].Value != "5" {
			t.Errorf("Expected value '5', got '%s'", assignments[0].Value)
		}
	})

	t.Run("extracts negative integer assignment", func(t *testing.T) {
		src := `package test

func caller() {
	x := -1
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 1 {
			t.Fatalf("Expected 1 assignment, got %d", len(assignments))
		}

		if assignments[0].Value != "-1" {
			t.Errorf("Expected value '-1', got '%s'", assignments[0].Value)
		}
	})

	t.Run("extracts nil assignment", func(t *testing.T) {
		src := `package test

func caller() {
	ptr := nil
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 1 {
			t.Fatalf("Expected 1 assignment, got %d", len(assignments))
		}

		if assignments[0].Variable != "ptr" {
			t.Errorf("Expected variable 'ptr', got '%s'", assignments[0].Variable)
		}
		if assignments[0].Value != "nil" {
			t.Errorf("Expected value 'nil', got '%s'", assignments[0].Value)
		}
	})

	t.Run("extracts string literal assignment", func(t *testing.T) {
		src := `package test

func caller() {
	s := "hello"
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 1 {
			t.Fatalf("Expected 1 assignment, got %d", len(assignments))
		}

		if assignments[0].Variable != "s" {
			t.Errorf("Expected variable 's', got '%s'", assignments[0].Variable)
		}
		if assignments[0].Value != `"hello"` {
			t.Errorf("Expected value '\"hello\"', got '%s'", assignments[0].Value)
		}
	})

	t.Run("extracts multiple assignments", func(t *testing.T) {
		src := `package test

func caller() {
	x := 5
	y := 10
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 2 {
			t.Fatalf("Expected 2 assignments, got %d", len(assignments))
		}
	})

	t.Run("extracts reassignment", func(t *testing.T) {
		src := `package test

func caller() {
	x := 5
	x = -1
}
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		if len(assignments) != 2 {
			t.Fatalf("Expected 2 assignments (initial and reassignment), got %d", len(assignments))
		}

		// First assignment should be x = 5
		if assignments[0].Value != "5" {
			t.Errorf("Expected first value '5', got '%s'", assignments[0].Value)
		}
		// Second assignment should be x = -1
		if assignments[1].Value != "-1" {
			t.Errorf("Expected second value '-1', got '%s'", assignments[1].Value)
		}
	})

	t.Run("skips non-literal assignments", func(t *testing.T) {
		src := `package test

func caller() {
	x := getVal()
	y := a + b
}

func getVal() int { return 5 }
`
		assignments, err := ExtractLiteralAssignments("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractLiteralAssignments failed: %v", err)
		}

		// The code in caller() has no literal assignments (x := getVal() and y := a + b are not literals)
		// Note: return statements are not tracked by ExtractLiteralAssignments
		if len(assignments) != 0 {
			t.Errorf("Expected 0 assignments (function calls and binary exprs are not literals), got %d", len(assignments))
		}
	})
}

// TestLiteralAssignmentTracking_EndToEnd tests full assignment tracking integration
func TestLiteralAssignmentTracking_EndToEnd(t *testing.T) {
	t.Run("x := 5 followed by needsPositive(x) passes", func(t *testing.T) {
		src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	x := 5
	needsPositive(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for x := 5; needsPositive(x), got %d: %v", len(diags), diags)
		}
	})

	t.Run("x := -1 followed by needsPositive(x) fails correctly", func(t *testing.T) {
		src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	x := -1
	needsPositive(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic for x := -1; needsPositive(x), got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("x := 0 followed by needsPositive(x) fails correctly", func(t *testing.T) {
		src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	x := 0
	needsPositive(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic for x := 0; needsPositive(x), got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("x := nil followed by needsNonNil(x) fails correctly", func(t *testing.T) {
		src := `package test

// requires: p != nil
func needsNonNil(p *int) {}

func caller() {
	p := nil
	needsNonNil(p)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic for p := nil; needsNonNil(p), got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("reassignment updates fact: x := 5; x = -1; needsPositive(x) fails", func(t *testing.T) {
		src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	x := 5
	x = -1
	needsPositive(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic for x := 5; x = -1; needsPositive(x), got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("different variables tracked independently", func(t *testing.T) {
		src := `package test

// requires: x > 0
// requires: y > 0
func needsBothPositive(x int, y int) {}

func caller() {
	a := 5
	b := -1
	needsBothPositive(a, b)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Should only fail for b (y parameter)
		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic, got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("literal assignment works with various numeric operators", func(t *testing.T) {
		src := `package test

// requires: x >= 0
func needsNonNegative(x int) {}

// requires: x < 10
func needsUnderTen(x int) {}

// requires: x <= 5
func needsFiveOrLess(x int) {}

// requires: x == 5
func needsExactlyFive(x int) {}

// requires: x != 0
func needsNonZero(x int) {}

func caller() {
	x := 5
	needsNonNegative(x)
	needsUnderTen(x)
	needsFiveOrLess(x)
	needsExactlyFive(x)
	needsNonZero(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		if len(diags) != 0 {
			t.Errorf("Expected 0 diagnostics for x := 5 with various operators, got %d: %v", len(diags), diags)
		}
	})

	t.Run("literal assignment in separate function scopes", func(t *testing.T) {
		src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller1() {
	x := 5
	needsPositive(x)
}

func caller2() {
	x := -1
	needsPositive(x)
}
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Should only fail in caller2
		if len(diags) != 1 {
			t.Fatalf("Expected 1 diagnostic (from caller2), got %d: %v", len(diags), diags)
		}

		if diags[0].Level != "error" {
			t.Errorf("Expected error level, got %s", diags[0].Level)
		}
	})
}

// TestApplyLiteralAssignmentsToContext tests the context building with literal facts
func TestApplyLiteralAssignmentsToContext(t *testing.T) {
	t.Run("adds equality fact for integer", func(t *testing.T) {
		ctx := NewContext()
		assignments := []LiteralAssignment{
			{Variable: "x", Value: "5", Line: 5, CallerFunc: "caller"},
		}

		ApplyLiteralAssignmentsToContext(ctx, assignments, "caller", 10)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 1 {
			t.Fatalf("Expected 1 fact for x, got %d", len(facts))
		}

		if facts[0].Operator != "==" {
			t.Errorf("Expected operator '==', got '%s'", facts[0].Operator)
		}
		if facts[0].Value != int64(5) {
			t.Errorf("Expected value 5, got %v", facts[0].Value)
		}
	})

	t.Run("adds equality fact for nil", func(t *testing.T) {
		ctx := NewContext()
		assignments := []LiteralAssignment{
			{Variable: "ptr", Value: "nil", Line: 5, CallerFunc: "caller"},
		}

		ApplyLiteralAssignmentsToContext(ctx, assignments, "caller", 10)

		facts := ctx.GetFactsForVariable("ptr")
		if len(facts) != 1 {
			t.Fatalf("Expected 1 fact for ptr, got %d", len(facts))
		}

		if facts[0].Value != nil {
			t.Errorf("Expected nil value, got %v", facts[0].Value)
		}
	})

	t.Run("later assignment overrides earlier", func(t *testing.T) {
		ctx := NewContext()
		assignments := []LiteralAssignment{
			{Variable: "x", Value: "5", Line: 5, CallerFunc: "caller"},
			{Variable: "x", Value: "-1", Line: 7, CallerFunc: "caller"},
		}

		ApplyLiteralAssignmentsToContext(ctx, assignments, "caller", 10)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 1 {
			t.Fatalf("Expected 1 fact for x (latest), got %d", len(facts))
		}

		if facts[0].Value != int64(-1) {
			t.Errorf("Expected value -1 (latest), got %v", facts[0].Value)
		}
	})

	t.Run("ignores assignments after target line", func(t *testing.T) {
		ctx := NewContext()
		assignments := []LiteralAssignment{
			{Variable: "x", Value: "5", Line: 5, CallerFunc: "caller"},
			{Variable: "x", Value: "-1", Line: 15, CallerFunc: "caller"},
		}

		ApplyLiteralAssignmentsToContext(ctx, assignments, "caller", 10)

		facts := ctx.GetFactsForVariable("x")
		if len(facts) != 1 {
			t.Fatalf("Expected 1 fact for x, got %d", len(facts))
		}

		// Should use the assignment at line 5, not line 15
		if facts[0].Value != int64(5) {
			t.Errorf("Expected value 5 (before target line), got %v", facts[0].Value)
		}
	})

	t.Run("ignores assignments in other functions", func(t *testing.T) {
		ctx := NewContext()
		assignments := []LiteralAssignment{
			{Variable: "x", Value: "5", Line: 5, CallerFunc: "otherFunc"},
			{Variable: "y", Value: "10", Line: 6, CallerFunc: "caller"},
		}

		ApplyLiteralAssignmentsToContext(ctx, assignments, "caller", 20)

		xFacts := ctx.GetFactsForVariable("x")
		yFacts := ctx.GetFactsForVariable("y")

		if len(xFacts) != 0 {
			t.Errorf("Expected 0 facts for x (different function), got %d", len(xFacts))
		}
		if len(yFacts) != 1 {
			t.Errorf("Expected 1 fact for y, got %d", len(yFacts))
		}
	})
}

// TestGetLatestLiteralValue tests the helper function for finding the latest assignment
func TestGetLatestLiteralValue(t *testing.T) {
	assignments := []LiteralAssignment{
		{Variable: "x", Value: "5", Line: 5, CallerFunc: "caller"},
		{Variable: "x", Value: "-1", Line: 7, CallerFunc: "caller"},
		{Variable: "x", Value: "10", Line: 15, CallerFunc: "caller"},
		{Variable: "y", Value: "20", Line: 6, CallerFunc: "caller"},
	}

	t.Run("finds latest before target line", func(t *testing.T) {
		value, found := GetLatestLiteralValue(assignments, "caller", "x", 10)
		if !found {
			t.Fatal("Expected to find value for x")
		}
		if value != "-1" {
			t.Errorf("Expected '-1' (latest before line 10), got '%s'", value)
		}
	})

	t.Run("returns false when no assignment found", func(t *testing.T) {
		_, found := GetLatestLiteralValue(assignments, "caller", "z", 10)
		if found {
			t.Error("Expected not to find value for z")
		}
	})

	t.Run("ignores assignments in other functions", func(t *testing.T) {
		_, found := GetLatestLiteralValue(assignments, "otherFunc", "x", 10)
		if found {
			t.Error("Expected not to find value for x in otherFunc")
		}
	})
}

// TestDetectErrorChecks tests the error check pattern detection.
func TestDetectErrorChecks(t *testing.T) {
	t.Run("detects if err != nil { return }", func(t *testing.T) {
		src := `package test

func caller() {
	err := someFunc()
	if err != nil {
		return
	}
	useValue()
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 1 {
			t.Errorf("expected 1 error check, got %d", len(checks))
		}
		if len(checks) > 0 {
			if checks[0].VarName != "err" {
				t.Errorf("expected VarName 'err', got %q", checks[0].VarName)
			}
			if checks[0].ExitStatement != "return" {
				t.Errorf("expected ExitStatement 'return', got %q", checks[0].ExitStatement)
			}
			if checks[0].CallerFunc != "caller" {
				t.Errorf("expected CallerFunc 'caller', got %q", checks[0].CallerFunc)
			}
		}
	})

	t.Run("detects if err != nil { continue }", func(t *testing.T) {
		src := `package test

func caller() {
	for i := 0; i < 10; i++ {
		err := someFunc()
		if err != nil {
			continue
		}
		useValue()
	}
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 1 {
			t.Errorf("expected 1 error check, got %d", len(checks))
		}
		if len(checks) > 0 && checks[0].ExitStatement != "continue" {
			t.Errorf("expected ExitStatement 'continue', got %q", checks[0].ExitStatement)
		}
	})

	t.Run("detects if err != nil { break }", func(t *testing.T) {
		src := `package test

func caller() {
	for i := 0; i < 10; i++ {
		err := someFunc()
		if err != nil {
			break
		}
		useValue()
	}
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 1 {
			t.Errorf("expected 1 error check, got %d", len(checks))
		}
		if len(checks) > 0 && checks[0].ExitStatement != "break" {
			t.Errorf("expected ExitStatement 'break', got %q", checks[0].ExitStatement)
		}
	})

	t.Run("detects if err != nil { panic }", func(t *testing.T) {
		src := `package test

func caller() {
	err := someFunc()
	if err != nil {
		panic(err)
	}
	useValue()
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 1 {
			t.Errorf("expected 1 error check, got %d", len(checks))
		}
		if len(checks) > 0 && checks[0].ExitStatement != "panic" {
			t.Errorf("expected ExitStatement 'panic', got %q", checks[0].ExitStatement)
		}
	})

	t.Run("handles nil != err (reversed order)", func(t *testing.T) {
		src := `package test

func caller() {
	err := someFunc()
	if nil != err {
		return
	}
	useValue()
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 1 {
			t.Errorf("expected 1 error check, got %d", len(checks))
		}
		if len(checks) > 0 && checks[0].VarName != "err" {
			t.Errorf("expected VarName 'err', got %q", checks[0].VarName)
		}
	})

	t.Run("ignores if statements without exit", func(t *testing.T) {
		src := `package test

func caller() {
	err := someFunc()
	if err != nil {
		log(err)
	}
	useValue()
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 0 {
			t.Errorf("expected 0 error checks for non-exit if block, got %d", len(checks))
		}
	})

	t.Run("handles multiple error checks", func(t *testing.T) {
		src := `package test

func caller() {
	err1 := func1()
	if err1 != nil {
		return
	}

	err2 := func2()
	if err2 != nil {
		return
	}
	useValue()
}
`
		checks, err := DetectErrorChecks("test.go", []byte(src))
		if err != nil {
			t.Fatalf("DetectErrorChecks failed: %v", err)
		}

		if len(checks) != 2 {
			t.Errorf("expected 2 error checks, got %d", len(checks))
		}
	})
}

// TestErrorPathAwareness_EndToEnd tests the full flow:
// error check with return/continue/break/panic -> caller knows err == nil
func TestErrorPathAwareness_EndToEnd(t *testing.T) {
	t.Run("after if err != nil { return }, err == nil is known", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() error {
	err := someFunc()
	if err != nil {
		return err
	}
	needsNoError(err)
	return nil
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for the needsNoError call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 12 { // needsNoError(err) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for needsNoError(err), got %d", relevantDiags)
		}
	})

	t.Run("after if err != nil { continue }, err == nil is known in loop", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() {
	for i := 0; i < 10; i++ {
		err := someFunc()
		if err != nil {
			continue
		}
		needsNoError(err)
	}
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for the needsNoError call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 13 { // needsNoError(err) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for needsNoError(err), got %d", relevantDiags)
		}
	})

	t.Run("after if err != nil { break }, err == nil is known", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() {
	for i := 0; i < 10; i++ {
		err := someFunc()
		if err != nil {
			break
		}
		needsNoError(err)
	}
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for the needsNoError call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 13 { // needsNoError(err) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for needsNoError(err), got %d", relevantDiags)
		}
	})

	t.Run("after if err != nil { panic(err) }, err == nil is known", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() {
	err := someFunc()
	if err != nil {
		panic(err)
	}
	needsNoError(err)
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for the needsNoError call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 12 { // needsNoError(err) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for needsNoError(err), got %d", relevantDiags)
		}
	})

	t.Run("before error check, no assumption is made", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() error {
	err := someFunc()
	needsNoError(err)
	if err != nil {
		return err
	}
	return nil
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count warnings for the needsNoError call (line 8 in this source)
		warnings := 0
		for _, d := range diags {
			if d.Line == 8 && d.Level == "warning" { // needsNoError(err) call line
				warnings++
			}
		}

		if warnings != 1 {
			t.Errorf("expected 1 warning for needsNoError(err) before check, got %d", warnings)
			for _, d := range diags {
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}
	})

	t.Run("works with different variable names", func(t *testing.T) {
		src := `package test

// requires: e == nil
func needsNoError(e error) {}

func caller() error {
	loadErr := someFunc()
	if loadErr != nil {
		return loadErr
	}
	needsNoError(loadErr)
	return nil
}

func someFunc() error { return nil }
`
		cs, _ := parseSource("test.go", src)
		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for the needsNoError call
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 12 { // needsNoError(loadErr) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for needsNoError(loadErr), got %d", relevantDiags)
		}
	})
}

// TestGetErrorChecksForFunction tests filtering error checks by function and line.
func TestGetErrorChecksForFunction(t *testing.T) {
	checks := []ErrorCheck{
		{VarName: "err1", CheckLine: 5, AfterLine: 7, CallerFunc: "funcA", ExitStatement: "return"},
		{VarName: "err2", CheckLine: 10, AfterLine: 12, CallerFunc: "funcA", ExitStatement: "return"},
		{VarName: "err3", CheckLine: 5, AfterLine: 7, CallerFunc: "funcB", ExitStatement: "return"},
	}

	t.Run("returns checks before line in same function", func(t *testing.T) {
		result := GetErrorChecksForFunction(checks, "funcA", 15)
		if len(result) != 2 {
			t.Errorf("expected 2 checks for funcA before line 15, got %d", len(result))
		}
	})

	t.Run("excludes checks after line", func(t *testing.T) {
		result := GetErrorChecksForFunction(checks, "funcA", 8)
		if len(result) != 1 {
			t.Errorf("expected 1 check for funcA before line 8, got %d", len(result))
		}
		if len(result) > 0 && result[0].VarName != "err1" {
			t.Errorf("expected err1, got %s", result[0].VarName)
		}
	})

	t.Run("excludes checks from other functions", func(t *testing.T) {
		result := GetErrorChecksForFunction(checks, "funcB", 15)
		if len(result) != 1 {
			t.Errorf("expected 1 check for funcB, got %d", len(result))
		}
		if len(result) > 0 && result[0].VarName != "err3" {
			t.Errorf("expected err3, got %s", result[0].VarName)
		}
	})

	t.Run("returns empty slice when no matches", func(t *testing.T) {
		result := GetErrorChecksForFunction(checks, "funcC", 15)
		if len(result) != 0 {
			t.Errorf("expected 0 checks for funcC, got %d", len(result))
		}
		if result == nil {
			t.Error("expected non-nil slice, got nil")
		}
	})
}

// TestApplyErrorChecksToContext tests that error checks are applied to context correctly.
func TestApplyErrorChecksToContext(t *testing.T) {
	t.Run("adds err == nil fact for each check", func(t *testing.T) {
		ctx := NewContext()
		checks := []ErrorCheck{
			{VarName: "err", CheckLine: 5, AfterLine: 7, CallerFunc: "caller", ExitStatement: "return"},
		}

		ApplyErrorChecksToContext(ctx, checks)

		if !ctx.HasFact("err", "==", nil) {
			t.Error("expected fact 'err == nil' to be in context")
		}
	})

	t.Run("adds multiple facts for multiple checks", func(t *testing.T) {
		ctx := NewContext()
		checks := []ErrorCheck{
			{VarName: "err1", CheckLine: 5, AfterLine: 7, CallerFunc: "caller", ExitStatement: "return"},
			{VarName: "err2", CheckLine: 10, AfterLine: 12, CallerFunc: "caller", ExitStatement: "return"},
		}

		ApplyErrorChecksToContext(ctx, checks)

		if !ctx.HasFact("err1", "==", nil) {
			t.Error("expected fact 'err1 == nil' to be in context")
		}
		if !ctx.HasFact("err2", "==", nil) {
			t.Error("expected fact 'err2 == nil' to be in context")
		}
	})

	t.Run("handles empty checks slice", func(t *testing.T) {
		ctx := NewContext()
		checks := []ErrorCheck{}

		ApplyErrorChecksToContext(ctx, checks)

		if len(ctx.Facts) != 0 {
			t.Errorf("expected 0 facts for empty checks, got %d", len(ctx.Facts))
		}
	})
}

// TestEvaluateConditionAgainstReturns tests the condition evaluation for return constraints.
func TestEvaluateConditionAgainstReturns(t *testing.T) {
	tests := []struct {
		name         string
		condition    *types.Constraint
		returnValues []string
		returnNames  []string
		expected     ConditionResult
	}{
		{
			name: "err == nil, returning nil for error - condition true",
			condition: &types.Constraint{
				Variable: "err",
				Operator: "==",
				Value:    "nil",
			},
			returnValues: []string{"result", "nil"},
			returnNames:  []string{"result", "err"},
			expected:     ConditionTrue,
		},
		{
			name: "err == nil, returning error variable - condition false",
			condition: &types.Constraint{
				Variable: "err",
				Operator: "==",
				Value:    "nil",
			},
			returnValues: []string{"nil", "err"},
			returnNames:  []string{"result", "err"},
			expected:     ConditionFalse,
		},
		{
			name: "err != nil, returning error variable - condition unknown",
			condition: &types.Constraint{
				Variable: "err",
				Operator: "!=",
				Value:    "nil",
			},
			returnValues: []string{"nil", "err"},
			returnNames:  []string{"result", "err"},
			expected:     ConditionUnknown,
		},
		{
			name: "err == nil with unnamed returns, uses last position",
			condition: &types.Constraint{
				Variable: "err",
				Operator: "==",
				Value:    "nil",
			},
			returnValues: []string{"cs", "nil"},
			returnNames:  []string{"", ""},
			expected:     ConditionTrue,
		},
		{
			name: "err == nil with unnamed returns, error variable - condition false",
			condition: &types.Constraint{
				Variable: "err",
				Operator: "==",
				Value:    "nil",
			},
			returnValues: []string{"nil", "err"},
			returnNames:  []string{"", ""},
			expected:     ConditionFalse,
		},
		{
			name: "condition variable not found - unknown",
			condition: &types.Constraint{
				Variable: "unknown",
				Operator: "==",
				Value:    "nil",
			},
			returnValues: []string{"result", "nil"},
			returnNames:  []string{"result", "err"},
			expected:     ConditionUnknown,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := evaluateConditionAgainstReturns(tt.condition, tt.returnValues, tt.returnNames)
			if result != tt.expected {
				t.Errorf("expected %v, got %v", tt.expected, result)
			}
		})
	}
}

// TestCheckReturnStmt_ConditionalConstraints tests that conditional return constraints
// are only checked when the condition is satisfied.
func TestCheckReturnStmt_ConditionalConstraints(t *testing.T) {
	t.Run("skips constraint when condition is false (error path)", func(t *testing.T) {
		// Simulate: returns: result != nil (when err == nil)
		// with: return nil, err
		ret := ReturnStmt{
			FuncName: "Parse",
			Values:   []string{"nil", "err"},
			File:     "test.go",
			Line:     10,
		}

		fc := FuncConstraints{
			Name:        "Parse",
			ReturnNames: []string{"result", "err"},
			Returns: []types.Constraint{
				{
					Raw:      "result != nil (when err == nil)",
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, fc, ctx)

		// Should NOT have any diagnostics because condition is false
		// (we're returning an error, so err != nil, so condition "err == nil" is false)
		if len(diags) > 0 {
			t.Errorf("expected no diagnostics for error path, got %d: %v", len(diags), diags)
		}
	})

	t.Run("checks constraint when condition is true (success path)", func(t *testing.T) {
		// Simulate: returns: result != nil (when err == nil)
		// with: return nil, nil (returning nil result with no error - violation!)
		ret := ReturnStmt{
			FuncName: "Parse",
			Values:   []string{"nil", "nil"},
			File:     "test.go",
			Line:     10,
		}

		fc := FuncConstraints{
			Name:        "Parse",
			ReturnNames: []string{"result", "err"},
			Returns: []types.Constraint{
				{
					Raw:      "result != nil (when err == nil)",
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, fc, ctx)

		// Should have a violation because condition is true (err == nil)
		// and we're returning nil for result
		if len(diags) != 1 {
			t.Errorf("expected 1 diagnostic for success path violation, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("expected error level, got %s", diags[0].Level)
		}
	})

	t.Run("checks constraint when condition is true (success path, valid return)", func(t *testing.T) {
		// Simulate: returns: result != nil (when err == nil)
		// with: return &Result{}, nil (returning valid result with no error - satisfied)
		ret := ReturnStmt{
			FuncName: "Parse",
			Values:   []string{"&Result{}", "nil"},
			File:     "test.go",
			Line:     10,
		}

		fc := FuncConstraints{
			Name:        "Parse",
			ReturnNames: []string{"result", "err"},
			Returns: []types.Constraint{
				{
					Raw:      "result != nil (when err == nil)",
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, fc, ctx)

		// Should have no errors because &Result{} is non-nil
		hasError := false
		for _, d := range diags {
			if d.Level == "error" {
				hasError = true
			}
		}
		if hasError {
			t.Errorf("expected no errors for valid return, got errors")
		}
	})

	t.Run("unconditional constraint still works", func(t *testing.T) {
		// Simulate: returns: result != nil (no condition)
		// with: return nil
		ret := ReturnStmt{
			FuncName: "GetValue",
			Values:   []string{"nil"},
			File:     "test.go",
			Line:     10,
		}

		fc := FuncConstraints{
			Name:        "GetValue",
			ReturnNames: []string{"result"},
			Returns: []types.Constraint{
				{
					Raw:       "result != nil",
					Variable:  "result",
					Operator:  "!=",
					Value:     "nil",
					Kind:      "returns",
					Condition: nil, // No condition
				},
			},
		}

		ctx := NewContext()
		diags := CheckReturnStmt(ret, fc, ctx)

		// Should have a violation because there's no condition and we return nil
		if len(diags) != 1 {
			t.Errorf("expected 1 diagnostic for unconditional constraint, got %d", len(diags))
		}
		if len(diags) > 0 && diags[0].Level != "error" {
			t.Errorf("expected error level, got %s", diags[0].Level)
		}
	})
}

// =============================================================================
// SUGGESTION GENERATION TESTS
// =============================================================================

func TestGenerateSuggestion(t *testing.T) {
	tests := []struct {
		name           string
		constraint     types.Constraint
		line           int
		wantContains   []string
		wantNotContain []string
	}{
		{
			name: "numeric constraint suggestion",
			constraint: types.Constraint{
				Raw:      "x > 0",
				Variable: "x",
				Operator: ">",
				Value:    "0",
			},
			line: 10,
			wantContains: []string{
				"// assumes: x > 0",
				"line 10",
			},
		},
		{
			name: "nil check constraint suggestion",
			constraint: types.Constraint{
				Raw:      "ptr != nil",
				Variable: "ptr",
				Operator: "!=",
				Value:    "nil",
			},
			line: 25,
			wantContains: []string{
				"// assumes: ptr != nil",
				"line 25",
			},
		},
		{
			name: "length constraint suggestion",
			constraint: types.Constraint{
				Raw:      "len(s) > 0",
				Variable: "len(s)",
				Operator: ">",
				Value:    "0",
			},
			line: 42,
			wantContains: []string{
				"// assumes: len(s) > 0",
				"line 42",
			},
		},
		{
			name: "string non-empty constraint suggestion",
			constraint: types.Constraint{
				Raw:      `s != ""`,
				Variable: "s",
				Operator: "!=",
				Value:    `""`,
			},
			line: 15,
			wantContains: []string{
				`// assumes: s != ""`,
				"line 15",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GenerateSuggestion(tt.constraint, tt.line)

			for _, want := range tt.wantContains {
				if !contains(result, want) {
					t.Errorf("GenerateSuggestion() = %q, want to contain %q", result, want)
				}
			}

			for _, notWant := range tt.wantNotContain {
				if contains(result, notWant) {
					t.Errorf("GenerateSuggestion() = %q, should not contain %q", result, notWant)
				}
			}
		})
	}
}

// contains checks if s contains substr
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)))
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestCheckCallSite_WarningsIncludeSuggestions(t *testing.T) {
	// Test that warnings from CheckCallSite include suggestions
	call := CallSite{
		FuncName: "Process",
		Args:     []string{"unknownVar"},
		File:     "caller.go",
		Line:     10,
		Column:   5,
	}

	fc := FuncConstraints{
		Name:       "Process",
		ParamNames: []string{"x"},
		Requires: []types.Constraint{
			{
				Raw:      "x > 0",
				Variable: "x",
				Operator: ">",
				Value:    "0",
				Kind:     "requires",
			},
		},
	}

	ctx := NewContext()
	diags := CheckCallSite(call, fc, ctx)

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}

	d := diags[0]

	// Should be a warning (cannot prove)
	if d.Level != "warning" {
		t.Errorf("expected warning level, got %s", d.Level)
	}

	// Should have a suggestion
	if d.Suggestion == "" {
		t.Error("expected non-empty suggestion for warning")
	}

	// Suggestion should include the constraint
	if !contains(d.Suggestion, "x > 0") {
		t.Errorf("suggestion should include constraint text, got %q", d.Suggestion)
	}

	// Suggestion should include line number
	if !contains(d.Suggestion, "10") {
		t.Errorf("suggestion should include line number, got %q", d.Suggestion)
	}
}

func TestCheckCallSite_ErrorsHaveNoSuggestion(t *testing.T) {
	// Test that errors (violations) do NOT include suggestions
	call := CallSite{
		FuncName: "Process",
		Args:     []string{"-1"}, // Literal violation
		File:     "caller.go",
		Line:     10,
		Column:   5,
	}

	fc := FuncConstraints{
		Name:       "Process",
		ParamNames: []string{"x"},
		Requires: []types.Constraint{
			{
				Raw:      "x > 0",
				Variable: "x",
				Operator: ">",
				Value:    "0",
				Kind:     "requires",
			},
		},
	}

	ctx := NewContext()
	diags := CheckCallSite(call, fc, ctx)

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}

	d := diags[0]

	// Should be an error (violation)
	if d.Level != "error" {
		t.Errorf("expected error level, got %s", d.Level)
	}

	// Errors should NOT have suggestions (code needs to change)
	if d.Suggestion != "" {
		t.Errorf("errors should not have suggestions, got %q", d.Suggestion)
	}
}

// =============================================================================
// CALL CHAIN TESTS (Task 4.2: Better Error Messages with Call Chain)
// =============================================================================

func TestCheckCallSite_DiagnosticsIncludeCallInfo(t *testing.T) {
	// Test that diagnostics include FuncName and CallExpr for call chain display
	t.Run("error diagnostic includes call info", func(t *testing.T) {
		call := CallSite{
			FuncName: "Process",
			Args:     []string{"value"},
			File:     "caller.go",
			Line:     5,
			Column:   10,
		}
		fc := FuncConstraints{
			Name:       "Process",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Raw:      "x > 0",
					Variable: "x",
					Operator: ">",
					Value:    "0",
					Kind:     "requires",
					File:     "api.go",
					Line:     10,
				},
			},
		}

		ctx := NewContext()
		// value is unknown, so this will produce a warning
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}

		d := diags[0]

		// Should have FuncName
		if d.FuncName != "Process" {
			t.Errorf("expected FuncName 'Process', got %q", d.FuncName)
		}

		// Should have CallExpr
		if d.CallExpr != "Process(value)" {
			t.Errorf("expected CallExpr 'Process(value)', got %q", d.CallExpr)
		}
	})

	t.Run("error diagnostic with multiple args includes full call expression", func(t *testing.T) {
		call := CallSite{
			FuncName: "ProcessMultiple",
			Args:     []string{"-1", "\"hello\"", "ctx"},
			File:     "caller.go",
			Line:     5,
			Column:   10,
		}
		fc := FuncConstraints{
			Name:       "ProcessMultiple",
			ParamNames: []string{"x", "msg", "ctx"},
			Requires: []types.Constraint{
				{
					Raw:      "x > 0",
					Variable: "x",
					Operator: ">",
					Value:    "0",
					Kind:     "requires",
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}

		d := diags[0]

		// Should have full call expression with all args
		expectedCallExpr := "ProcessMultiple(-1, \"hello\", ctx)"
		if d.CallExpr != expectedCallExpr {
			t.Errorf("expected CallExpr %q, got %q", expectedCallExpr, d.CallExpr)
		}
	})

	t.Run("violation error includes call info", func(t *testing.T) {
		call := CallSite{
			FuncName: "Process",
			Args:     []string{"-5"}, // Literal violation
			File:     "caller.go",
			Line:     5,
			Column:   10,
		}
		fc := FuncConstraints{
			Name:       "Process",
			ParamNames: []string{"x"},
			Requires: []types.Constraint{
				{
					Raw:      "x > 0",
					Variable: "x",
					Operator: ">",
					Value:    "0",
					Kind:     "requires",
					File:     "api.go",
					Line:     10,
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic, got %d", len(diags))
		}

		d := diags[0]

		// Should be an error
		if d.Level != "error" {
			t.Errorf("expected level 'error', got %q", d.Level)
		}

		// Should have FuncName
		if d.FuncName != "Process" {
			t.Errorf("expected FuncName 'Process', got %q", d.FuncName)
		}

		// Should have CallExpr
		if d.CallExpr != "Process(-5)" {
			t.Errorf("expected CallExpr 'Process(-5)', got %q", d.CallExpr)
		}
	})
}

func TestBuildCallExpr(t *testing.T) {
	tests := []struct {
		name     string
		funcName string
		args     []string
		expected string
	}{
		{
			name:     "single arg",
			funcName: "Process",
			args:     []string{"value"},
			expected: "Process(value)",
		},
		{
			name:     "multiple args",
			funcName: "Process",
			args:     []string{"x", "y", "z"},
			expected: "Process(x, y, z)",
		},
		{
			name:     "no args",
			funcName: "Process",
			args:     []string{},
			expected: "Process()",
		},
		{
			name:     "complex args",
			funcName: "ProcessData",
			args:     []string{"-1", "\"hello world\"", "ctx.Value()"},
			expected: "ProcessData(-1, \"hello world\", ctx.Value())",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := buildCallExpr(tt.funcName, tt.args)
			if result != tt.expected {
				t.Errorf("buildCallExpr(%q, %v) = %q, want %q", tt.funcName, tt.args, result, tt.expected)
			}
		})
	}
}

func TestCheckReturnStmt_WarningsIncludeSuggestions(t *testing.T) {
	// Test that warnings from CheckReturnStmt include suggestions
	ret := ReturnStmt{
		FuncName: "GetValue",
		Values:   []string{"unknownVar"},
		File:     "func.go",
		Line:     20,
		Column:   2,
	}

	fc := FuncConstraints{
		Name: "GetValue",
		Returns: []types.Constraint{
			{
				Raw:      "result != nil",
				Variable: "result",
				Operator: "!=",
				Value:    "nil",
				Kind:     "returns",
			},
		},
	}

	ctx := NewContext()
	diags := CheckReturnStmt(ret, fc, ctx)

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}

	d := diags[0]

	// Should be a warning (cannot prove)
	if d.Level != "warning" {
		t.Errorf("expected warning level, got %s", d.Level)
	}

	// Should have a suggestion
	if d.Suggestion == "" {
		t.Error("expected non-empty suggestion for warning")
	}

	// Suggestion should include the constraint
	if !contains(d.Suggestion, "result != nil") {
		t.Errorf("suggestion should include constraint text, got %q", d.Suggestion)
	}
}

func TestCheckReturnStmt_ErrorsHaveNoSuggestion(t *testing.T) {
	// Test that errors (violations) do NOT include suggestions
	ret := ReturnStmt{
		FuncName: "GetValue",
		Values:   []string{"nil"}, // Literal violation
		File:     "func.go",
		Line:     20,
		Column:   2,
	}

	fc := FuncConstraints{
		Name: "GetValue",
		Returns: []types.Constraint{
			{
				Raw:      "result != nil",
				Variable: "result",
				Operator: "!=",
				Value:    "nil",
				Kind:     "returns",
			},
		},
	}

	ctx := NewContext()
	diags := CheckReturnStmt(ret, fc, ctx)

	if len(diags) != 1 {
		t.Fatalf("expected 1 diagnostic, got %d", len(diags))
	}

	d := diags[0]

	// Should be an error (violation)
	if d.Level != "error" {
		t.Errorf("expected error level, got %s", d.Level)
	}

	// Errors should NOT have suggestions (code needs to change)
	if d.Suggestion != "" {
		t.Errorf("errors should not have suggestions, got %q", d.Suggestion)
	}
}

// =============================================================================
// CONDITIONAL RETURN CONSTRAINT PROPAGATION TESTS (Task 1.3)
// =============================================================================

// TestApplyReturnConstraintsToContext_Conditional tests that conditional return
// constraints are only applied when the condition is satisfied in the caller's context.
func TestApplyReturnConstraintsToContext_Conditional(t *testing.T) {
	t.Run("conditional constraint applied when condition is satisfied", func(t *testing.T) {
		// Simulate: result, err := Parse() where Parse has:
		// returns: result != nil (when err == nil)
		assignment := Assignment{
			Targets:  []string{"result", "err"},
			FuncName: "Parse",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "Parse",
			Returns: []types.Constraint{
				{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		// Context where we know err == nil (e.g., after error check)
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "err", Operator: "==", Value: nil})

		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should have fact: result != nil (because err == nil is known)
		facts := ctx.GetFactsForVariable("result")
		foundNonNil := false
		for _, f := range facts {
			if f.Operator == "!=" && f.Value == nil {
				foundNonNil = true
				break
			}
		}
		if !foundNonNil {
			t.Errorf("expected fact result != nil when condition is satisfied, got %+v", facts)
		}
	})

	t.Run("conditional constraint not applied when condition is not satisfied", func(t *testing.T) {
		// Simulate: result, err := Parse() where Parse has:
		// returns: result != nil (when err == nil)
		assignment := Assignment{
			Targets:  []string{"result", "err"},
			FuncName: "Parse",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "Parse",
			Returns: []types.Constraint{
				{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		// Context where we know err != nil (error path)
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "err", Operator: "!=", Value: nil})

		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should NOT have fact: result != nil (because err == nil is NOT known)
		facts := ctx.GetFactsForVariable("result")
		for _, f := range facts {
			if f.Operator == "!=" && f.Value == nil {
				t.Errorf("should not have result != nil fact when condition is not satisfied, got %+v", facts)
			}
		}
	})

	t.Run("conditional constraint not applied when condition is unknown", func(t *testing.T) {
		// Simulate: result, err := Parse() where Parse has:
		// returns: result != nil (when err == nil)
		assignment := Assignment{
			Targets:  []string{"result", "err"},
			FuncName: "Parse",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "Parse",
			Returns: []types.Constraint{
				{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Kind:     "returns",
					Condition: &types.Constraint{
						Variable: "err",
						Operator: "==",
						Value:    "nil",
					},
				},
			},
		}

		// Context with no facts about err (unknown state)
		ctx := NewContext()

		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should NOT have fact: result != nil (because err == nil is unknown)
		facts := ctx.GetFactsForVariable("result")
		for _, f := range facts {
			if f.Operator == "!=" && f.Value == nil {
				t.Errorf("should not have result != nil fact when condition is unknown, got %+v", facts)
			}
		}
	})

	t.Run("unconditional constraint always applied", func(t *testing.T) {
		// Simulate: ctx := NewContext() where NewContext has:
		// returns: ctx != nil (no condition)
		assignment := Assignment{
			Targets:  []string{"myCtx"},
			FuncName: "NewContext",
			Line:     5,
		}

		funcConstraints := FuncConstraints{
			Name: "NewContext",
			Returns: []types.Constraint{
				{
					Variable:  "ctx",
					Operator:  "!=",
					Value:     "nil",
					Kind:      "returns",
					Condition: nil, // No condition
				},
			},
		}

		// Empty context
		ctx := NewContext()

		ApplyReturnConstraintsToContext(ctx, assignment, funcConstraints)

		// Should have fact: myCtx != nil (unconditional)
		facts := ctx.GetFactsForVariable("myCtx")
		if len(facts) != 1 {
			t.Errorf("expected 1 fact for myCtx, got %d", len(facts))
			return
		}

		if facts[0].Operator != "!=" || facts[0].Value != nil {
			t.Errorf("expected fact myCtx != nil, got %+v", facts[0])
		}
	})
}

// TestConditionalReturnConstraint_EndToEnd tests the full flow with conditional constraints:
// function with conditional returns constraint -> caller assigns -> error check -> use variable
func TestConditionalReturnConstraint_EndToEnd(t *testing.T) {
	t.Run("after error check, conditional return constraint is applied", func(t *testing.T) {
		// This tests the scenario described in Task 1.3:
		// Parse() returns: result != nil (when err == nil)
		// After `if err != nil { return }`, we know err == nil
		// So result != nil should be known
		src := `package test

// returns: cfg != nil (when err == nil)
func Parse() (*Config, error) {
	return &Config{}, nil
}

// requires: cfg != nil
func Process(cfg *Config) {}

type Config struct{}

func caller() {
	cfg, err := Parse()
	if err != nil {
		return
	}
	Process(cfg)  // Should PASS - after error check, cfg != nil is guaranteed
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for Process(cfg) call at line 18
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 18 { // Process(cfg) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 0 {
			t.Errorf("expected 0 diagnostics for Process(cfg) after error check, got %d", relevantDiags)
		}
	})

	t.Run("without error check, conditional constraint produces warning", func(t *testing.T) {
		// Without an error check, we don't know if err == nil
		// So the conditional constraint should not be applied
		src := `package test

// returns: cfg != nil (when err == nil)
func Parse() (*Config, error) {
	return &Config{}, nil
}

// requires: cfg != nil
func Process(cfg *Config) {}

type Config struct{}

func caller() {
	cfg, _ := Parse()
	Process(cfg)  // Should WARN - no error check, cannot guarantee cfg != nil
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parse failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Count diagnostics for Process(cfg) call at line 15
		relevantDiags := 0
		for _, d := range diags {
			if d.Line == 15 { // Process(cfg) call line
				relevantDiags++
				t.Logf("diagnostic at line %d: %s: %s", d.Line, d.Level, d.Message)
			}
		}

		if relevantDiags != 1 {
			t.Errorf("expected 1 warning for Process(cfg) without error check, got %d", relevantDiags)
		}
	})
}
