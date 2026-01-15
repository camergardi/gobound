package solver

import (
	"strconv"
	"strings"

	"github.com/gobound/gobound/pkg/types"
)

// CheckLiteral checks if a literal value satisfies a constraint.
// literalValue is the actual value passed (as a string representation from the AST).
// constraint is the constraint to check against.
// Returns Satisfied, Violated, or Unknown.
func CheckLiteral(literalValue string, constraint types.Constraint) CheckResult {
	// Handle compound constraints
	if constraint.Logic == "&&" {
		for _, child := range constraint.Children {
			result := CheckLiteral(literalValue, child)
			if result == Violated {
				return Violated
			}
			if result == Unknown {
				return Unknown
			}
		}
		return Satisfied
	}

	if constraint.Logic == "||" {
		hasUnknown := false
		for _, child := range constraint.Children {
			result := CheckLiteral(literalValue, child)
			if result == Satisfied {
				return Satisfied
			}
			if result == Unknown {
				hasUnknown = true
			}
		}
		if hasUnknown {
			return Unknown
		}
		return Violated
	}

	// Simple constraint: compare literal against constraint value
	return checkSimpleLiteral(literalValue, constraint)
}

// checkSimpleLiteral checks a simple (non-compound) constraint against a literal.
func checkSimpleLiteral(literalValue string, constraint types.Constraint) CheckResult {
	constraintValue := constraint.Value
	operator := constraint.Operator

	// Determine the type of comparison based on the constraint value
	if constraintValue == "nil" {
		return checkNilLiteral(literalValue, operator)
	}

	// Check for string literal constraint (starts and ends with quotes)
	if strings.HasPrefix(constraintValue, "\"") && strings.HasSuffix(constraintValue, "\"") {
		return checkStringLiteral(literalValue, constraintValue, operator)
	}

	// Try numeric comparison
	return checkNumericLiteral(literalValue, constraintValue, operator)
}

// checkNilLiteral checks if a literal is nil or non-nil.
func checkNilLiteral(literalValue string, operator string) CheckResult {
	isNil := literalValue == "nil"

	switch operator {
	case "==":
		if isNil {
			return Satisfied
		}
		// For non-nil literals like &foo, we can prove != nil
		if strings.HasPrefix(literalValue, "&") {
			return Violated
		}
		return Unknown
	case "!=":
		if isNil {
			return Violated
		}
		// For non-nil literals like &foo, we can prove != nil
		if strings.HasPrefix(literalValue, "&") {
			return Satisfied
		}
		return Unknown
	default:
		return Unknown
	}
}

// checkStringLiteral checks a string literal against a string constraint.
func checkStringLiteral(literalValue, constraintValue, operator string) CheckResult {
	// literalValue should also be a string literal (quoted)
	if !strings.HasPrefix(literalValue, "\"") || !strings.HasSuffix(literalValue, "\"") {
		return Unknown
	}

	// Extract the actual string content (removing quotes)
	litStr := literalValue[1 : len(literalValue)-1]
	conStr := constraintValue[1 : len(constraintValue)-1]

	switch operator {
	case "==":
		if litStr == conStr {
			return Satisfied
		}
		return Violated
	case "!=":
		if litStr != conStr {
			return Satisfied
		}
		return Violated
	default:
		// String comparisons only support == and !=
		return Unknown
	}
}

// checkNumericLiteral checks a numeric literal against a numeric constraint.
func checkNumericLiteral(literalValue, constraintValue, operator string) CheckResult {
	litNum, err := strconv.ParseInt(literalValue, 10, 64)
	if err != nil {
		// Try float for completeness
		litFloat, err := strconv.ParseFloat(literalValue, 64)
		if err != nil {
			return Unknown
		}
		return checkFloatComparison(litFloat, constraintValue, operator)
	}

	conNum, err := strconv.ParseInt(constraintValue, 10, 64)
	if err != nil {
		// Try float comparison
		conFloat, err := strconv.ParseFloat(constraintValue, 64)
		if err != nil {
			return Unknown
		}
		return checkFloatComparison(float64(litNum), strconv.FormatFloat(conFloat, 'f', -1, 64), operator)
	}

	return checkIntComparison(litNum, conNum, operator)
}

// checkIntComparison performs integer comparison.
func checkIntComparison(litNum, conNum int64, operator string) CheckResult {
	var result bool
	switch operator {
	case ">":
		result = litNum > conNum
	case "<":
		result = litNum < conNum
	case ">=":
		result = litNum >= conNum
	case "<=":
		result = litNum <= conNum
	case "==":
		result = litNum == conNum
	case "!=":
		result = litNum != conNum
	default:
		return Unknown
	}

	if result {
		return Satisfied
	}
	return Violated
}

// checkFloatComparison performs float comparison.
func checkFloatComparison(litFloat float64, constraintValue, operator string) CheckResult {
	conFloat, err := strconv.ParseFloat(constraintValue, 64)
	if err != nil {
		return Unknown
	}

	var result bool
	switch operator {
	case ">":
		result = litFloat > conFloat
	case "<":
		result = litFloat < conFloat
	case ">=":
		result = litFloat >= conFloat
	case "<=":
		result = litFloat <= conFloat
	case "==":
		result = litFloat == conFloat
	case "!=":
		result = litFloat != conFloat
	default:
		return Unknown
	}

	if result {
		return Satisfied
	}
	return Violated
}

// IsLiteral checks if a value string represents a literal value.
// Returns true for: integers, floats, strings, nil, &pointer
func IsLiteral(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}

	// nil is a literal
	if value == "nil" {
		return true
	}

	// Pointer address literal
	if strings.HasPrefix(value, "&") {
		return true
	}

	// String literal
	if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
		return true
	}

	// Numeric literal (integer or float)
	if _, err := strconv.ParseInt(value, 10, 64); err == nil {
		return true
	}
	if _, err := strconv.ParseFloat(value, 64); err == nil {
		return true
	}

	// Boolean literals
	if value == "true" || value == "false" {
		return true
	}

	return false
}

// ParseNumericValue parses a string to an int64 value.
// Returns the value and true if successful, 0 and false otherwise.
func ParseNumericValue(value string) (int64, bool) {
	value = strings.TrimSpace(value)
	num, err := strconv.ParseInt(value, 10, 64)
	if err != nil {
		return 0, false
	}
	return num, true
}

// IsNonNilExpression checks if an expression is known to always produce a non-nil value.
// This recognizes Go expressions that cannot produce nil:
//   - []byte(string) - e.g., []byte("hi")
//   - []T{...} - slice literals like []int{1,2,3}
//   - make([]T, n) / make(map[K]V) / make(chan T)
//   - new(T) - e.g., new(int)
//   - &T{} - e.g., &Config{}
//   - &variable - e.g., &x
//   - func() {} - function literals
//
// requires: expr != ""
func IsNonNilExpression(expr string) bool {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return false
	}

	// Address-of expressions: &x, &Config{}, &T{...}
	// These always produce non-nil pointers
	if strings.HasPrefix(expr, "&") {
		return true
	}

	// new(T) always returns a non-nil pointer
	if strings.HasPrefix(expr, "new(") && strings.HasSuffix(expr, ")") {
		return true
	}

	// make(...) for slices, maps, and channels always returns non-nil
	if strings.HasPrefix(expr, "make(") && strings.HasSuffix(expr, ")") {
		return true
	}

	// Slice/array literals: []T{...}
	// Pattern: starts with "[" followed by "]" and type, then "{"
	if isSliceOrArrayLiteral(expr) {
		return true
	}

	// Type conversions that produce slices: []byte(...), []rune(...), etc.
	// Pattern: []T(expr) where T is a type
	if isSliceConversion(expr) {
		return true
	}

	// Map literals: map[K]V{...}
	// After map[K], there's ]V{, so we look for the pattern ending with }
	if strings.HasPrefix(expr, "map[") && strings.Contains(expr, "{") && strings.HasSuffix(expr, "}") {
		return true
	}

	// Function literals: func(...) { ... }
	if strings.HasPrefix(expr, "func(") || strings.HasPrefix(expr, "func ") {
		return true
	}

	return false
}

// isSliceOrArrayLiteral checks if expr is a slice or array literal like []int{1,2,3}
func isSliceOrArrayLiteral(expr string) bool {
	// Must start with [ and contain ]{
	if !strings.HasPrefix(expr, "[") {
		return false
	}
	// Find the closing bracket for the type
	bracketEnd := strings.Index(expr, "]")
	if bracketEnd == -1 {
		return false
	}
	// After ], there should be a type followed by {
	rest := expr[bracketEnd+1:]
	// Skip the type name and look for {
	braceIdx := strings.Index(rest, "{")
	if braceIdx == -1 {
		return false
	}
	// Verify there's a matching closing brace
	if !strings.HasSuffix(expr, "}") {
		return false
	}
	return true
}

// isSliceConversion checks if expr is a slice conversion like []byte("hi")
func isSliceConversion(expr string) bool {
	// Pattern: []T(expr) - must start with [] followed by type, then (...)
	if !strings.HasPrefix(expr, "[") {
		return false
	}
	if len(expr) < 3 || expr[1] != ']' {
		return false
	}
	// After [], there should be a type followed by (
	rest := expr[2:]
	// Find the opening paren
	parenIdx := strings.Index(rest, "(")
	if parenIdx == -1 {
		return false
	}
	// There must be a type name between ] and (
	typeName := rest[:parenIdx]
	if typeName == "" {
		return false
	}
	// Must end with )
	if !strings.HasSuffix(expr, ")") {
		return false
	}
	return true
}

// GetLiteralLength calculates the length of a literal expression.
// Returns the length and true if the expression is a recognized literal with computable length.
// Supports:
//   - String literals: "hello" -> 5, "" -> 0
//   - Slice/array literals: []int{1, 2, 3} -> 3, []int{} -> 0
//   - Array literals with explicit size: [3]int{1, 2, 3} -> 3
//
// requires: expr != ""
func GetLiteralLength(expr string) (int, bool) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return 0, false
	}

	// String literal: "hello"
	if strings.HasPrefix(expr, "\"") && strings.HasSuffix(expr, "\"") {
		// Length is the number of characters in the string (excluding quotes)
		content := expr[1 : len(expr)-1]
		// Handle escape sequences - count actual characters
		return countStringLength(content), true
	}

	// Raw string literal: `hello`
	if strings.HasPrefix(expr, "`") && strings.HasSuffix(expr, "`") {
		content := expr[1 : len(expr)-1]
		return len(content), true
	}

	// Slice or array literal: []int{1, 2, 3} or [3]int{1, 2, 3}
	if strings.HasPrefix(expr, "[") {
		return getSliceOrArrayLiteralLength(expr)
	}

	return 0, false
}

// countStringLength counts the actual length of a string, handling escape sequences.
// For example, "hello\n" has length 6 (hello + newline).
func countStringLength(content string) int {
	length := 0
	i := 0
	for i < len(content) {
		if content[i] == '\\' && i+1 < len(content) {
			// Escape sequence - counts as one character
			nextChar := content[i+1]
			switch nextChar {
			case 'x': // \xNN - hex escape
				if i+3 < len(content) {
					i += 4
					length++
					continue
				}
			case 'u': // \uNNNN - unicode escape
				if i+5 < len(content) {
					i += 6
					length++
					continue
				}
			case 'U': // \UNNNNNNNN - unicode escape
				if i+9 < len(content) {
					i += 10
					length++
					continue
				}
			case '0', '1', '2', '3', '4', '5', '6', '7': // \NNN - octal escape
				// Count up to 3 octal digits
				j := i + 1
				for j < i+4 && j < len(content) && content[j] >= '0' && content[j] <= '7' {
					j++
				}
				i = j
				length++
				continue
			default: // Simple escapes: \n, \t, \r, \\, \", etc.
				i += 2
				length++
				continue
			}
		}
		i++
		length++
	}
	return length
}

// getSliceOrArrayLiteralLength extracts the length from a slice or array literal.
// Examples: []int{1, 2, 3} -> 3, []string{} -> 0, [5]int{1,2,3,4,5} -> 5
func getSliceOrArrayLiteralLength(expr string) (int, bool) {
	// Find the closing bracket
	bracketEnd := strings.Index(expr, "]")
	if bracketEnd == -1 {
		return 0, false
	}

	// Check for array with explicit size: [3]int{...}
	sizeStr := expr[1:bracketEnd]
	if sizeStr != "" {
		// Try to parse as explicit array size
		size, err := strconv.Atoi(sizeStr)
		if err == nil && size >= 0 {
			// Verify this is actually an array literal with {}
			rest := expr[bracketEnd+1:]
			if strings.Contains(rest, "{") && strings.HasSuffix(expr, "}") {
				return size, true
			}
		}
	}

	// Slice literal: []T{...}
	// Find the opening brace
	braceStart := strings.Index(expr, "{")
	if braceStart == -1 || !strings.HasSuffix(expr, "}") {
		return 0, false
	}

	// Extract the content between braces
	content := expr[braceStart+1 : len(expr)-1]
	content = strings.TrimSpace(content)

	// Empty slice: []int{}
	if content == "" {
		return 0, true
	}

	// Count elements by counting commas (handling nested braces and strings)
	return countElements(content), true
}

// countElements counts the number of elements in a comma-separated list,
// properly handling nested braces, brackets, parentheses, and string literals.
func countElements(content string) int {
	if content == "" {
		return 0
	}

	count := 1 // At least one element if not empty
	depth := 0 // Track nesting depth for {}, [], ()
	inString := false
	inRawString := false
	escaped := false

	for i := 0; i < len(content); i++ {
		c := content[i]

		// Handle escape sequences in strings
		if inString && !escaped && c == '\\' {
			escaped = true
			continue
		}
		if escaped {
			escaped = false
			continue
		}

		// Handle string literals
		if c == '"' && !inRawString {
			inString = !inString
			continue
		}
		if c == '`' && !inString {
			inRawString = !inRawString
			continue
		}

		// Skip content inside strings
		if inString || inRawString {
			continue
		}

		// Track nesting depth
		switch c {
		case '{', '[', '(':
			depth++
		case '}', ']', ')':
			depth--
		case ',':
			// Only count commas at the top level
			if depth == 0 {
				count++
			}
		}
	}

	return count
}

// CheckLenConstraint checks if an argument satisfies a len() constraint.
// constraintVar is the len(param) form, argExpr is the actual argument expression.
// Returns Satisfied, Violated, or Unknown.
//
// requires: constraintVar != ""
// requires: argExpr != ""
func CheckLenConstraint(constraintVar, argExpr, operator, constraintValue string) CheckResult {
	// Get the literal length of the argument
	argLength, ok := GetLiteralLength(argExpr)
	if !ok {
		return Unknown
	}

	// Parse the constraint value as a number
	conVal, err := strconv.ParseInt(constraintValue, 10, 64)
	if err != nil {
		return Unknown
	}

	// Compare the argument length against the constraint value
	return checkIntComparison(int64(argLength), conVal, operator)
}
