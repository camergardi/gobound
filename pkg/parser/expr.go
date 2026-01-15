package parser

import (
	"fmt"
	"strings"
	"unicode"

	"github.com/gobound/gobound/pkg/types"
)

// operators in order of length (longest first for proper matching)
var operators = []string{">=", "<=", "==", "!=", ">", "<"}

// logicalOperators are checked before comparison operators
var logicalOperators = []string{"&&", "||"}

// ParseExpression parses a raw constraint expression string into its components.
// For simple expressions like "x > 0", it fills Variable, Operator, and Value.
// For compound expressions like "x > 0 && x < 100", it sets Logic and Children.
// For conditional expressions like "x != nil (when err == nil)", it fills Condition.
func ParseExpression(raw string) (*types.Constraint, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, fmt.Errorf("empty constraint expression")
	}

	// Check for conditional pattern: "constraint (when condition)"
	// Do this BEFORE checking for logical operators to avoid confusion
	// Only parse conditionals for simple expressions, not compound ones
	mainPart, condPart, hasCondition := extractCondition(raw)

	// First, check for compound expressions (&&, ||)
	// Use mainPart (without condition) for compound detection
	parts, logicOp, err := splitByLogicalOperator(mainPart)
	if err != nil {
		return nil, err
	}

	// If we found a logical operator, this is a compound expression
	// Note: compound expressions do not support conditions
	if logicOp != "" {
		children := make([]types.Constraint, len(parts))
		for i, part := range parts {
			child, err := ParseExpression(part)
			if err != nil {
				return nil, fmt.Errorf("in sub-expression %d: %w", i+1, err)
			}
			children[i] = *child
		}

		return &types.Constraint{
			Raw:      raw,
			Logic:    logicOp,
			Children: children,
		}, nil
	}

	// No logical operator found, parse as simple expression
	constraint, err := parseSimpleExpression(mainPart)
	if err != nil {
		return nil, err
	}

	// Preserve the original raw text including condition
	constraint.Raw = raw

	// Parse and attach condition if present
	if hasCondition {
		condConstraint, err := parseSimpleExpression(condPart)
		if err != nil {
			return nil, fmt.Errorf("in condition: %w", err)
		}
		constraint.Condition = condConstraint
	}

	return constraint, nil
}

// extractCondition extracts the main constraint and condition from expressions
// like "x != nil (when err == nil)".
// Returns: mainPart, conditionPart, hasCondition
func extractCondition(raw string) (string, string, bool) {
	// Find the "(when " pattern, being careful about parentheses depth
	// We want to find "(when " at the top level, not inside nested parens
	whenIdx := findWhenCondition(raw)
	if whenIdx == -1 {
		return raw, "", false
	}

	// Extract main constraint (before "(when")
	mainPart := strings.TrimSpace(raw[:whenIdx])

	// Extract condition (after "when " and before closing ")")
	condPart := raw[whenIdx+1:] // Skip the opening "("

	// Remove "when " prefix
	if strings.HasPrefix(condPart, "when ") {
		condPart = condPart[5:]
	} else if strings.HasPrefix(condPart, "when") {
		condPart = condPart[4:]
	}

	// Remove the closing parenthesis
	condPart = strings.TrimSpace(condPart)
	if strings.HasSuffix(condPart, ")") {
		condPart = condPart[:len(condPart)-1]
	}
	condPart = strings.TrimSpace(condPart)

	return mainPart, condPart, true
}

// findWhenCondition finds the index of "(when " pattern at the top level.
// Returns -1 if not found.
func findWhenCondition(raw string) int {
	inString := false
	parenDepth := 0

	for i := 0; i < len(raw); i++ {
		ch := raw[i]

		// Track string literals
		if ch == '"' && (i == 0 || raw[i-1] != '\\') {
			inString = !inString
			continue
		}

		// Skip if inside string
		if inString {
			continue
		}

		// Track parentheses depth
		if ch == '(' {
			// Check if this is "(when " at top level
			if parenDepth == 0 && i+6 <= len(raw) {
				remaining := raw[i:]
				if strings.HasPrefix(remaining, "(when ") || strings.HasPrefix(remaining, "(when\t") {
					return i
				}
			}
			parenDepth++
			continue
		}
		if ch == ')' {
			parenDepth--
			continue
		}
	}

	return -1
}

// parseSimpleExpression parses a simple comparison expression (no && or ||).
func parseSimpleExpression(raw string) (*types.Constraint, error) {
	// Find the comparison operator
	opIndex, operator := findOperator(raw)
	if opIndex == -1 {
		return nil, fmt.Errorf("no valid operator found in expression: %q", raw)
	}

	// Split into left and right parts
	left := strings.TrimSpace(raw[:opIndex])
	right := strings.TrimSpace(raw[opIndex+len(operator):])

	if left == "" {
		return nil, fmt.Errorf("missing variable in expression: %q", raw)
	}
	if right == "" {
		return nil, fmt.Errorf("missing value in expression: %q", raw)
	}

	// Validate the variable part
	if !isValidVariable(left) {
		return nil, fmt.Errorf("invalid variable syntax: %q", left)
	}

	// Validate the value part
	if !isValidValue(right) {
		return nil, fmt.Errorf("invalid value syntax: %q", right)
	}

	return &types.Constraint{
		Raw:      raw,
		Variable: left,
		Operator: operator,
		Value:    right,
	}, nil
}

// splitByLogicalOperator splits an expression by && or ||.
// Returns the parts, the operator found (or ""), and any error.
// Returns error if both && and || are found (mixing not allowed).
func splitByLogicalOperator(expr string) ([]string, string, error) {
	// Track if we're inside a string literal or parentheses
	inString := false
	parenDepth := 0

	// Find all logical operators and their positions
	type opPos struct {
		index int
		op    string
	}
	var positions []opPos

	for i := 0; i < len(expr); i++ {
		ch := expr[i]

		// Track string literals
		if ch == '"' && (i == 0 || expr[i-1] != '\\') {
			inString = !inString
			continue
		}

		// Skip if inside string
		if inString {
			continue
		}

		// Track parentheses
		if ch == '(' {
			parenDepth++
			continue
		}
		if ch == ')' {
			parenDepth--
			continue
		}

		// Only look for operators at top level
		if parenDepth == 0 {
			for _, op := range logicalOperators {
				if i+len(op) <= len(expr) && expr[i:i+len(op)] == op {
					positions = append(positions, opPos{index: i, op: op})
					i += len(op) - 1 // Skip past the operator
					break
				}
			}
		}
	}

	// No logical operators found
	if len(positions) == 0 {
		return nil, "", nil
	}

	// Check that all operators are the same
	firstOp := positions[0].op
	for _, pos := range positions {
		if pos.op != firstOp {
			return nil, "", fmt.Errorf("mixing && and || operators is not allowed without parentheses: %q", expr)
		}
	}

	// Split the expression by the operator positions
	var parts []string
	lastEnd := 0
	for _, pos := range positions {
		part := strings.TrimSpace(expr[lastEnd:pos.index])
		if part == "" {
			return nil, "", fmt.Errorf("empty sub-expression before %s in: %q", firstOp, expr)
		}
		parts = append(parts, part)
		lastEnd = pos.index + len(firstOp)
	}

	// Add the last part
	lastPart := strings.TrimSpace(expr[lastEnd:])
	if lastPart == "" {
		return nil, "", fmt.Errorf("empty sub-expression after %s in: %q", firstOp, expr)
	}
	parts = append(parts, lastPart)

	return parts, firstOp, nil
}

// findOperator finds the comparison operator in the expression and returns its index and the operator string.
// Returns -1 and empty string if no operator is found.
func findOperator(expr string) (int, string) {
	// Track if we're inside a string literal or parentheses
	inString := false
	parenDepth := 0

	for i := 0; i < len(expr); i++ {
		ch := expr[i]

		// Track string literals
		if ch == '"' && (i == 0 || expr[i-1] != '\\') {
			inString = !inString
			continue
		}

		// Skip if inside string
		if inString {
			continue
		}

		// Track parentheses (for len() expressions)
		if ch == '(' {
			parenDepth++
			continue
		}
		if ch == ')' {
			parenDepth--
			continue
		}

		// Only look for operators at top level
		if parenDepth == 0 {
			// Check for comparison operators (longest first)
			for _, op := range operators {
				if i+len(op) <= len(expr) && expr[i:i+len(op)] == op {
					return i, op
				}
			}
		}
	}

	return -1, ""
}

// isValidVariable checks if the string is a valid variable expression.
// Valid forms: identifier, len(identifier)
func isValidVariable(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return false
	}

	// Check for len() expression
	if strings.HasPrefix(v, "len(") && strings.HasSuffix(v, ")") {
		inner := v[4 : len(v)-1]
		return isValidIdentifier(inner)
	}

	// Simple identifier
	return isValidIdentifier(v)
}

// isValidIdentifier checks if the string is a valid Go identifier.
func isValidIdentifier(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	for i, r := range s {
		if i == 0 {
			// First character must be letter or underscore
			if !unicode.IsLetter(r) && r != '_' {
				return false
			}
		} else {
			// Subsequent characters can be letter, digit, underscore, or dot (for field access)
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '.' {
				return false
			}
		}
	}

	return true
}

// isValidValue checks if the string is a valid value expression.
// Valid forms: number, string literal, nil, identifier
func isValidValue(v string) bool {
	v = strings.TrimSpace(v)
	if v == "" {
		return false
	}

	// Check for nil
	if v == "nil" {
		return true
	}

	// Check for string literal
	if strings.HasPrefix(v, "\"") && strings.HasSuffix(v, "\"") {
		return isValidStringLiteral(v)
	}

	// Check for number (including negative)
	if isValidNumber(v) {
		return true
	}

	// Check for identifier (variable reference)
	return isValidIdentifier(v)
}

// isValidNumber checks if the string is a valid number literal.
func isValidNumber(s string) bool {
	s = strings.TrimSpace(s)
	if s == "" {
		return false
	}

	start := 0
	// Allow leading minus sign
	if s[0] == '-' {
		if len(s) == 1 {
			return false
		}
		start = 1
	}

	hasDigit := false
	hasDot := false

	for i := start; i < len(s); i++ {
		ch := s[i]
		if ch >= '0' && ch <= '9' {
			hasDigit = true
		} else if ch == '.' {
			if hasDot {
				return false // Multiple dots
			}
			hasDot = true
		} else {
			return false
		}
	}

	return hasDigit
}

// isValidStringLiteral checks if the string is a valid Go string literal.
func isValidStringLiteral(s string) bool {
	if len(s) < 2 {
		return false
	}
	if !strings.HasPrefix(s, "\"") || !strings.HasSuffix(s, "\"") {
		return false
	}

	// Check for properly escaped characters
	content := s[1 : len(s)-1]
	escaped := false
	for _, ch := range content {
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		// Unescaped quote inside string is invalid
		if ch == '"' {
			return false
		}
	}

	// Trailing backslash without escaped char is invalid
	return !escaped
}

// ApplyParsedExpression applies the parsed expression fields to a constraint.
// This updates Variable, Operator, Value, Condition (and Logic, Children for compound) based on parsing the Raw field.
func ApplyParsedExpression(c *types.Constraint) error {
	parsed, err := ParseExpression(c.Raw)
	if err != nil {
		return err
	}

	c.Variable = parsed.Variable
	c.Operator = parsed.Operator
	c.Value = parsed.Value
	c.Logic = parsed.Logic
	c.Children = parsed.Children
	c.Condition = parsed.Condition
	return nil
}
