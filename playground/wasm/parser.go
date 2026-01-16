//go:build js && wasm

package main

import (
	"fmt"
	"regexp"
	"strings"
)

// Constraint represents a parsed constraint comment
type Constraint struct {
	Kind     string `json:"kind"`               // "requires", "returns", "assumes"
	Raw      string `json:"raw"`                // "x > 0"
	Variable string `json:"variable,omitempty"` // "x"
	Operator string `json:"operator,omitempty"` // ">"
	Value    string `json:"value,omitempty"`    // "0"
	Line     int    `json:"line"`
	Valid    bool   `json:"valid"`
	Error    string `json:"error,omitempty"`
}

// Constraint kinds
const (
	KindRequires = "requires"
	KindReturns  = "returns"
	KindAssumes  = "assumes"
)

// Regex patterns for parsing constraints
var (
	// Matches constraint comments: // requires: expr, // returns: expr, // assumes: expr
	constraintCommentRe = regexp.MustCompile(`(?m)^\s*//\s*(requires|returns|assumes):\s*(.+?)\s*$`)

	// Matches a simple comparison: variable op value
	// Examples: x > 0, len(s) >= 1, result != nil
	simpleComparisonRe = regexp.MustCompile(`^([a-zA-Z_][a-zA-Z0-9_]*(?:\([^)]*\))?)\s*(>=|<=|==|!=|>|<)\s*(.+)$`)

	// Matches valid operators
	validOperators = map[string]bool{
		">":  true,
		"<":  true,
		">=": true,
		"<=": true,
		"==": true,
		"!=": true,
	}

	// Matches valid values: numbers, nil, empty string, identifiers, function calls
	validValueRe = regexp.MustCompile(`^(-?\d+(\.\d+)?|nil|""|"[^"]*"|true|false|[a-zA-Z_][a-zA-Z0-9_]*(\([^)]*\))?)$`)

	// Matches valid variable/expression: identifier or function call like len(x)
	validVariableRe = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\([^)]*\))?$`)
)

// ParseConstraints extracts constraint comments from Go source code
// Uses regex to find // requires:, // returns:, // assumes: comments
func ParseConstraints(code string) []Constraint {
	var constraints []Constraint

	lines := strings.Split(code, "\n")
	for lineNum, line := range lines {
		matches := constraintCommentRe.FindStringSubmatch(line)
		if matches == nil {
			continue
		}

		kind := matches[1]
		raw := strings.TrimSpace(matches[2])

		constraint := Constraint{
			Kind: kind,
			Raw:  raw,
			Line: lineNum + 1, // 1-indexed line numbers
		}

		// Try to parse the constraint expression
		variable, operator, value, err := ParseConstraintExpr(raw)
		if err != nil {
			constraint.Valid = false
			constraint.Error = err.Error()
		} else {
			constraint.Variable = variable
			constraint.Operator = operator
			constraint.Value = value
			constraint.Valid = true
		}

		constraints = append(constraints, constraint)
	}

	return constraints
}

// ValidateConstraint checks if a constraint expression is syntactically valid
// Returns (valid, errorMessage)
func ValidateConstraint(expr string) (bool, string) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false, "constraint expression is empty"
	}

	_, _, _, err := ParseConstraintExpr(expr)
	if err != nil {
		return false, err.Error()
	}

	return true, ""
}

// ParseConstraintExpr parses a single constraint expression
// Expected format: variable operator value
// Examples: x > 0, len(s) >= 1, result != nil
func ParseConstraintExpr(raw string) (variable, operator, value string, err error) {
	raw = strings.TrimSpace(raw)

	// Handle compound expressions with && or ||
	if strings.Contains(raw, "&&") || strings.Contains(raw, "||") {
		// For compound expressions, we validate each part
		var parts []string
		if strings.Contains(raw, "&&") {
			parts = strings.Split(raw, "&&")
		} else {
			parts = strings.Split(raw, "||")
		}

		// Validate each part, but return the first part's parsed values
		// This is a simplification - full compound support would need different structure
		for i, part := range parts {
			part = strings.TrimSpace(part)
			v, o, val, e := parseSingleConstraint(part)
			if e != nil {
				return "", "", "", fmt.Errorf("invalid part %d: %s", i+1, e.Error())
			}
			if i == 0 {
				variable, operator, value = v, o, val
			}
		}
		return variable, operator, value, nil
	}

	return parseSingleConstraint(raw)
}

// parseSingleConstraint parses a single (non-compound) constraint expression
func parseSingleConstraint(raw string) (variable, operator, value string, err error) {
	raw = strings.TrimSpace(raw)

	// Try to match simple comparison pattern
	matches := simpleComparisonRe.FindStringSubmatch(raw)
	if matches == nil {
		return "", "", "", fmt.Errorf("invalid constraint syntax: expected 'variable operator value', got '%s'", raw)
	}

	variable = strings.TrimSpace(matches[1])
	operator = matches[2]
	value = strings.TrimSpace(matches[3])

	// Validate operator
	if !validOperators[operator] {
		return "", "", "", fmt.Errorf("invalid operator '%s': must be one of >, <, >=, <=, ==, !=", operator)
	}

	// Validate variable/expression
	if !validVariableRe.MatchString(variable) {
		return "", "", "", fmt.Errorf("invalid variable '%s': must be an identifier or function call", variable)
	}

	// Validate value
	if !validValueRe.MatchString(value) {
		// Allow more complex expressions like len(x)-1, x.y, etc.
		if !isValidComplexValue(value) {
			return "", "", "", fmt.Errorf("invalid value '%s': must be a number, nil, string literal, boolean, or identifier", value)
		}
	}

	return variable, operator, value, nil
}

// isValidComplexValue checks if a value is a valid complex expression
// Allows: field access (x.y), arithmetic (x+1), negative numbers, etc.
func isValidComplexValue(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}

	// Allow negative numbers
	if regexp.MustCompile(`^-\d+(\.\d+)?$`).MatchString(value) {
		return true
	}

	// Allow field access like x.y.z
	if regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)+$`).MatchString(value) {
		return true
	}

	// Allow simple arithmetic like len(x)-1
	if regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*\([^)]*\)\s*[-+]\s*\d+$`).MatchString(value) {
		return true
	}

	// Allow constants (all caps identifiers)
	if regexp.MustCompile(`^[A-Z_][A-Z0-9_]*$`).MatchString(value) {
		return true
	}

	return false
}
