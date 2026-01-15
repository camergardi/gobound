// Package solver verifies constraints hold at function boundaries.
package solver

import (
	"os"

	"github.com/gobound/gobound/pkg/types"
)

// Check verifies constraints in the given files.
// Returns diagnostics (errors and warnings). Always returns a non-nil slice.
//
// returns: diagnostics != nil
func Check(sets []*types.ConstraintSet) []types.Diagnostic {
	// Initialize as empty slice (not nil) for consistent API
	diagnostics := make([]types.Diagnostic, 0)

	// Build a global function constraints map from ALL files
	// This enables cross-file constraint checking
	globalFuncConstraints := make(map[string]FuncConstraints)

	// First pass: collect all function constraints from all files
	for _, set := range sets {
		if set == nil {
			continue
		}

		src, err := os.ReadFile(set.File)
		if err != nil {
			continue
		}

		// Build constraints for this file and merge into global map
		fileConstraints, err := BuildFuncConstraintsMap([]*types.ConstraintSet{set}, set.File, src)
		if err != nil {
			continue
		}

		// Merge into global map (later files override earlier ones if same function name)
		for funcName, fc := range fileConstraints {
			// Use qualified name with package to avoid collisions
			qualifiedName := set.Package + "." + funcName
			globalFuncConstraints[qualifiedName] = fc
			// Also store unqualified for same-package lookups
			globalFuncConstraints[funcName] = fc
		}
	}

	// Second pass: check each file using the global constraints map
	for _, set := range sets {
		if set == nil {
			continue
		}

		src, err := os.ReadFile(set.File)
		if err != nil {
			continue
		}

		// Check this file using the global constraints map
		fileDiags := CheckFileWithGlobalMap(set, src, globalFuncConstraints)
		diagnostics = append(diagnostics, fileDiags...)
	}

	return diagnostics
}

// CheckFileWithGlobalMap verifies constraints in a single file using a global constraints map.
// This enables checking calls to functions defined in other files.
//
// requires: set != nil
// requires: src != nil
// requires: globalFuncConstraints != nil
func CheckFileWithGlobalMap(set *types.ConstraintSet, src []byte, globalFuncConstraints map[string]FuncConstraints) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Extract function body info for assumes processing (local to this file)
	funcBodies, err := ExtractFuncBodyInfo(set.File, src)
	if err != nil {
		return nil
	}

	// Group assumes by function (local to this file)
	assumesByFunc := AssignAssumesToFunctions(set.Constraints, funcBodies)

	// Build local constraints map for context building (requires/returns of local functions)
	localFuncConstraints, err := BuildFuncConstraintsMap([]*types.ConstraintSet{set}, set.File, src)
	if err != nil {
		localFuncConstraints = make(map[string]FuncConstraints)
	}

	// Check function calls using the global map for callee constraints
	callDiags := checkFunctionCallsGlobal(set, src, globalFuncConstraints, localFuncConstraints, assumesByFunc, funcBodies)
	diagnostics = append(diagnostics, callDiags...)

	// Check return statements using local constraints
	returnDiags := checkReturnStatements(set, src, localFuncConstraints, assumesByFunc, funcBodies)
	diagnostics = append(diagnostics, returnDiags...)

	return diagnostics
}

// checkFunctionCallsGlobal checks all function call sites using a global constraints map.
func checkFunctionCallsGlobal(set *types.ConstraintSet, src []byte, globalFuncConstraints map[string]FuncConstraints, localFuncConstraints map[string]FuncConstraints, assumesByFunc map[string][]types.Constraint, funcBodies map[string]FuncBodyInfo) []types.Diagnostic {
	var diagnostics []types.Diagnostic

	// Extract call sites
	callSites, err := ExtractCallSites(set.File, src)
	if err != nil {
		return nil
	}

	// Extract assignments from function calls for return constraint propagation
	assignments, err := ExtractAssignments(set.File, src)
	if err != nil {
		assignments = nil // Continue without assignment tracking
	}

	// Extract literal assignments for value tracking (x := 5, y := nil, etc.)
	literalAssignments, err := ExtractLiteralAssignments(set.File, src)
	if err != nil {
		literalAssignments = nil // Continue without literal assignment tracking
	}

	// Detect error check patterns (if err != nil { return/continue/break/panic })
	errorChecks, err := DetectErrorChecks(set.File, src)
	if err != nil {
		errorChecks = nil // Continue without error check tracking
	}

	// For each call site, determine which function it's in and check it
	for _, call := range callSites {
		// Get the constraints for the called function from global map
		funcConstraints, exists := globalFuncConstraints[call.FuncName]
		if !exists {
			// Try with package prefix
			funcConstraints, exists = globalFuncConstraints[set.Package+"."+call.FuncName]
		}
		if !exists {
			continue // No constraints on this function
		}

		// Find which function this call is in
		callerFunc := findContainingFunction(call.Line, funcBodies)

		// Build context for this call site using LOCAL constraints (caller's requires)
		var ctx *Context
		if callerFunc != "" {
			callerConstraints := localFuncConstraints[callerFunc]
			assumes := assumesByFunc[callerFunc]
			ctx = BuildContextForLine(callerConstraints, assumes, call.Line)

			// Apply literal assignment facts (x := 5 means x == 5)
			ApplyLiteralAssignmentsToContext(ctx, literalAssignments, callerFunc, call.Line)

			// Apply error check facts BEFORE return constraints:
			// after `if err != nil { return }`, we know err == nil
			// This must happen before applyReturnConstraintsFromAssignments so
			// conditional constraints like `returns: x != nil (when err == nil)` can be evaluated
			relevantErrorChecks := GetErrorChecksForFunction(errorChecks, callerFunc, call.Line)
			ApplyErrorChecksToContext(ctx, relevantErrorChecks)

			// Apply return constraints from function call assignments before this line
			// Use global constraints map to get return constraints from any file
			// Note: Must be after error check facts are applied so conditional constraints work
			applyReturnConstraintsFromAssignments(ctx, assignments, callerFunc, call.Line, globalFuncConstraints)
		} else {
			ctx = NewContext()
		}

		// Check the call site
		callDiags := CheckCallSite(call, funcConstraints, ctx)
		diagnostics = append(diagnostics, callDiags...)
	}

	return diagnostics
}

// CheckFile verifies constraints in a single file.
//
// requires: set != nil
// requires: src != nil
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

	// Extract assignments from function calls for return constraint propagation
	assignments, err := ExtractAssignments(set.File, src)
	if err != nil {
		assignments = nil // Continue without assignment tracking
	}

	// Extract literal assignments for value tracking (x := 5, y := nil, etc.)
	literalAssignments, err := ExtractLiteralAssignments(set.File, src)
	if err != nil {
		literalAssignments = nil // Continue without literal assignment tracking
	}

	// Detect error check patterns (if err != nil { return/continue/break/panic })
	errorChecks, err := DetectErrorChecks(set.File, src)
	if err != nil {
		errorChecks = nil // Continue without error check tracking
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

			// Apply literal assignment facts (x := 5 means x == 5)
			ApplyLiteralAssignmentsToContext(ctx, literalAssignments, callerFunc, call.Line)

			// Apply error check facts BEFORE return constraints:
			// after `if err != nil { return }`, we know err == nil
			// This must happen before applyReturnConstraintsFromAssignments so
			// conditional constraints like `returns: x != nil (when err == nil)` can be evaluated
			relevantErrorChecks := GetErrorChecksForFunction(errorChecks, callerFunc, call.Line)
			ApplyErrorChecksToContext(ctx, relevantErrorChecks)

			// Apply return constraints from function call assignments before this line
			// Note: Must be after error check facts are applied so conditional constraints work
			applyReturnConstraintsFromAssignments(ctx, assignments, callerFunc, call.Line, funcConstraintsMap)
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

// applyReturnConstraintsFromAssignments applies return constraints from all function call
// assignments that occur before a given line within a function.
//
// For example, if we have:
//
//	ctx := NewContext()  // line 10, NewContext has "returns: ctx != nil"
//	UseContext(ctx)      // line 11, checking this call
//
// When checking the call at line 11, this function finds the assignment at line 10,
// looks up NewContext's return constraints, and adds "ctx != nil" as a fact to the context.
//
// requires: ctx != nil
// requires: funcConstraintsMap != nil
func applyReturnConstraintsFromAssignments(ctx *Context, assignments []Assignment, callerFunc string, beforeLine int, funcConstraintsMap map[string]FuncConstraints) {
	if assignments == nil {
		return
	}

	// Get all assignments in this function before the current line
	relevantAssignments := GetAssignmentsForFunction(assignments, callerFunc, beforeLine)

	for _, assignment := range relevantAssignments {
		// Look up the called function's constraints
		calledFuncConstraints, exists := funcConstraintsMap[assignment.FuncName]
		if !exists {
			continue
		}

		// Apply return constraints as facts about the assigned variables
		ApplyReturnConstraintsToContext(ctx, assignment, calledFuncConstraints)
	}
}
