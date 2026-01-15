package solver

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/gobound/gobound/pkg/types"
)

// Assignment represents a variable assignment from a function call.
// Used to track which variables receive return values from functions.
type Assignment struct {
	Targets      []string // Variable names being assigned: ["ctx"] or ["result", "err"]
	FuncName     string   // Function being called: "NewContext"
	Line         int      // Line number of the assignment
	CallerFunc   string   // Name of the function containing this assignment
}

// ExtractAssignments parses Go source and extracts all assignments from function calls.
// This finds patterns like `x := SomeFunc()` or `x, err := SomeFunc()`.
// Assignments where all targets are blank identifiers (_) are skipped.
//
// requires: src != nil
// returns: result != nil (when err == nil)
func ExtractAssignments(filename string, src []byte) ([]Assignment, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var assignments []Assignment

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		callerFunc := fn.Name.Name

		// Inspect the function body for assignment statements
		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			assign, ok := inner.(*ast.AssignStmt)
			if !ok {
				return true
			}

			// Only handle := (short variable declaration) and = assignments
			// where the RHS is a single function call
			if len(assign.Rhs) != 1 {
				return true
			}

			call, ok := assign.Rhs[0].(*ast.CallExpr)
			if !ok {
				return true
			}

			// Extract the function name from the call
			funcName := extractFuncName(call.Fun)
			if funcName == "" {
				return true
			}

			// Extract target variable names
			var targets []string
			hasNonBlank := false
			for _, lhs := range assign.Lhs {
				if ident, ok := lhs.(*ast.Ident); ok {
					targets = append(targets, ident.Name)
					if ident.Name != "_" {
						hasNonBlank = true
					}
				}
			}

			// Skip if all targets are blank identifiers
			if !hasNonBlank {
				return true
			}

			pos := fset.Position(assign.Pos())
			assignments = append(assignments, Assignment{
				Targets:    targets,
				FuncName:   funcName,
				Line:       pos.Line,
				CallerFunc: callerFunc,
			})

			return true
		})

		return true
	})

	return assignments, nil
}

// AssumeStmt represents an assumes statement inside a function.
type AssumeStmt struct {
	FuncName   string           // Name of the containing function
	Constraint types.Constraint // The constraint being assumed
	Line       int              // Line number of the assumes comment
}

// ConstraintToFact converts a constraint to a Fact for the context.
func ConstraintToFact(constraint types.Constraint) Fact {
	// Handle compound constraints by returning the first atomic fact
	// For v1, we only support simple facts in the context
	if constraint.Logic != "" {
		// For compound constraints, we can't easily represent them as a single fact
		// Just use the first child if it exists
		if len(constraint.Children) > 0 {
			return ConstraintToFact(constraint.Children[0])
		}
		return Fact{}
	}

	// Parse the constraint value
	var value interface{}
	if constraint.Value == "nil" {
		value = nil
	} else if numVal, ok := ParseNumericValue(constraint.Value); ok {
		value = numVal
	} else {
		// String or other value
		value = constraint.Value
	}

	return Fact{
		Variable: constraint.Variable,
		Operator: constraint.Operator,
		Value:    value,
	}
}

// ApplyAssumesToContext adds assumes constraints as facts to the context.
// Constraints are applied in order, so later assumes override earlier ones.
//
// requires: ctx != nil
func ApplyAssumesToContext(ctx *Context, assumes []types.Constraint) {
	for _, c := range assumes {
		fact := ConstraintToFact(c)
		if fact.Variable != "" {
			ctx.AddFact(fact)
		}
	}
}

// ExtractAssumeStmts extracts all assumes statements from a file.
func ExtractAssumeStmts(constraints []types.Constraint) []AssumeStmt {
	var assumes []AssumeStmt

	for _, c := range constraints {
		if c.Kind == "assumes" {
			assumes = append(assumes, AssumeStmt{
				Constraint: c,
				Line:       c.Line,
			})
		}
	}

	return assumes
}

// GetAssumesBeforeLine returns all assumes constraints that appear before the given line
// in the same function.
func GetAssumesBeforeLine(assumes []types.Constraint, targetLine int) []types.Constraint {
	var result []types.Constraint

	for _, c := range assumes {
		if c.Kind == "assumes" && c.Line < targetLine {
			result = append(result, c)
		}
	}

	return result
}

// BuildContextForLine builds a context containing all facts known at a specific line.
// This includes:
// - requires constraints (function preconditions)
// - assumes constraints that appear before this line
//
// returns: ctx != nil
func BuildContextForLine(funcConstraints FuncConstraints, assumes []types.Constraint, targetLine int) *Context {
	ctx := NewContext()

	// Add requires constraints as known facts
	for _, req := range funcConstraints.Requires {
		fact := ConstraintToFact(req)
		if fact.Variable != "" {
			ctx.AddFact(fact)
		}
	}

	// Add assumes constraints that appear before this line
	for _, c := range assumes {
		if c.Kind == "assumes" && c.Line < targetLine {
			fact := ConstraintToFact(c)
			if fact.Variable != "" {
				ctx.AddFact(fact)
			}
		}
	}

	return ctx
}

// FuncBodyInfo holds information about a function body for assumes processing.
type FuncBodyInfo struct {
	Name      string // Function name
	StartLine int    // Start line of function body
	EndLine   int    // End line of function body
}

// ExtractFuncBodyInfo extracts function body line information from source.
//
// requires: src != nil
// returns: result != nil (when err == nil)
func ExtractFuncBodyInfo(filename string, src []byte) (map[string]FuncBodyInfo, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	result := make(map[string]FuncBodyInfo)

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		if fn.Body == nil {
			return true
		}

		startPos := fset.Position(fn.Body.Lbrace)
		endPos := fset.Position(fn.Body.Rbrace)

		result[fn.Name.Name] = FuncBodyInfo{
			Name:      fn.Name.Name,
			StartLine: startPos.Line,
			EndLine:   endPos.Line,
		}

		return true
	})

	return result, nil
}

// AssignAssumesToFunctions assigns assumes constraints to their containing functions.
func AssignAssumesToFunctions(assumes []types.Constraint, funcBodies map[string]FuncBodyInfo) map[string][]types.Constraint {
	result := make(map[string][]types.Constraint)

	for _, c := range assumes {
		if c.Kind != "assumes" {
			continue
		}

		// Find which function this assumes belongs to
		for funcName, body := range funcBodies {
			if c.Line >= body.StartLine && c.Line <= body.EndLine {
				result[funcName] = append(result[funcName], c)
				break
			}
		}
	}

	return result
}

// ApplyReturnConstraintsToContext applies return constraints from a called function
// as facts about the assigned variables in the context.
//
// Return constraints use variable names like "result" or "ctx", but these need to
// map to actual assignment targets by position, not by name.
// Example: For `x, err := Parse()` with constraints `returns: r != nil` and `returns: e == nil`,
// the constraint on "r" (position 0) maps to "x", and "e" (position 1) maps to "err".
//
// For conditional constraints like `returns: result != nil (when err == nil)`:
// - The constraint is only applied if the condition is satisfied in the current context
// - The condition variable is mapped to the actual assignment target
// - If the condition cannot be evaluated, the constraint is NOT applied (conservative approach)
//
// requires: ctx != nil
func ApplyReturnConstraintsToContext(ctx *Context, assignment Assignment, funcConstraints FuncConstraints) {
	if len(funcConstraints.Returns) == 0 {
		return
	}

	// Build a mapping from constraint variable names to assignment targets
	// This is needed for evaluating conditions
	varToTarget := buildReturnVarToTargetMap(funcConstraints.ReturnNames, assignment.Targets)

	// Map return constraints to assignment targets by position
	for i, returnConstraint := range funcConstraints.Returns {
		// Check if we have a target for this position
		if i >= len(assignment.Targets) {
			break // More return constraints than targets
		}

		target := assignment.Targets[i]
		if target == "_" {
			continue // Skip blank identifiers
		}

		// Check if this constraint has a condition
		if returnConstraint.Condition != nil {
			// Evaluate the condition against the current context
			condResult := evaluateConditionAgainstContext(returnConstraint.Condition, ctx, varToTarget, assignment.Targets)
			if condResult != ConditionTrue {
				// Condition is not satisfied or unknown, skip this constraint
				continue
			}
		}

		// Create a fact for this target variable using the return constraint's
		// operator and value, but with the target's variable name
		fact := ConstraintToFact(returnConstraint)
		if fact.Operator != "" {
			fact.Variable = target // Replace constraint variable with assignment target
			ctx.AddFact(fact)
		}
	}
}

// buildReturnVarToTargetMap builds a mapping from return constraint variable names
// to actual assignment targets. This is used for evaluating conditions.
//
// For example, with returnNames ["result", "err"] and targets ["cfg", "e"],
// we get {"result": "cfg", "err": "e"}.
//
// For unnamed returns or common patterns (like "err" as last return), we also
// add heuristic mappings.
func buildReturnVarToTargetMap(returnNames []string, targets []string) map[string]string {
	result := make(map[string]string)

	// Map by position using named returns
	for i, name := range returnNames {
		if name != "" && i < len(targets) && targets[i] != "_" {
			result[name] = targets[i]
		}
	}

	// Heuristic: "err" often refers to the last return value in Go's (result, error) pattern
	if len(targets) >= 2 {
		lastTarget := targets[len(targets)-1]
		if lastTarget != "_" {
			// If "err" isn't already mapped, map it to the last target
			if _, exists := result["err"]; !exists {
				result["err"] = lastTarget
			}
		}
	}

	return result
}

// evaluateConditionAgainstContext evaluates a condition constraint against the current context.
// This is used to determine if a conditional return constraint should be applied.
//
// The condition variable is first mapped to the actual assignment target using varToTarget,
// then checked against facts in the context.
//
// requires: cond != nil
// requires: ctx != nil
func evaluateConditionAgainstContext(cond *types.Constraint, ctx *Context, varToTarget map[string]string, targets []string) ConditionResult {
	// Map the condition variable to the actual target variable
	targetVar := cond.Variable

	// First try the explicit mapping
	if mapped, exists := varToTarget[targetVar]; exists {
		targetVar = mapped
	} else if targetVar == "err" && len(targets) >= 2 {
		// Fallback: "err" typically refers to the last return in (result, error) pattern
		targetVar = targets[len(targets)-1]
	}

	// Skip if target is blank identifier
	if targetVar == "_" {
		return ConditionUnknown
	}

	// Get facts about the target variable
	facts := ctx.GetFactsForVariable(targetVar)
	if len(facts) == 0 {
		return ConditionUnknown // No facts known about this variable
	}

	// Evaluate the condition against known facts
	// For condition like `err == nil`, check if we have a fact `err == nil`
	for _, fact := range facts {
		if fact.Operator == cond.Operator {
			// Check if values match
			if cond.Value == "nil" {
				if fact.Value == nil {
					return ConditionTrue
				}
			} else if cond.Value == "true" && fact.Value == true {
				return ConditionTrue
			} else if cond.Value == "false" && fact.Value == false {
				return ConditionTrue
			}
		}

		// Handle inverse conditions
		// If condition is `err == nil` and we have fact `err != nil`, condition is false
		if cond.Operator == "==" && fact.Operator == "!=" {
			if cond.Value == "nil" && fact.Value == nil {
				return ConditionFalse
			}
		}
		if cond.Operator == "!=" && fact.Operator == "==" {
			if cond.Value == "nil" && fact.Value == nil {
				return ConditionFalse
			}
		}
	}

	return ConditionUnknown
}

// GetAssignmentsForFunction returns all assignments within a specific function
// that happen before a given line.
//
// returns: result != nil
func GetAssignmentsForFunction(assignments []Assignment, funcName string, beforeLine int) []Assignment {
	result := make([]Assignment, 0)
	for _, a := range assignments {
		if a.CallerFunc == funcName && a.Line < beforeLine {
			result = append(result, a)
		}
	}
	return result
}

// LiteralAssignment represents a variable assignment from a literal value.
// Used to track which variables have known literal values.
type LiteralAssignment struct {
	Variable   string // Variable name being assigned: "x"
	Value      string // Literal value: "5", "nil", `"hello"`
	Line       int    // Line number of the assignment
	CallerFunc string // Name of the function containing this assignment
}

// ExtractLiteralAssignments parses Go source and extracts all assignments from literal values.
// This finds patterns like `x := 5`, `x = -1`, `ptr := nil`, `s := "hello"`.
// Only simple literal assignments are tracked (not function calls, expressions, etc.).
//
// requires: src != nil
// returns: result != nil (when err == nil)
func ExtractLiteralAssignments(filename string, src []byte) ([]LiteralAssignment, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var assignments []LiteralAssignment

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		if fn.Body == nil {
			return true
		}

		callerFunc := fn.Name.Name

		// Inspect the function body for assignment statements
		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			assign, ok := inner.(*ast.AssignStmt)
			if !ok {
				return true
			}

			// Handle single assignments: x := 5 or x = 5
			if len(assign.Lhs) == len(assign.Rhs) {
				for i, lhs := range assign.Lhs {
					ident, ok := lhs.(*ast.Ident)
					if !ok {
						continue
					}
					if ident.Name == "_" {
						continue
					}

					rhs := assign.Rhs[i]
					literalValue := extractLiteralValue(rhs, src)
					if literalValue != "" {
						pos := fset.Position(assign.Pos())
						assignments = append(assignments, LiteralAssignment{
							Variable:   ident.Name,
							Value:      literalValue,
							Line:       pos.Line,
							CallerFunc: callerFunc,
						})
					}
				}
			}

			return true
		})

		return true
	})

	return assignments, nil
}

// extractLiteralValue extracts the literal value from an expression if it is a literal.
// Returns the string representation of the literal, or empty string if not a literal.
func extractLiteralValue(expr ast.Expr, src []byte) string {
	switch e := expr.(type) {
	case *ast.BasicLit:
		// Numbers, strings, etc.
		return e.Value
	case *ast.Ident:
		// nil, true, false
		if e.Name == "nil" || e.Name == "true" || e.Name == "false" {
			return e.Name
		}
	case *ast.UnaryExpr:
		// Handle negative numbers like -5
		if e.Op.String() == "-" {
			if lit, ok := e.X.(*ast.BasicLit); ok {
				return "-" + lit.Value
			}
		}
		// Handle address-of like &foo
		if e.Op.String() == "&" {
			return exprToStringSimple(expr, src)
		}
	}
	return ""
}

// exprToStringSimple converts a simple expression to its string representation.
// Used for extracting literal values from source.
func exprToStringSimple(expr ast.Expr, src []byte) string {
	start := int(expr.Pos()) - 1
	end := int(expr.End()) - 1
	if start >= 0 && end <= len(src) && start < end {
		return string(src[start:end])
	}
	return ""
}

// GetLiteralAssignmentsForFunction returns all literal assignments within a specific function
// that happen before a given line.
//
// returns: result != nil
func GetLiteralAssignmentsForFunction(assignments []LiteralAssignment, funcName string, beforeLine int) []LiteralAssignment {
	result := make([]LiteralAssignment, 0)
	for _, a := range assignments {
		if a.CallerFunc == funcName && a.Line < beforeLine {
			result = append(result, a)
		}
	}
	return result
}

// GetLatestLiteralValue returns the most recent literal value assigned to a variable
// before a given line in a function. This handles reassignment: later assignments
// override earlier ones.
// Returns the literal value and true if found, empty string and false otherwise.
func GetLatestLiteralValue(assignments []LiteralAssignment, funcName string, variable string, beforeLine int) (string, bool) {
	var latestValue string
	var latestLine int
	found := false

	for _, a := range assignments {
		if a.CallerFunc == funcName && a.Variable == variable && a.Line < beforeLine {
			if a.Line > latestLine {
				latestValue = a.Value
				latestLine = a.Line
				found = true
			}
		}
	}

	return latestValue, found
}

// ApplyLiteralAssignmentsToContext applies literal assignment facts to the context.
// For each variable with a known literal value, adds an equality fact: var == value.
// When the same variable has multiple assignments, only the most recent one before
// the target line is used.
//
// requires: ctx != nil
func ApplyLiteralAssignmentsToContext(ctx *Context, assignments []LiteralAssignment, funcName string, beforeLine int) {
	// Track the latest assignment for each variable
	latestAssignments := make(map[string]LiteralAssignment)

	for _, a := range assignments {
		if a.CallerFunc != funcName || a.Line >= beforeLine {
			continue
		}

		existing, exists := latestAssignments[a.Variable]
		if !exists || a.Line > existing.Line {
			latestAssignments[a.Variable] = a
		}
	}

	// Add facts for each variable with a known literal value
	for _, a := range latestAssignments {
		var value interface{}

		// Parse the literal value
		if a.Value == "nil" {
			value = nil
		} else if numVal, ok := ParseNumericValue(a.Value); ok {
			value = numVal
		} else {
			// String or other literal
			value = a.Value
		}

		// Add an equality fact: variable == value
		ctx.AddFact(Fact{
			Variable: a.Variable,
			Operator: "==",
			Value:    value,
		})
	}
}

// ErrorCheck represents an error check pattern in Go code.
// This tracks the pattern: `if err != nil { return/continue/break/panic }`
// After such a block, the code following knows the checked variable is nil.
type ErrorCheck struct {
	VarName       string // The variable being checked (usually "err")
	CheckLine     int    // Line of the `if err != nil {` statement
	AfterLine     int    // Line after which varName == nil is known (after the closing brace)
	CallerFunc    string // Name of the function containing this check
	ExitStatement string // "return", "continue", "break", or "panic"
}

// DetectErrorChecks parses Go source and detects error check patterns.
// These are patterns like:
//
//	if err != nil { return }
//	if err != nil { continue }
//	if err != nil { break }
//	if err != nil { panic(err) }
//
// After such a block, we know the checked variable is nil on the happy path.
//
// requires: src != nil
// returns: result != nil (when err == nil)
func DetectErrorChecks(filename string, src []byte) ([]ErrorCheck, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var checks []ErrorCheck

	ast.Inspect(file, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}

		if fn.Body == nil {
			return true
		}

		callerFunc := fn.Name.Name

		// Inspect the function body for if statements
		ast.Inspect(fn.Body, func(inner ast.Node) bool {
			ifStmt, ok := inner.(*ast.IfStmt)
			if !ok {
				return true
			}

			// Check if condition is `varName != nil`
			varName, isNilCheck := isNilCheckCondition(ifStmt.Cond)
			if !isNilCheck {
				return true
			}

			// Check if body is a single statement that exits: return, continue, break, panic
			exitStmt := getExitStatement(ifStmt.Body)
			if exitStmt == "" {
				return true
			}

			// This is a valid error check pattern!
			// The line after the if block is where we know varName == nil
			checkLine := fset.Position(ifStmt.Pos()).Line
			afterLine := fset.Position(ifStmt.End()).Line

			checks = append(checks, ErrorCheck{
				VarName:       varName,
				CheckLine:     checkLine,
				AfterLine:     afterLine,
				CallerFunc:    callerFunc,
				ExitStatement: exitStmt,
			})

			return true
		})

		return true
	})

	return checks, nil
}

// isNilCheckCondition checks if an expression is `varName != nil`.
// Returns the variable name and true if it matches the pattern.
func isNilCheckCondition(cond ast.Expr) (string, bool) {
	binExpr, ok := cond.(*ast.BinaryExpr)
	if !ok {
		return "", false
	}

	// Must be != operator
	if binExpr.Op != token.NEQ {
		return "", false
	}

	// One side must be an identifier, the other must be nil
	var varName string

	// Check if X is identifier and Y is nil
	if ident, ok := binExpr.X.(*ast.Ident); ok {
		if nilIdent, ok := binExpr.Y.(*ast.Ident); ok && nilIdent.Name == "nil" {
			varName = ident.Name
		}
	}

	// Check if Y is identifier and X is nil
	if varName == "" {
		if ident, ok := binExpr.Y.(*ast.Ident); ok {
			if nilIdent, ok := binExpr.X.(*ast.Ident); ok && nilIdent.Name == "nil" {
				varName = ident.Name
			}
		}
	}

	if varName == "" {
		return "", false
	}

	return varName, true
}

// getExitStatement checks if a block body contains only a single exit statement.
// Returns the type of exit: "return", "continue", "break", "panic", or "" if not an exit.
func getExitStatement(body *ast.BlockStmt) string {
	if body == nil || len(body.List) == 0 {
		return ""
	}

	// We accept a single statement or a block ending with an exit statement
	// For simplicity, check the last statement
	lastStmt := body.List[len(body.List)-1]

	switch stmt := lastStmt.(type) {
	case *ast.ReturnStmt:
		return "return"
	case *ast.BranchStmt:
		switch stmt.Tok {
		case token.CONTINUE:
			return "continue"
		case token.BREAK:
			return "break"
		}
	case *ast.ExprStmt:
		// Check for panic(...)
		if call, ok := stmt.X.(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
				return "panic"
			}
		}
	}

	return ""
}

// GetErrorChecksForFunction returns all error checks within a specific function
// that have completed (afterLine is before the target line).
//
// returns: result != nil
func GetErrorChecksForFunction(checks []ErrorCheck, funcName string, beforeLine int) []ErrorCheck {
	result := make([]ErrorCheck, 0)
	for _, c := range checks {
		// The error check must be in this function and its afterLine must be before our target
		if c.CallerFunc == funcName && c.AfterLine < beforeLine {
			result = append(result, c)
		}
	}
	return result
}

// ApplyErrorChecksToContext adds facts from error checks to the context.
// For each error check that has completed before the target line,
// we know the checked variable is nil.
//
// requires: ctx != nil
func ApplyErrorChecksToContext(ctx *Context, checks []ErrorCheck) {
	for _, check := range checks {
		// After `if err != nil { return }`, we know err == nil
		ctx.AddFact(Fact{
			Variable: check.VarName,
			Operator: "==",
			Value:    nil, // nil value
		})
	}
}
