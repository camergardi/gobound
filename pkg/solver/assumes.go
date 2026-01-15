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
// requires: ctx != nil
func ApplyReturnConstraintsToContext(ctx *Context, assignment Assignment, funcConstraints FuncConstraints) {
	if len(funcConstraints.Returns) == 0 {
		return
	}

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

		// Create a fact for this target variable using the return constraint's
		// operator and value, but with the target's variable name
		fact := ConstraintToFact(returnConstraint)
		if fact.Operator != "" {
			fact.Variable = target // Replace constraint variable with assignment target
			ctx.AddFact(fact)
		}
	}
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
