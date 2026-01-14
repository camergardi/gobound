package parser

import (
	"testing"

	"github.com/gobound/gobound/pkg/types"
)

// TestParseExpressionOperators tests all supported operators.
func TestParseExpressionOperators(t *testing.T) {
	tests := []struct {
		raw      string
		variable string
		operator string
		value    string
	}{
		{"x > 0", "x", ">", "0"},
		{"x < 100", "x", "<", "100"},
		{"x >= 0", "x", ">=", "0"},
		{"x <= 100", "x", "<=", "100"},
		{"x == 5", "x", "==", "5"},
		{"x != 0", "x", "!=", "0"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Variable != tt.variable {
				t.Errorf("variable: expected %q, got %q", tt.variable, c.Variable)
			}
			if c.Operator != tt.operator {
				t.Errorf("operator: expected %q, got %q", tt.operator, c.Operator)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionIntegers tests integer values including negative.
func TestParseExpressionIntegers(t *testing.T) {
	tests := []struct {
		raw   string
		value string
	}{
		{"x > 0", "0"},
		{"x > -5", "-5"},
		{"x > 100", "100"},
		{"x > 999999", "999999"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionStrings tests string literal values.
func TestParseExpressionStrings(t *testing.T) {
	tests := []struct {
		raw   string
		value string
	}{
		{`s != ""`, `""`},
		{`s == "hello"`, `"hello"`},
		{`name != "world"`, `"world"`},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionNil tests nil value.
func TestParseExpressionNil(t *testing.T) {
	tests := []struct {
		raw      string
		variable string
		value    string
	}{
		{"ptr != nil", "ptr", "nil"},
		{"cfg == nil", "cfg", "nil"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Variable != tt.variable {
				t.Errorf("variable: expected %q, got %q", tt.variable, c.Variable)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionLen tests len() expressions.
func TestParseExpressionLen(t *testing.T) {
	tests := []struct {
		raw      string
		variable string
		operator string
		value    string
	}{
		{"len(arr) > 0", "len(arr)", ">", "0"},
		{"len(s) >= 5", "len(s)", ">=", "5"},
		{"len(items) == 0", "len(items)", "==", "0"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Variable != tt.variable {
				t.Errorf("variable: expected %q, got %q", tt.variable, c.Variable)
			}
			if c.Operator != tt.operator {
				t.Errorf("operator: expected %q, got %q", tt.operator, c.Operator)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionCompoundAnd tests compound expressions with &&.
func TestParseExpressionCompoundAnd(t *testing.T) {
	tests := []struct {
		raw           string
		logic         string
		childrenCount int
	}{
		{"x > 0 && x < 100", "&&", 2},
		{"x > 0 && y > 0 && z > 0", "&&", 3},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Logic != tt.logic {
				t.Errorf("logic: expected %q, got %q", tt.logic, c.Logic)
			}
			if len(c.Children) != tt.childrenCount {
				t.Errorf("children count: expected %d, got %d", tt.childrenCount, len(c.Children))
			}
		})
	}
}

// TestParseExpressionCompoundOr tests compound expressions with ||.
func TestParseExpressionCompoundOr(t *testing.T) {
	tests := []struct {
		raw           string
		logic         string
		childrenCount int
	}{
		{"x == 1 || x == 2", "||", 2},
		{"a == 1 || b == 2 || c == 3", "||", 3},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Logic != tt.logic {
				t.Errorf("logic: expected %q, got %q", tt.logic, c.Logic)
			}
			if len(c.Children) != tt.childrenCount {
				t.Errorf("children count: expected %d, got %d", tt.childrenCount, len(c.Children))
			}
		})
	}
}

// TestParseExpressionCompoundChildrenValues tests the values in compound expression children.
func TestParseExpressionCompoundChildrenValues(t *testing.T) {
	c, err := ParseExpression("x > 0 && x < 100")
	if err != nil {
		t.Fatalf("ParseExpression failed: %v", err)
	}

	if len(c.Children) != 2 {
		t.Fatalf("expected 2 children, got %d", len(c.Children))
	}

	// First child: x > 0
	if c.Children[0].Variable != "x" {
		t.Errorf("child[0].Variable: expected 'x', got %q", c.Children[0].Variable)
	}
	if c.Children[0].Operator != ">" {
		t.Errorf("child[0].Operator: expected '>', got %q", c.Children[0].Operator)
	}
	if c.Children[0].Value != "0" {
		t.Errorf("child[0].Value: expected '0', got %q", c.Children[0].Value)
	}

	// Second child: x < 100
	if c.Children[1].Variable != "x" {
		t.Errorf("child[1].Variable: expected 'x', got %q", c.Children[1].Variable)
	}
	if c.Children[1].Operator != "<" {
		t.Errorf("child[1].Operator: expected '<', got %q", c.Children[1].Operator)
	}
	if c.Children[1].Value != "100" {
		t.Errorf("child[1].Value: expected '100', got %q", c.Children[1].Value)
	}
}

// TestParseExpressionErrors tests that invalid expressions return errors.
func TestParseExpressionErrors(t *testing.T) {
	tests := []struct {
		raw  string
		desc string
	}{
		{"", "empty expression"},
		{"x", "no operator"},
		{"> 0", "missing variable"},
		{"x >", "missing value"},
		{"x > 0 && y > 0 || z > 0", "mixing && and ||"},
		{"123 > 0", "invalid variable (number)"},
	}

	for _, tt := range tests {
		t.Run(tt.desc, func(t *testing.T) {
			_, err := ParseExpression(tt.raw)
			if err == nil {
				t.Errorf("expected error for %q (%s), got nil", tt.raw, tt.desc)
			}
		})
	}
}

// TestParseExpressionWhitespace tests that whitespace is handled correctly.
func TestParseExpressionWhitespace(t *testing.T) {
	tests := []struct {
		raw      string
		variable string
		operator string
		value    string
	}{
		{"x>0", "x", ">", "0"},         // No spaces
		{"x > 0", "x", ">", "0"},       // Normal spaces
		{"  x > 0  ", "x", ">", "0"},   // Extra spaces
		{"x  >  0", "x", ">", "0"},     // Extra spaces around operator
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Variable != tt.variable {
				t.Errorf("variable: expected %q, got %q", tt.variable, c.Variable)
			}
			if c.Operator != tt.operator {
				t.Errorf("operator: expected %q, got %q", tt.operator, c.Operator)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestParseExpressionVariableWithDot tests field access in variables.
func TestParseExpressionVariableWithDot(t *testing.T) {
	tests := []struct {
		raw      string
		variable string
	}{
		{"cfg.Value > 0", "cfg.Value"},
		{"user.Name != \"\"", "user.Name"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Variable != tt.variable {
				t.Errorf("variable: expected %q, got %q", tt.variable, c.Variable)
			}
		})
	}
}

// TestParseExpressionVariableReference tests variable reference as value.
func TestParseExpressionVariableReference(t *testing.T) {
	c, err := ParseExpression("x > y")
	if err != nil {
		t.Fatalf("ParseExpression failed: %v", err)
	}
	if c.Variable != "x" {
		t.Errorf("variable: expected 'x', got %q", c.Variable)
	}
	if c.Value != "y" {
		t.Errorf("value: expected 'y', got %q", c.Value)
	}
}

// TestParseExpressionFloats tests floating point values.
func TestParseExpressionFloats(t *testing.T) {
	tests := []struct {
		raw   string
		value string
	}{
		{"x > 0.5", "0.5"},
		{"x >= 3.14", "3.14"},
		{"x < -1.5", "-1.5"},
	}

	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			c, err := ParseExpression(tt.raw)
			if err != nil {
				t.Fatalf("ParseExpression(%q) failed: %v", tt.raw, err)
			}
			if c.Value != tt.value {
				t.Errorf("value: expected %q, got %q", tt.value, c.Value)
			}
		})
	}
}

// TestApplyParsedExpression tests the ApplyParsedExpression helper function.
func TestApplyParsedExpression(t *testing.T) {
	c := &types.Constraint{
		Raw: "x > 0",
	}

	err := ApplyParsedExpression(c)
	if err != nil {
		t.Fatalf("ApplyParsedExpression failed: %v", err)
	}

	if c.Variable != "x" {
		t.Errorf("variable: expected 'x', got %q", c.Variable)
	}
	if c.Operator != ">" {
		t.Errorf("operator: expected '>', got %q", c.Operator)
	}
	if c.Value != "0" {
		t.Errorf("value: expected '0', got %q", c.Value)
	}
}

// TestApplyParsedExpressionCompound tests ApplyParsedExpression with compound expressions.
func TestApplyParsedExpressionCompound(t *testing.T) {
	c := &types.Constraint{
		Raw: "x > 0 && x < 100",
	}

	err := ApplyParsedExpression(c)
	if err != nil {
		t.Fatalf("ApplyParsedExpression failed: %v", err)
	}

	if c.Logic != "&&" {
		t.Errorf("logic: expected '&&', got %q", c.Logic)
	}
	if len(c.Children) != 2 {
		t.Errorf("children count: expected 2, got %d", len(c.Children))
	}
}
