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
