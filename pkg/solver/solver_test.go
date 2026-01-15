package solver

import (
	"testing"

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
