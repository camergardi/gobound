package solver

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/gobound/gobound/pkg/types"
)

// ReturnStmt represents a return statement in a function.
type ReturnStmt struct {
	FuncName string   // Name of the containing function
	Values   []string // String representation of return values
	File     string
	Line     int
	Column   int
}

// CheckReturnStmt checks if a return statement satisfies the function's returns constraints.
// Returns diagnostics for violations and warnings.
//
// For conditional constraints like `returns: result != nil (when err == nil)`:
// - If the condition is satisfied, the constraint is checked
// - If the condition is NOT satisfied, the constraint is skipped
// - If the condition cannot be evaluated, the constraint is checked with a warning
func CheckReturnStmt(ret ReturnStmt, funcConstraints FuncConstraints, ctx *Context) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Get the returns constraints for this function
	returns := funcConstraints.Returns
	if len(returns) == 0 {
		return nil // No constraints to check
	}

	// For v1, we assume the "result" variable refers to the first return value
	// or we match by position
	for _, constraint := range returns {
		// Check if this constraint has a condition
		if constraint.Condition != nil {
			condResult := evaluateConditionAgainstReturns(constraint.Condition, ret.Values, funcConstraints.ReturnNames)
			if condResult == ConditionFalse {
				// Condition is not satisfied, skip this constraint
				continue
			}
			// If ConditionTrue or ConditionUnknown, continue checking the constraint
		}

		// Get the return value to check
		var returnValue string
		if len(ret.Values) > 0 {
			returnValue = ret.Values[0]
		} else {
			// Empty return with no values
			// This is typically used with named returns, which we don't track in v1
			diagnostics = append(diagnostics, types.Diagnostic{
				Level:      "warning",
				Message:    fmt.Sprintf("cannot prove constraint: %s (empty return)", constraint.Raw),
				File:       ret.File,
				Line:       ret.Line,
				Column:     ret.Column,
				Constraint: constraint,
				Suggestion: GenerateSuggestion(constraint, ret.Line),
			})
			continue
		}

		// Check the return value against the constraint
		result := checkReturnValue(returnValue, constraint, ctx)

		switch result {
		case Violated:
			diagnostics = append(diagnostics, types.Diagnostic{
				Level:      "error",
				Message:    fmt.Sprintf("return constraint violated: %s (returning %s)", constraint.Raw, returnValue),
				File:       ret.File,
				Line:       ret.Line,
				Column:     ret.Column,
				Constraint: constraint,
			})
		case Unknown:
			diagnostics = append(diagnostics, types.Diagnostic{
				Level:      "warning",
				Message:    fmt.Sprintf("cannot prove return constraint: %s", constraint.Raw),
				File:       ret.File,
				Line:       ret.Line,
				Column:     ret.Column,
				Constraint: constraint,
				Suggestion: GenerateSuggestion(constraint, ret.Line),
			})
		// Satisfied - no diagnostic needed
		}
	}

	return diagnostics
}

// ConditionResult represents whether a condition is satisfied.
type ConditionResult int

const (
	ConditionUnknown ConditionResult = iota
	ConditionTrue
	ConditionFalse
)

// evaluateConditionAgainstReturns evaluates a condition constraint against actual return values.
// For example, for condition `err == nil` with return values ["result", "nil"], and
// returnNames ["result", "err"], this checks if the value at err's position equals nil.
//
// requires: cond != nil
func evaluateConditionAgainstReturns(cond *types.Constraint, returnValues []string, returnNames []string) ConditionResult {
	// Find the position of the condition variable in return names
	condVarPos := -1
	for i, name := range returnNames {
		if name == cond.Variable {
			condVarPos = i
			break
		}
	}

	// If the condition variable isn't a named return, try common patterns
	if condVarPos == -1 {
		// Common pattern: "err" refers to the last return value in Go's (result, error) pattern
		if cond.Variable == "err" && len(returnValues) >= 2 {
			condVarPos = len(returnValues) - 1
		}
	}

	if condVarPos == -1 || condVarPos >= len(returnValues) {
		return ConditionUnknown // Can't find the condition variable
	}

	// Get the actual return value at the condition variable's position
	actualValue := returnValues[condVarPos]

	// Evaluate the condition
	// For `err == nil`, check if actualValue is "nil"
	// For `err != nil`, check if actualValue is not "nil"
	switch cond.Operator {
	case "==":
		if actualValue == cond.Value {
			return ConditionTrue
		}
		// If actualValue is a variable (not literal "nil"), we can't be sure
		if actualValue != cond.Value && IsLiteral(actualValue) {
			return ConditionFalse
		}
		// actualValue is a variable, we don't know its value
		// If it's returning a variable named "err", it's likely not nil
		if cond.Value == "nil" && actualValue != "nil" {
			// Returning a variable where nil is expected - likely non-nil
			return ConditionFalse
		}
		return ConditionUnknown

	case "!=":
		if actualValue == cond.Value {
			return ConditionFalse
		}
		if actualValue != cond.Value && IsLiteral(actualValue) {
			return ConditionTrue
		}
		return ConditionUnknown
	}

	return ConditionUnknown
}

// checkReturnValue checks if a return value satisfies a constraint.
func checkReturnValue(returnValue string, constraint types.Constraint, ctx *Context) CheckResult {
	// If the return value is a literal, check it directly
	if IsLiteral(returnValue) {
		return CheckLiteral(returnValue, constraint)
	}

	// Otherwise, check against known facts
	return checkVariableAgainstConstraint(returnValue, constraint, ctx)
}

// ExtractReturnStmts parses Go source and extracts all return statements with their containing function.
func ExtractReturnStmts(filename string, src []byte) ([]ReturnStmt, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var returnStmts []ReturnStmt

	// Track which function we're currently in
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		funcName := fn.Name.Name

		// Find all return statements in this function
		ast.Inspect(fn.Body, func(n ast.Node) bool {
			ret, ok := n.(*ast.ReturnStmt)
			if !ok {
				return true
			}

			pos := fset.Position(ret.Pos())

			var values []string
			for _, result := range ret.Results {
				values = append(values, exprToString(result, src))
			}

			returnStmts = append(returnStmts, ReturnStmt{
				FuncName: funcName,
				Values:   values,
				File:     filename,
				Line:     pos.Line,
				Column:   pos.Column,
			})

			return true
		})

		return true
	})

	return returnStmts, nil
}

// FuncReturnInfo holds return-related information for a function.
type FuncReturnInfo struct {
	Name        string   // Function name
	ReturnNames []string // Named return variable names (if any)
	ReturnCount int      // Number of return values
}

// ExtractFuncReturnInfo extracts return-related information from function declarations.
func ExtractFuncReturnInfo(filename string, src []byte) (map[string]FuncReturnInfo, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	result := make(map[string]FuncReturnInfo)

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		info := FuncReturnInfo{
			Name: fn.Name.Name,
		}

		if fn.Type.Results != nil {
			for _, field := range fn.Type.Results.List {
				// Count returns
				if len(field.Names) > 0 {
					for _, name := range field.Names {
						info.ReturnNames = append(info.ReturnNames, name.Name)
						info.ReturnCount++
					}
				} else {
					// Unnamed return
					info.ReturnCount++
				}
			}
		}

		result[fn.Name.Name] = info
		return true
	})

	return result, nil
}
