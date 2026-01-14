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
