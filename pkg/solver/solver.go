// Package solver verifies constraints hold at function boundaries.
package solver

import (
	"os"

	"github.com/gobound/gobound/pkg/types"
)

// Check verifies constraints in the given files.
// Returns diagnostics (errors and warnings).
func Check(sets []*types.ConstraintSet) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	for _, set := range sets {
		if set == nil {
			continue
		}

		// Read the source file
		src, err := os.ReadFile(set.File)
		if err != nil {
			continue
		}

		// Check this file
		fileDiags := CheckFile(set, src)
		diagnostics = append(diagnostics, fileDiags...)
	}

	return diagnostics
}

// CheckFile verifies constraints in a single file.
func CheckFile(set *types.ConstraintSet, src []byte) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Build the function constraints map
	funcConstraintsMap, err := BuildFuncConstraintsMap([]*types.ConstraintSet{set}, set.File, src)
	if err != nil {
		return nil
	}

	// Extract function body info for assumes processing
	funcBodies, err := ExtractFuncBodyInfo(set.File, src)
	if err != nil {
		return nil
	}

	// Group assumes by function
	assumesByFunc := AssignAssumesToFunctions(set.Constraints, funcBodies)

	// Check function calls
	callDiags := checkFunctionCalls(set, src, funcConstraintsMap, assumesByFunc, funcBodies)
	diagnostics = append(diagnostics, callDiags...)

	// Check return statements
	returnDiags := checkReturnStatements(set, src, funcConstraintsMap, assumesByFunc, funcBodies)
	diagnostics = append(diagnostics, returnDiags...)

	return diagnostics
}

// checkFunctionCalls checks all function call sites in the file.
func checkFunctionCalls(set *types.ConstraintSet, src []byte, funcConstraintsMap map[string]FuncConstraints, assumesByFunc map[string][]types.Constraint, funcBodies map[string]FuncBodyInfo) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Extract call sites
	callSites, err := ExtractCallSites(set.File, src)
	if err != nil {
		return nil
	}

	// For each call site, determine which function it's in and check it
	for _, call := range callSites {
		// Get the constraints for the called function
		funcConstraints, exists := funcConstraintsMap[call.FuncName]
		if !exists {
			continue // No constraints on this function
		}

		// Find which function this call is in
		callerFunc := findContainingFunction(call.Line, funcBodies)

		// Build context for this call site
		var ctx *Context
		if callerFunc != "" {
			callerConstraints := funcConstraintsMap[callerFunc]
			assumes := assumesByFunc[callerFunc]
			ctx = BuildContextForLine(callerConstraints, assumes, call.Line)
		} else {
			ctx = NewContext()
		}

		// Check the call site
		callDiags := CheckCallSite(call, funcConstraints, ctx)
		diagnostics = append(diagnostics, callDiags...)
	}

	return diagnostics
}

// checkReturnStatements checks all return statements in the file.
func checkReturnStatements(set *types.ConstraintSet, src []byte, funcConstraintsMap map[string]FuncConstraints, assumesByFunc map[string][]types.Constraint, funcBodies map[string]FuncBodyInfo) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Extract return statements
	returnStmts, err := ExtractReturnStmts(set.File, src)
	if err != nil {
		return nil
	}

	// For each return statement, check it against the function's returns constraints
	for _, ret := range returnStmts {
		// Get the constraints for the containing function
		funcConstraints, exists := funcConstraintsMap[ret.FuncName]
		if !exists {
			continue // No constraints on this function
		}

		// Build context for this return statement
		assumes := assumesByFunc[ret.FuncName]
		ctx := BuildContextForLine(funcConstraints, assumes, ret.Line)

		// Check the return statement
		retDiags := CheckReturnStmt(ret, funcConstraints, ctx)
		diagnostics = append(diagnostics, retDiags...)
	}

	return diagnostics
}

// findContainingFunction finds which function contains a given line.
func findContainingFunction(line int, funcBodies map[string]FuncBodyInfo) string {
	for funcName, body := range funcBodies {
		if line >= body.StartLine && line <= body.EndLine {
			return funcName
		}
	}
	return ""
}

// CheckSource is a convenience function to check a source string directly.
// Useful for testing.
func CheckSource(filename string, src []byte, constraints []types.Constraint) []types.Diagnostic {
	set := &types.ConstraintSet{
		File:        filename,
		Package:     "main",
		Constraints: constraints,
	}

	return CheckFile(set, src)
}
