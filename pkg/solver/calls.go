package solver

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"strings"

	"github.com/gobound/gobound/pkg/types"
)

// FuncConstraints holds the constraints for a function.
type FuncConstraints struct {
	Name         string             // Function name
	Requires     []types.Constraint // requires constraints by parameter name
	Returns      []types.Constraint // returns constraints
	ParamNames   []string           // Parameter names in order
	ReturnNames  []string           // Return value names in order (may be empty for unnamed returns)
	ReceiverName string             // Receiver name for methods (empty for functions)
	ReceiverType string             // Receiver type for methods (empty for functions)
}

// CallSite represents a function call and its arguments.
type CallSite struct {
	FuncName string   // Name of the called function
	Args     []string // String representation of arguments
	Receiver string   // Receiver expression for method calls (e.g., "ctx" from "ctx.Method()")
	File     string
	Line     int
	Column   int
}

// CheckCallSite checks if the arguments at a call site satisfy the callee's requires constraints.
// Returns diagnostics for violations and warnings.
//
// requires: ctx != nil
func CheckCallSite(call CallSite, funcConstraints FuncConstraints, ctx *Context) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Get the requires constraints for the called function
	requires := funcConstraints.Requires
	if len(requires) == 0 {
		return nil // No constraints to check
	}

	// Build the call expression string for diagnostics, e.g. "Process(value)"
	callExpr := buildCallExpr(call.FuncName, call.Args)

	// Map parameter names to argument positions
	paramToArg := make(map[string]string)
	for i, paramName := range funcConstraints.ParamNames {
		if i < len(call.Args) {
			paramToArg[paramName] = call.Args[i]
		}
	}

	// For method calls, also map the receiver name to the receiver expression
	if funcConstraints.ReceiverName != "" && call.Receiver != "" {
		paramToArg[funcConstraints.ReceiverName] = call.Receiver
	}

	// Check each requires constraint
	for _, constraint := range requires {
		argValue, ok := paramToArg[constraint.Variable]
		if !ok {
			// Check for len(param) constraints
			if strings.HasPrefix(constraint.Variable, "len(") && strings.HasSuffix(constraint.Variable, ")") {
				innerVar := constraint.Variable[4 : len(constraint.Variable)-1]
				innerArgValue, exists := paramToArg[innerVar]
				if !exists {
					continue // Parameter not in function signature
				}

				// Try to evaluate len() constraint against the literal argument
				result := CheckLenConstraint(constraint.Variable, innerArgValue, constraint.Operator, constraint.Value)

				switch result {
				case Violated:
					diagnostics = append(diagnostics, types.Diagnostic{
						Level:      "error",
						Message:    fmt.Sprintf("constraint violated: %s (argument %s)", constraint.Raw, innerArgValue),
						File:       call.File,
						Line:       call.Line,
						Column:     call.Column,
						Constraint: constraint,
						FuncName:   call.FuncName,
						CallExpr:   callExpr,
					})
				case Unknown:
					diagnostics = append(diagnostics, types.Diagnostic{
						Level:      "warning",
						Message:    fmt.Sprintf("cannot prove constraint: %s", constraint.Raw),
						File:       call.File,
						Line:       call.Line,
						Column:     call.Column,
						Constraint: constraint,
						Suggestion: GenerateSuggestion(constraint, call.Line),
						FuncName:   call.FuncName,
						CallExpr:   callExpr,
					})
				// Satisfied - no diagnostic needed
				}
				continue
			}
			continue // Parameter not in function signature
		}

		// Check the argument against the constraint
		result := checkArgument(argValue, constraint, ctx)

		switch result {
		case Violated:
			diagnostics = append(diagnostics, types.Diagnostic{
				Level:      "error",
				Message:    fmt.Sprintf("constraint violated: %s (argument is %s)", constraint.Raw, argValue),
				File:       call.File,
				Line:       call.Line,
				Column:     call.Column,
				Constraint: constraint,
				FuncName:   call.FuncName,
				CallExpr:   callExpr,
			})
		case Unknown:
			diagnostics = append(diagnostics, types.Diagnostic{
				Level:      "warning",
				Message:    fmt.Sprintf("cannot prove constraint: %s", constraint.Raw),
				File:       call.File,
				Line:       call.Line,
				Column:     call.Column,
				Constraint: constraint,
				Suggestion: GenerateSuggestion(constraint, call.Line),
				FuncName:   call.FuncName,
				CallExpr:   callExpr,
			})
		// Satisfied - no diagnostic needed
		}
	}

	return diagnostics
}

// buildCallExpr builds a string representation of a function call, e.g. "Process(value)".
func buildCallExpr(funcName string, args []string) string {
	return fmt.Sprintf("%s(%s)", funcName, strings.Join(args, ", "))
}

// checkArgument checks if an argument satisfies a constraint.
// Uses both literal checking and context facts.
func checkArgument(argValue string, constraint types.Constraint, ctx *Context) CheckResult {
	// If the argument is a literal, we can check it directly
	if IsLiteral(argValue) {
		return CheckLiteral(argValue, constraint)
	}

	// For != nil constraints, check if the expression is known to be non-nil
	if constraint.Value == "nil" && constraint.Operator == "!=" {
		if IsNonNilExpression(argValue) {
			return Satisfied
		}
	}

	// For == nil constraints, check if the expression is known to be non-nil
	if constraint.Value == "nil" && constraint.Operator == "==" {
		if IsNonNilExpression(argValue) {
			return Violated
		}
	}

	// If the argument is a variable, check if we have known facts about it
	return checkVariableAgainstConstraint(argValue, constraint, ctx)
}

// checkVariableAgainstConstraint checks if a variable satisfies a constraint based on known facts.
func checkVariableAgainstConstraint(varName string, constraint types.Constraint, ctx *Context) CheckResult {
	// Handle compound constraints
	if constraint.Logic == "&&" {
		for _, child := range constraint.Children {
			result := checkVariableAgainstConstraint(varName, child, ctx)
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
			result := checkVariableAgainstConstraint(varName, child, ctx)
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

	// Get facts about this variable
	facts := ctx.GetFactsForVariable(varName)
	if len(facts) == 0 {
		return Unknown // No facts known about this variable
	}

	// Special handling for nil constraints
	if constraint.Value == "nil" {
		for _, fact := range facts {
			// For != nil constraint, check if we have a != nil fact
			if constraint.Operator == "!=" {
				if fact.Operator == "!=" && fact.Value == nil {
					return Satisfied // We know var != nil, constraint wants var != nil
				}
				if fact.Operator == "==" && fact.Value == nil {
					return Violated // We know var == nil, constraint wants var != nil
				}
			}
			// For == nil constraint, check if we have a == nil fact
			if constraint.Operator == "==" {
				if fact.Operator == "==" && fact.Value == nil {
					return Satisfied // We know var == nil, constraint wants var == nil
				}
				if fact.Operator == "!=" && fact.Value == nil {
					return Violated // We know var != nil, constraint wants var == nil
				}
			}
		}
		return Unknown
	}

	// Check if any fact directly satisfies the constraint
	// For v1, we do simple exact matching
	constraintVal, _ := ParseNumericValue(constraint.Value)

	for _, fact := range facts {
		// Check if the fact implies the constraint
		if impliesSatisfaction(fact, constraint.Operator, constraintVal) {
			return Satisfied
		}
		if impliesViolation(fact, constraint.Operator, constraintVal) {
			return Violated
		}
	}

	return Unknown
}

// impliesSatisfaction checks if a known fact implies the constraint is satisfied.
func impliesSatisfaction(fact Fact, constraintOp string, constraintVal int64) bool {
	factVal, ok := fact.Value.(int64)
	if !ok {
		// Handle nil comparison
		if fact.Value == nil && constraintOp == "!=" {
			return false // nil != nil is false
		}
		return false
	}

	// Check if the fact is exactly the same as the constraint
	if fact.Operator == constraintOp && factVal == constraintVal {
		return true
	}

	// Key insight: If we know x == K (from literal assignment x := K),
	// we can evaluate any constraint by substituting K for x.
	// For example: x := 5 means x == 5, so x > 0 becomes 5 > 0 which is true.
	if fact.Operator == "==" {
		// Evaluate the constraint with the known value
		switch constraintOp {
		case ">":
			return factVal > constraintVal
		case ">=":
			return factVal >= constraintVal
		case "<":
			return factVal < constraintVal
		case "<=":
			return factVal <= constraintVal
		case "==":
			return factVal == constraintVal
		case "!=":
			return factVal != constraintVal
		}
	}

	// Check implications
	switch constraintOp {
	case ">":
		// fact: x > 5 implies x > 3
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
		// fact: x >= 5 implies x > 4
		if fact.Operator == ">=" && factVal > constraintVal {
			return true
		}
	case ">=":
		// fact: x > 5 implies x >= 5
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
		// fact: x >= 5 implies x >= 5
		if fact.Operator == ">=" && factVal >= constraintVal {
			return true
		}
	case "<":
		// fact: x < 5 implies x < 7
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
		// fact: x <= 5 implies x < 6
		if fact.Operator == "<=" && factVal < constraintVal {
			return true
		}
	case "<=":
		// fact: x < 5 implies x <= 5
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
		// fact: x <= 5 implies x <= 5
		if fact.Operator == "<=" && factVal <= constraintVal {
			return true
		}
	case "==":
		// Only exact match implies ==
		if fact.Operator == "==" && factVal == constraintVal {
			return true
		}
	case "!=":
		// fact: x != 5 implies x != 5
		if fact.Operator == "!=" && factVal == constraintVal {
			return true
		}
		// fact: x > 5 implies x != 3
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
		// fact: x < 5 implies x != 7
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
	}

	return false
}

// impliesViolation checks if a known fact implies the constraint is violated.
func impliesViolation(fact Fact, constraintOp string, constraintVal int64) bool {
	factVal, ok := fact.Value.(int64)
	if !ok {
		return false
	}

	switch constraintOp {
	case ">":
		// fact: x == 5 violates x > 5
		if fact.Operator == "==" && factVal <= constraintVal {
			return true
		}
		// fact: x <= 5 violates x > 5
		if fact.Operator == "<=" && factVal <= constraintVal {
			return true
		}
		// fact: x < 5 violates x > 5
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
	case ">=":
		// fact: x == 5 violates x >= 6
		if fact.Operator == "==" && factVal < constraintVal {
			return true
		}
		// fact: x < 5 violates x >= 5
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
	case "<":
		// fact: x == 5 violates x < 5
		if fact.Operator == "==" && factVal >= constraintVal {
			return true
		}
		// fact: x >= 5 violates x < 5
		if fact.Operator == ">=" && factVal >= constraintVal {
			return true
		}
		// fact: x > 5 violates x < 5
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
	case "<=":
		// fact: x == 5 violates x <= 4
		if fact.Operator == "==" && factVal > constraintVal {
			return true
		}
		// fact: x > 5 violates x <= 5
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
	case "==":
		// fact: x != 5 violates x == 5
		if fact.Operator == "!=" && factVal == constraintVal {
			return true
		}
		// fact: x > 5 violates x == 5
		if fact.Operator == ">" && factVal >= constraintVal {
			return true
		}
		// fact: x < 5 violates x == 5
		if fact.Operator == "<" && factVal <= constraintVal {
			return true
		}
	case "!=":
		// fact: x == 5 violates x != 5
		if fact.Operator == "==" && factVal == constraintVal {
			return true
		}
	}

	return false
}

// ExtractCallSites parses Go source and extracts all function call sites.
//
// requires: src != nil
func ExtractCallSites(filename string, src []byte) ([]CallSite, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var callSites []CallSite

	ast.Inspect(file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}

		// Get the function name
		funcName := extractFuncName(call.Fun)
		if funcName == "" {
			return true
		}

		// Get the position
		pos := fset.Position(call.Pos())

		// Extract argument representations
		var args []string
		for _, arg := range call.Args {
			args = append(args, exprToString(arg, src))
		}

		// Extract receiver for method calls (e.g., "ctx" from "ctx.Method()")
		receiver := extractReceiver(call.Fun, src)

		callSites = append(callSites, CallSite{
			FuncName: funcName,
			Args:     args,
			Receiver: receiver,
			File:     filename,
			Line:     pos.Line,
			Column:   pos.Column,
		})

		return true
	})

	return callSites, nil
}

// extractFuncName extracts the function name from a call expression.
func extractFuncName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		// For method calls like obj.Method(), return Method
		return e.Sel.Name
	default:
		return ""
	}
}

// extractReceiver extracts the receiver expression from a method call.
// For example, "ctx.Method()" returns "ctx", "obj.field.Method()" returns "obj.field".
// Returns empty string for non-method calls.
func extractReceiver(expr ast.Expr, src []byte) string {
	switch e := expr.(type) {
	case *ast.SelectorExpr:
		// For method calls like obj.Method(), return the receiver expression
		return exprToString(e.X, src)
	default:
		return ""
	}
}

// exprToString converts an expression to its string representation.
func exprToString(expr ast.Expr, src []byte) string {
	// Get the source text for the expression
	start := int(expr.Pos()) - 1
	end := int(expr.End()) - 1
	if start >= 0 && end <= len(src) && start < end {
		return string(src[start:end])
	}
	return ""
}

// BuildFuncConstraintsMap builds a map of function name to constraints from constraint sets.
//
// requires: src != nil
// returns: result != nil (when err == nil)
func BuildFuncConstraintsMap(sets []*types.ConstraintSet, filename string, src []byte) (map[string]FuncConstraints, error) {
	result := make(map[string]FuncConstraints)

	// Parse the source to get function declarations and parameter names
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	// First, collect all function declarations and their parameter/return/receiver names
	funcParams := make(map[string][]string)
	funcReturns := make(map[string][]string)
	funcReceiverName := make(map[string]string) // function name -> receiver name
	funcReceiverType := make(map[string]string) // function name -> receiver type
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		var params []string
		if fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					params = append(params, name.Name)
				}
			}
		}
		funcParams[fn.Name.Name] = params

		// Collect return value names
		var returns []string
		if fn.Type.Results != nil {
			for _, field := range fn.Type.Results.List {
				if len(field.Names) > 0 {
					for _, name := range field.Names {
						returns = append(returns, name.Name)
					}
				} else {
					// Unnamed return - use empty string placeholder
					returns = append(returns, "")
				}
			}
		}
		funcReturns[fn.Name.Name] = returns

		// Collect receiver name and type for methods
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			recv := fn.Recv.List[0]
			// Get receiver name
			if len(recv.Names) > 0 {
				funcReceiverName[fn.Name.Name] = recv.Names[0].Name
			}
			// Get receiver type
			funcReceiverType[fn.Name.Name] = exprToString(recv.Type, src)
		}
		return true
	})

	// Group constraints by kind and function
	// For this, we need to track which function each constraint belongs to
	// This requires correlating constraint lines with function declarations

	funcLines := make(map[string]int) // function name -> line number
	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}
		pos := fset.Position(fn.Pos())
		funcLines[fn.Name.Name] = pos.Line
		return true
	})

	// Build the map from constraint sets
	for _, set := range sets {
		if set.File != filename {
			continue
		}

		for _, c := range set.Constraints {
			// Find which function this constraint belongs to by finding
			// the function whose declaration is right after this constraint
			funcName := findFunctionForConstraint(c.Line, funcLines)
			if funcName == "" {
				continue
			}

			fc, exists := result[funcName]
			if !exists {
				fc = FuncConstraints{
					Name:         funcName,
					ParamNames:   funcParams[funcName],
					ReturnNames:  funcReturns[funcName],
					ReceiverName: funcReceiverName[funcName],
					ReceiverType: funcReceiverType[funcName],
				}
			}

			switch c.Kind {
			case "requires":
				fc.Requires = append(fc.Requires, c)
			case "returns":
				fc.Returns = append(fc.Returns, c)
			}

			result[funcName] = fc
		}
	}

	return result, nil
}

// findFunctionForConstraint finds the function name for a constraint at the given line.
func findFunctionForConstraint(constraintLine int, funcLines map[string]int) string {
	var bestFunc string
	bestDist := int(^uint(0) >> 1) // Max int

	for funcName, funcLine := range funcLines {
		// The constraint should be before the function declaration
		if funcLine > constraintLine {
			dist := funcLine - constraintLine
			if dist < bestDist {
				bestDist = dist
				bestFunc = funcName
			}
		}
	}

	return bestFunc
}

// GenerateSuggestion generates a fix suggestion for a "cannot prove" warning.
// Returns an empty string for errors (which require code changes, not assumptions).
func GenerateSuggestion(constraint types.Constraint, line int) string {
	// Generate a suggestion for the assumes comment
	return fmt.Sprintf("add '// assumes: %s' before line %d if you've validated this elsewhere", constraint.Raw, line)
}
