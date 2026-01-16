// Package analyzer provides the go/analysis integration for gobound.
package analyzer

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	gotypes "go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/gobound/gobound/pkg/builtins"
	"github.com/gobound/gobound/pkg/parser"
	"github.com/gobound/gobound/pkg/stdlib"
	"github.com/gobound/gobound/pkg/types"
)

// Analyzer is the gobound analyzer for use with go/analysis framework.
var Analyzer = &analysis.Analyzer{
	Name:     "gobound",
	Doc:      "verifies constraint annotations (requires/returns/assumes) on function boundaries",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

// funcInfo holds parsed constraint information for a function.
type funcInfo struct {
	name             string
	requires         []types.Constraint
	returns          []types.Constraint
	paramNames       []string
	receiverName     string // Receiver name for methods (e.g., "c" for func (c *Config) Method())
	decl             *ast.FuncDecl
	inferredRequires []inferredConstraint // Constraints inferred from callee requires via parameter passthrough
}

// inferredConstraint tracks a constraint inferred from call analysis.
type inferredConstraint struct {
	paramName  string           // Parameter that needs the constraint
	constraint types.Constraint // The inferred constraint
	source     constraintSource // Provenance for error messages
}

// constraintSource tracks how a constraint was inferred.
type constraintSource struct {
	calledFunc  string   // Directly called function
	calledParam string   // Parameter name in callee
	chain       []string // Full chain: ["g", "h", "k"]
	depth       int      // Inference depth
}

// parameterPassthrough records when a param flows directly to a callee.
type parameterPassthrough struct {
	callerFunc    string    // Function containing the call
	callerParam   string    // Parameter name in caller
	calleeFunc    string    // Function being called
	calleeParam   int       // Index in callee's params (0-based)
	callPos       token.Pos // Position of the call
	wasReassigned bool      // True if param was reassigned before call
}

// assumeInfo tracks an assumes comment and its location.
type assumeInfo struct {
	constraint types.Constraint
	line       int
}

// literalAssignment tracks a variable assigned from a literal value.
// Used for assignment tracking: when x := 5, later uses of x use value 5.
type literalAssignment struct {
	variable string // Variable name: "x"
	value    int64  // Numeric value: 5, -1, 0
	isNil    bool   // True if assigned nil
	isNonNil bool   // True if assigned from non-nil expression (&x, new(), make())
	line     int    // Line number of assignment
}

// returnFact tracks a fact about a variable derived from a function's return constraints.
// Used for return propagation: when cfg := NewConfig() and NewConfig has "returns: result != nil",
// the variable cfg gets the fact "cfg != nil".
type returnFact struct {
	variable           string            // Variable name: "cfg"
	fact               types.Constraint  // The constraint as a fact about the variable
	line               int               // Line number of assignment
	condition          *types.Constraint // Optional condition for when this fact applies: "(when err == nil)"
	conditionTargetVar string            // The actual variable name the condition refers to (e.g., "e" when assigned as second return)
}

// errorCheck tracks an error check pattern like `if err != nil { return }`.
// After such a pattern, we know the error variable is nil on the success path.
type errorCheck struct {
	varName   string // The variable being checked (usually "err")
	checkLine int    // Line of the `if err != nil {` statement
	afterLine int    // Line after which varName == nil is known (after the closing brace)
}

// parameterFact tracks a constraint on a function parameter.
// Used to propagate requires constraints: if outer() requires x != nil,
// then uses of x inside outer() satisfy != nil checks.
type parameterFact struct {
	paramName       string           // Parameter name: "x"
	constraint      types.Constraint // The constraint from requires
	invalidAfterPos token.Pos        // Position after which this fact is invalid (due to reassignment), 0 if never invalidated
}

// variableAlias tracks when a variable is assigned from another variable.
// Used to propagate parameter constraints through assignments: modified := original
type variableAlias struct {
	variable string    // The new variable: "modified"
	aliasOf  string    // The original variable: "original"
	pos      token.Pos // Position of the assignment
}

// ifBranchFact tracks a fact that holds within a specific code range.
// Used for if-statement conditions: inside `if x != nil { ... }`, x is known non-nil.
type ifBranchFact struct {
	varName    string           // Variable name: "x"
	constraint types.Constraint // The constraint that holds
	startPos   token.Pos        // Start of the range where fact holds
	endPos     token.Pos        // End of the range where fact holds
}

// typeAssertInfo tracks information about a type assertion assignment.
// Used for tracking patterns like: v, ok := x.(Type)
type typeAssertInfo struct {
	valueVar             string // The variable receiving the asserted value: "v"
	okVar                string // The variable receiving the ok boolean: "ok"
	isPointerOrInterface bool   // Whether the asserted type is a pointer or interface
}

// mapLookupInfo tracks information about a map lookup assignment.
// Used for tracking patterns like: v, ok := m[k]
type mapLookupInfo struct {
	valueVar             string // The variable receiving the map value: "v"
	okVar                string // The variable receiving the ok boolean: "ok"
	isPointerOrInterface bool   // Whether the map value type is a pointer or interface
}

// run executes the gobound analyzer on a package.
//
// requires: pass != nil
// returns: result == nil (always returns nil result)
func run(pass *analysis.Pass) (interface{}, error) {
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Use the parser package to extract constraints from all files
	constraintSets, err := parser.ParseFiles(pass.Fset, pass.Files)
	if err != nil {
		return nil, err
	}

	// Build function constraints map from parsed constraints
	funcConstraints := buildFuncConstraintsMap(pass, insp, constraintSets)

	// Collect assumes from function bodies
	funcAssumes := collectAllAssumes(pass, constraintSets, funcConstraints)

	// Collect literal assignments from function bodies (for assignment tracking)
	funcLiteralAssignments := collectAllLiteralAssignments(pass, insp, funcConstraints)

	// Collect variable aliases (for propagating constraints through assignments)
	funcVariableAliases := collectVariableAliases(pass, insp, funcConstraints)

	// Collect parameter reassignments (to invalidate parameter facts after reassignment)
	funcParamReassignments := collectParameterReassignments(pass, insp, funcConstraints)

	// Collect parameter passthroughs (for transitive constraint inference)
	funcPassthroughs := collectParameterPassthroughs(pass, insp, funcConstraints,
		funcVariableAliases, funcParamReassignments)

	// Infer transitive constraints (fixed-point iteration)
	maxDepth := 3 // Default depth limit for transitive inference
	inferTransitiveConstraints(funcConstraints, funcPassthroughs, maxDepth)

	// Collect return facts from function call assignments (for return propagation)
	funcReturnFacts := collectAllReturnFacts(pass, insp, funcConstraints)

	// Collect error check patterns (for error-path awareness)
	funcErrorChecks := collectAllErrorChecks(pass, insp, funcConstraints)

	// Collect parameter facts from requires annotations
	funcParameterFacts := collectParameterFacts(funcConstraints)

	// Collect if-branch facts from if-statement conditions
	funcIfBranchFacts := collectAllIfBranchFacts(pass, insp, funcConstraints)

	// Check call sites
	checkAllCallSites(pass, insp, funcConstraints, funcAssumes, funcLiteralAssignments, funcVariableAliases, funcParamReassignments, funcReturnFacts, funcErrorChecks, funcParameterFacts, funcIfBranchFacts)

	// Check return statements
	checkAllReturnStmts(pass, insp, funcConstraints, funcAssumes, funcLiteralAssignments, funcReturnFacts, funcErrorChecks, funcParameterFacts, funcIfBranchFacts)

	return nil, nil
}

// buildFuncConstraintsMap builds a map of function name to constraint info.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func buildFuncConstraintsMap(pass *analysis.Pass, insp *inspector.Inspector, constraintSets []*types.ConstraintSet) map[string]*funcInfo {
	funcConstraints := make(map[string]*funcInfo)

	// First, collect all function declarations and their parameter names
	nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}
	insp.Preorder(nodeFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		info := &funcInfo{
			name: fn.Name.Name,
			decl: fn,
		}

		// Extract receiver name for methods (e.g., func (c *Config) Method())
		if fn.Recv != nil && len(fn.Recv.List) > 0 {
			recv := fn.Recv.List[0]
			if len(recv.Names) > 0 {
				info.receiverName = recv.Names[0].Name
			}
		}

		// Extract parameter names
		if fn.Type.Params != nil {
			for _, field := range fn.Type.Params.List {
				for _, name := range field.Names {
					info.paramNames = append(info.paramNames, name.Name)
				}
			}
		}

		funcConstraints[fn.Name.Name] = info
	})

	// Now associate constraints with functions
	for _, cs := range constraintSets {
		for _, c := range cs.Constraints {
			if c.Kind == "assumes" {
				continue // assumes are handled separately
			}

			// Find the function this constraint belongs to
			funcName := findFunctionForConstraint(pass, c, funcConstraints)
			if funcName == "" {
				continue
			}

			info := funcConstraints[funcName]
			if info == nil {
				continue
			}

			switch c.Kind {
			case "requires":
				info.requires = append(info.requires, c)
			case "returns":
				info.returns = append(info.returns, c)
			}
		}
	}

	return funcConstraints
}

// findFunctionForConstraint finds which function a constraint belongs to.
// The constraint must be in the same file as the function declaration.
// For deterministic results when multiple functions have the same distance,
// selects the function with the alphabetically smallest name.
//
// requires: pass != nil
func findFunctionForConstraint(pass *analysis.Pass, c types.Constraint, funcConstraints map[string]*funcInfo) string {
	constraintLine := c.Line
	constraintFile := c.File

	var bestFunc string
	bestDist := int(^uint(0) >> 1) // Max int

	for funcName, info := range funcConstraints {
		if info.decl == nil {
			continue
		}
		funcPos := pass.Fset.Position(info.decl.Pos())
		funcLine := funcPos.Line
		funcFile := funcPos.Filename

		// The constraint must be in the same file as the function declaration
		if constraintFile != funcFile {
			continue
		}

		// The constraint should be before the function declaration
		if funcLine > constraintLine {
			dist := funcLine - constraintLine
			// Use < for distance, but for ties use <= with alphabetic comparison
			// This ensures deterministic results regardless of map iteration order
			if dist < bestDist || (dist == bestDist && (bestFunc == "" || funcName < bestFunc)) {
				bestDist = dist
				bestFunc = funcName
			}
		}
	}

	return bestFunc
}

// collectAllAssumes collects assumes comments from all function bodies.
//
// requires: pass != nil
// returns: result != nil
func collectAllAssumes(pass *analysis.Pass, constraintSets []*types.ConstraintSet, funcConstraints map[string]*funcInfo) map[string][]assumeInfo {
	funcAssumes := make(map[string][]assumeInfo)

	for _, cs := range constraintSets {
		for _, c := range cs.Constraints {
			if c.Kind != "assumes" {
				continue
			}

			// Find which function contains this assumes
			for funcName, info := range funcConstraints {
				if info.decl == nil || info.decl.Body == nil {
					continue
				}

				bodyStart := pass.Fset.Position(info.decl.Body.Pos())
				bodyEnd := pass.Fset.Position(info.decl.Body.End())

				if c.Line > bodyStart.Line && c.Line < bodyEnd.Line {
					funcAssumes[funcName] = append(funcAssumes[funcName], assumeInfo{
						constraint: c,
						line:       c.Line,
					})
					break
				}
			}
		}
	}

	return funcAssumes
}

// collectAllLiteralAssignments collects literal assignments from all function bodies.
// This tracks assignments like x := 5 or x = -1 to use the value for constraint checking.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectAllLiteralAssignments(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]literalAssignment {
	result := make(map[string][]literalAssignment)

	assignFilter := []ast.Node{(*ast.AssignStmt)(nil)}
	insp.Preorder(assignFilter, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)

		// Only process single assignments (x := 5, not x, y := 1, 2)
		if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return
		}

		// Get the variable name
		ident, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return
		}

		// Find which function this assignment is in
		assignPos := pass.Fset.Position(assign.Pos())
		funcName := findContainingFunctionInFile(pass, assign.Pos(), funcConstraints)
		if funcName == "" {
			return
		}

		// Try to extract a literal value from RHS
		rhs := assign.Rhs[0]

		// Check for nil
		if rhsIdent, ok := rhs.(*ast.Ident); ok && rhsIdent.Name == "nil" {
			result[funcName] = append(result[funcName], literalAssignment{
				variable: ident.Name,
				isNil:    true,
				line:     assignPos.Line,
			})
			return
		}

		// Check for integer literal
		if lit, ok := rhs.(*ast.BasicLit); ok && lit.Kind == token.INT {
			if val, err := strconv.ParseInt(lit.Value, 0, 64); err == nil {
				result[funcName] = append(result[funcName], literalAssignment{
					variable: ident.Name,
					value:    val,
					line:     assignPos.Line,
				})
			}
			return
		}

		// Check for negative integer like -5
		if unary, ok := rhs.(*ast.UnaryExpr); ok && unary.Op == token.SUB {
			if lit, ok := unary.X.(*ast.BasicLit); ok && lit.Kind == token.INT {
				if val, err := strconv.ParseInt(lit.Value, 0, 64); err == nil {
					result[funcName] = append(result[funcName], literalAssignment{
						variable: ident.Name,
						value:    -val,
						line:     assignPos.Line,
					})
				}
			}
			return
		}

		// Check for non-nil expressions: &x, new(), make(), composite literals
		if isNonNilExpr(rhs, pass.TypesInfo) {
			result[funcName] = append(result[funcName], literalAssignment{
				variable: ident.Name,
				isNonNil: true,
				line:     assignPos.Line,
			})
		}
	})

	return result
}

// collectVariableAliases collects variable-to-variable assignments.
// When modified := original, we track that modified is an alias of original.
// This allows parameter constraints to propagate through assignments.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectVariableAliases(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]variableAlias {
	result := make(map[string][]variableAlias)

	assignFilter := []ast.Node{(*ast.AssignStmt)(nil)}
	insp.Preorder(assignFilter, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)

		// Only process single assignments
		if len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return
		}

		// Get the variable name on LHS
		lhsIdent, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return
		}

		// Check if RHS is also an identifier (variable-to-variable assignment)
		rhsIdent, ok := assign.Rhs[0].(*ast.Ident)
		if !ok || rhsIdent.Name == "nil" {
			return
		}

		// Find which function this assignment is in
		funcName := findContainingFunctionInFile(pass, assign.Pos(), funcConstraints)
		if funcName == "" {
			return
		}

		result[funcName] = append(result[funcName], variableAlias{
			variable: lhsIdent.Name,
			aliasOf:  rhsIdent.Name,
			pos:      assign.Pos(),
		})
	})

	return result
}

// collectParameterReassignments finds where parameters are reassigned.
// This invalidates parameter facts after the reassignment point.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil (map from funcName to map from paramName to invalidation position)
func collectParameterReassignments(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string]map[string]token.Pos {
	result := make(map[string]map[string]token.Pos)

	assignFilter := []ast.Node{(*ast.AssignStmt)(nil)}
	insp.Preorder(assignFilter, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)

		// Process all LHS identifiers
		for _, lhs := range assign.Lhs {
			ident, ok := lhs.(*ast.Ident)
			if !ok {
				continue
			}

			// Find which function this assignment is in
			funcName := findContainingFunctionInFile(pass, assign.Pos(), funcConstraints)
			if funcName == "" {
				continue
			}

			// Check if this is a parameter name
			info, exists := funcConstraints[funcName]
			if !exists {
				continue
			}

			isParam := false
			for _, paramName := range info.paramNames {
				if paramName == ident.Name {
					isParam = true
					break
				}
			}
			// Also check receiver
			if info.receiverName == ident.Name {
				isParam = true
			}

			if !isParam {
				continue
			}

			// This is a reassignment of a parameter - only track the first reassignment
			if result[funcName] == nil {
				result[funcName] = make(map[string]token.Pos)
			}
			if _, alreadyTracked := result[funcName][ident.Name]; !alreadyTracked {
				result[funcName][ident.Name] = assign.Pos()
			}
		}
	})

	return result
}

// collectParameterPassthroughs collects information about parameters that are passed
// directly to callee functions. This enables inference of transitive constraints.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectParameterPassthroughs(
	pass *analysis.Pass,
	insp *inspector.Inspector,
	funcConstraints map[string]*funcInfo,
	funcVariableAliases map[string][]variableAlias,
	funcParamReassignments map[string]map[string]token.Pos,
) map[string][]parameterPassthrough {
	result := make(map[string][]parameterPassthrough)

	callFilter := []ast.Node{(*ast.CallExpr)(nil)}
	insp.Preorder(callFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

		// Get the callee function name
		calleeName := getFuncName(call.Fun)
		if calleeName == "" {
			return
		}

		// Find which function contains this call
		callerFunc := findContainingFunctionInFile(pass, call.Pos(), funcConstraints)
		if callerFunc == "" {
			return
		}

		// Get caller's function info
		callerInfo, ok := funcConstraints[callerFunc]
		if !ok {
			return
		}

		// Build alias map for this caller (variable -> original)
		aliasMap := make(map[string]string)
		for _, va := range funcVariableAliases[callerFunc] {
			if va.pos < call.Pos() {
				aliasMap[va.variable] = va.aliasOf
			}
		}

		// Get reassignments for the caller
		reassignments := funcParamReassignments[callerFunc]

		// Check each argument
		for argIdx, arg := range call.Args {
			paramName, wasReassigned := traceToParameter(
				arg,
				callerInfo.paramNames,
				callerInfo.receiverName,
				aliasMap,
				reassignments,
				call.Pos(),
			)
			if paramName == "" {
				continue
			}

			pt := parameterPassthrough{
				callerFunc:    callerFunc,
				callerParam:   paramName,
				calleeFunc:    calleeName,
				calleeParam:   argIdx,
				callPos:       call.Pos(),
				wasReassigned: wasReassigned,
			}
			result[callerFunc] = append(result[callerFunc], pt)
		}
	})

	return result
}

// traceToParameter checks if expr traces back to a parameter.
// Returns (paramName, wasReassigned) or ("", false) if not a passthrough.
func traceToParameter(
	expr ast.Expr,
	paramNames []string,
	receiverName string,
	aliases map[string]string,
	reassignments map[string]token.Pos,
	callPos token.Pos,
) (paramName string, wasReassigned bool) {
	// Must be an identifier
	ident, ok := expr.(*ast.Ident)
	if !ok {
		return "", false
	}

	varName := ident.Name

	// Follow alias chain with visited set to prevent loops
	visited := make(map[string]bool)
	for {
		if visited[varName] {
			// Cycle detected, stop
			break
		}
		visited[varName] = true

		// Check if this is a parameter
		isParam := false
		for _, pn := range paramNames {
			if pn == varName {
				isParam = true
				break
			}
		}
		if receiverName != "" && varName == receiverName {
			isParam = true
		}

		if isParam {
			// Check if parameter was reassigned before callPos
			if reassignPos, wasReassignedBefore := reassignments[varName]; wasReassignedBefore {
				if reassignPos < callPos {
					return varName, true
				}
			}
			return varName, false
		}

		// Not a parameter directly, check if it's an alias
		aliasOf, hasAlias := aliases[varName]
		if !hasAlias {
			// Not an alias, not a parameter
			return "", false
		}
		varName = aliasOf
	}

	return "", false
}

// inferTransitiveConstraints performs fixed-point iteration to infer constraints.
// It propagates callee requires constraints to callers through parameter passthroughs.
func inferTransitiveConstraints(
	funcConstraints map[string]*funcInfo,
	passthroughs map[string][]parameterPassthrough,
	maxDepth int,
) {
	if maxDepth == 0 {
		return // Inference disabled
	}

	// Build reverse call graph: callee -> list of passthroughs that call it
	reverseGraph := buildReverseCallGraph(passthroughs)

	// Fixed-point iteration (max 1000 iterations to prevent infinite loops)
	for iteration := 0; iteration < 1000; iteration++ {
		changed := false

		// For each function that has requires (explicit or inferred)
		for funcName, info := range funcConstraints {
			// Get all requires for this function (explicit + inferred)
			allRequires := getAllRequires(info)
			if len(allRequires) == 0 {
				continue
			}

			// Find all passthroughs where this function is the callee
			callerPassthroughs := reverseGraph[funcName]

			for _, pt := range callerPassthroughs {
				if pt.wasReassigned {
					// Parameter was reassigned before the call, can't propagate constraint
					continue
				}

				// Check if calleeParam index is valid
				if pt.calleeParam >= len(info.paramNames) {
					continue
				}
				calleeParamName := info.paramNames[pt.calleeParam]

				// For each requires constraint on the callee
				for _, req := range allRequires {
					// Only propagate constraints that apply to the parameter being passed
					if req.constraint.Variable != calleeParamName {
						continue
					}

					// Calculate new depth
					newDepth := req.source.depth + 1
					if maxDepth > 0 && newDepth > maxDepth {
						continue // Depth limit reached
					}

					// Create inferred constraint for the caller
					// Rewrite the constraint variable to use the caller's param name
					newConstraint := types.Constraint{
						Variable: pt.callerParam,
						Operator: req.constraint.Operator,
						Value:    req.constraint.Value,
						Raw:      pt.callerParam + " " + req.constraint.Operator + " " + req.constraint.Value,
						Kind:     "requires",
					}

					// Build the chain: caller -> ... -> original source
					var newChain []string
					if len(req.source.chain) == 0 {
						// First level inference: chain is [callee]
						newChain = []string{funcName}
					} else {
						// Deeper inference: prepend callee to existing chain
						newChain = append([]string{funcName}, req.source.chain...)
					}

					newInferred := inferredConstraint{
						paramName:  pt.callerParam,
						constraint: newConstraint,
						source: constraintSource{
							calledFunc:  funcName,
							calledParam: calleeParamName,
							chain:       newChain,
							depth:       newDepth,
						},
					}

					// Add to caller's inferred requires if not already present
					callerInfo := funcConstraints[pt.callerFunc]
					if callerInfo != nil && !hasInferredConstraint(callerInfo, newInferred) {
						callerInfo.inferredRequires = append(callerInfo.inferredRequires, newInferred)
						changed = true
					}
				}
			}
		}

		if !changed {
			break // Fixed-point reached
		}
	}
}

// getAllRequires returns explicit and inferred requires as a unified slice of inferredConstraint.
// Explicit requires are converted to inferredConstraint with depth 0.
func getAllRequires(info *funcInfo) []inferredConstraint {
	var result []inferredConstraint

	// Add explicit requires with depth 0
	for _, req := range info.requires {
		result = append(result, inferredConstraint{
			paramName:  req.Variable,
			constraint: req,
			source: constraintSource{
				depth: 0,
			},
		})
	}

	// Add already inferred requires
	result = append(result, info.inferredRequires...)

	return result
}

// hasInferredConstraint checks if an equivalent constraint already exists
// (either explicit or inferred). This prevents duplicate inferred constraints
// and avoids adding inferred constraints when explicit ones already exist.
func hasInferredConstraint(info *funcInfo, c inferredConstraint) bool {
	// Check explicit requires first
	for _, existing := range info.requires {
		if existing.Variable == c.paramName &&
			existing.Operator == c.constraint.Operator &&
			existing.Value == c.constraint.Value {
			return true // Explicit constraint already exists
		}
	}
	// Check already inferred constraints
	for _, existing := range info.inferredRequires {
		if existing.paramName == c.paramName &&
			existing.constraint.Operator == c.constraint.Operator &&
			existing.constraint.Value == c.constraint.Value {
			return true
		}
	}
	return false
}

// buildReverseCallGraph creates a callee -> callers mapping from passthroughs.
// The key is the callee function name, and the value is all passthroughs that call it.
func buildReverseCallGraph(passthroughs map[string][]parameterPassthrough) map[string][]parameterPassthrough {
	result := make(map[string][]parameterPassthrough)

	for _, pts := range passthroughs {
		for _, pt := range pts {
			result[pt.calleeFunc] = append(result[pt.calleeFunc], pt)
		}
	}

	return result
}

// collectAllReturnFacts collects facts from function call assignments.
// When cfg := NewConfig() and NewConfig has "returns: result != nil",
// the variable cfg gets the fact "cfg != nil".
// Also collects facts from stdlib function calls (e.g., os.ReadFile, strings.Split).
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectAllReturnFacts(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]returnFact {
	result := make(map[string][]returnFact)

	assignFilter := []ast.Node{(*ast.AssignStmt)(nil)}
	insp.Preorder(assignFilter, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)

		// Must have exactly one RHS that is a function call
		if len(assign.Rhs) != 1 {
			return
		}

		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok {
			return
		}

		// Get the function name being called
		calledFunc := getFuncName(call.Fun)
		if calledFunc == "" {
			return
		}

		// Find which function this assignment is in
		assignPos := pass.Fset.Position(assign.Pos())
		funcName := findContainingFunctionInFile(pass, assign.Pos(), funcConstraints)
		if funcName == "" {
			return
		}

		// First, try to look up constraints for the called function (local project functions)
		calledInfo, hasLocalConstraints := funcConstraints[calledFunc]
		if hasLocalConstraints && len(calledInfo.returns) > 0 {
			// Map return constraints to assigned variables by position
			// For x, err := Parse(), returns[0] maps to x, returns[1] maps to err
			for i, returnConstraint := range calledInfo.returns {
				if i >= len(assign.Lhs) {
					break
				}

				lhs, ok := assign.Lhs[i].(*ast.Ident)
				if !ok || lhs.Name == "_" {
					continue
				}

				// Create a fact about this variable based on the return constraint
				fact := types.Constraint{
					Variable: lhs.Name,
					Operator: returnConstraint.Operator,
					Value:    returnConstraint.Value,
					Kind:     "fact", // Internal marker
				}

				rf := returnFact{
					variable:  lhs.Name,
					fact:      fact,
					line:      assignPos.Line,
					condition: returnConstraint.Condition,
				}

				// If there's a condition, map its variable to the actual assigned variable
				// e.g., for "returns: result != nil (when err == nil)" with "cfg, e := Parse()"
				// the condition variable "err" should map to "e"
				if returnConstraint.Condition != nil {
					condVar := returnConstraint.Condition.Variable
					// Try to find which position the condition variable refers to
					// In Go error patterns, "err" typically refers to the last return value
					if condVar == "err" && len(assign.Lhs) >= 2 {
						if lastLhs, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident); ok {
							rf.conditionTargetVar = lastLhs.Name
						}
					}
				}

				result[funcName] = append(result[funcName], rf)
			}
			return
		}

		// If no local constraints, check stdlib facts
		pkgName, fnName := getStdlibFuncPath(pass, call.Fun)
		if pkgName == "" || fnName == "" {
			return
		}

		stdlibFact := stdlib.LookupByParts(pkgName, fnName)
		if stdlibFact == nil || len(stdlibFact.ReturnFacts) == 0 {
			return
		}

		// Map stdlib return facts to assigned variables by position
		for _, stdReturnFact := range stdlibFact.ReturnFacts {
			pos := stdReturnFact.Position
			if pos >= len(assign.Lhs) {
				continue
			}

			lhs, ok := assign.Lhs[pos].(*ast.Ident)
			if !ok || lhs.Name == "_" {
				continue
			}

			// Create a fact about this variable based on the stdlib return fact
			fact := types.Constraint{
				Variable: lhs.Name,
				Operator: stdReturnFact.Constraint.Operator,
				Value:    stdReturnFact.Constraint.Value,
				Kind:     "fact", // Internal marker
			}

			rf := returnFact{
				variable:  lhs.Name,
				fact:      fact,
				line:      assignPos.Line,
				condition: stdReturnFact.Condition,
			}

			// If there's a condition, map its variable to the actual assigned variable
			// e.g., for condition "err == nil" with "data, e := os.ReadFile(path)"
			// the condition variable "err" should map to "e"
			if stdReturnFact.Condition != nil {
				condVar := stdReturnFact.Condition.Variable
				// In Go error patterns, "err" typically refers to the last return value
				if condVar == "err" && len(assign.Lhs) >= 2 {
					if lastLhs, ok := assign.Lhs[len(assign.Lhs)-1].(*ast.Ident); ok {
						rf.conditionTargetVar = lastLhs.Name
					}
				}
			}

			result[funcName] = append(result[funcName], rf)
		}
	})

	return result
}

// collectAllErrorChecks collects error check patterns from all function bodies.
// Detects patterns like: if err != nil { return }
// After such a pattern, we know the checked variable is nil on the success path.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectAllErrorChecks(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]errorCheck {
	result := make(map[string][]errorCheck)

	ifFilter := []ast.Node{(*ast.IfStmt)(nil)}
	insp.Preorder(ifFilter, func(n ast.Node) {
		ifStmt := n.(*ast.IfStmt)

		// Check if condition is `varName != nil`
		varName, isNilCheck := isNilCheckCondition(ifStmt.Cond)
		if !isNilCheck {
			return
		}

		// Check if body exits: return, continue, break, panic
		if !hasExitStatement(ifStmt.Body) {
			return
		}

		// Find which function this if statement is in
		ifPos := pass.Fset.Position(ifStmt.Pos())
		funcName := findContainingFunctionInFile(pass, ifStmt.Pos(), funcConstraints)
		if funcName == "" {
			return
		}

		// This is a valid error check pattern!
		// The line after the if block is where we know varName == nil
		checkLine := ifPos.Line
		afterLine := pass.Fset.Position(ifStmt.End()).Line

		result[funcName] = append(result[funcName], errorCheck{
			varName:   varName,
			checkLine: checkLine,
			afterLine: afterLine,
		})
	})

	return result
}

// collectParameterFacts extracts parameter constraints from requires annotations.
// For each function with requires: paramName op value, we record that paramName
// satisfies that constraint within the function body.
//
// requires: funcConstraints != nil
// returns: result != nil
func collectParameterFacts(funcConstraints map[string]*funcInfo) map[string][]parameterFact {
	result := make(map[string][]parameterFact)

	for funcName, info := range funcConstraints {
		for _, req := range info.requires {
			// Check if the constraint variable matches a parameter name
			for _, paramName := range info.paramNames {
				if req.Variable == paramName {
					result[funcName] = append(result[funcName], parameterFact{
						paramName:  paramName,
						constraint: req,
					})
				}
				// Also handle field selectors: c.User for param c
				// This allows `// requires: c.User != nil` to be tracked
				if strings.HasPrefix(req.Variable, paramName+".") {
					result[funcName] = append(result[funcName], parameterFact{
						paramName:  req.Variable, // Store full path like "c.User"
						constraint: req,
					})
				}
			}
			// Also check receiver for methods
			if info.receiverName != "" && req.Variable == info.receiverName {
				result[funcName] = append(result[funcName], parameterFact{
					paramName:  info.receiverName,
					constraint: req,
				})
			}
			// Handle field selectors on receiver: r.Field for receiver r
			if info.receiverName != "" && strings.HasPrefix(req.Variable, info.receiverName+".") {
				result[funcName] = append(result[funcName], parameterFact{
					paramName:  req.Variable, // Store full path like "r.Field"
					constraint: req,
				})
			}
		}
	}

	return result
}

// extractConditionFact extracts a constraint from a binary comparison.
// Returns variable name, operator, value, and success flag.
// Handles: x != nil, x == nil, x > 0, x < 10, nil != x, c.User != nil, etc.
//
// requires: pass != nil
func extractConditionFact(cond ast.Expr, pass *analysis.Pass) (varName, op, value string, ok bool) {
	binExpr, isBinary := cond.(*ast.BinaryExpr)
	if !isBinary {
		return "", "", "", false
	}

	// Try to get variable/selector from left side first
	// Handles both simple identifiers (x) and selectors (c.User)
	if leftVar, isVar := getConditionVariable(binExpr.X); isVar {
		varName = leftVar
		// Get operator
		switch binExpr.Op {
		case token.NEQ:
			op = "!="
		case token.EQL:
			op = "=="
		case token.GTR:
			op = ">"
		case token.LSS:
			op = "<"
		case token.GEQ:
			op = ">="
		case token.LEQ:
			op = "<="
		default:
			return "", "", "", false
		}
		// Get value from right side
		value = formatExpr(pass, binExpr.Y)
		return varName, op, value, true
	}

	// Check right side (handles cases like nil != x, nil != c.User, 0 < x)
	if rightVar, isVar := getConditionVariable(binExpr.Y); isVar {
		varName = rightVar
		// Get operator - need to flip for comparisons
		switch binExpr.Op {
		case token.NEQ:
			op = "!="
		case token.EQL:
			op = "=="
		case token.GTR:
			op = "<" // flip: 5 > x means x < 5
		case token.LSS:
			op = ">" // flip: 5 < x means x > 5
		case token.GEQ:
			op = "<=" // flip
		case token.LEQ:
			op = ">=" // flip
		default:
			return "", "", "", false
		}
		// Get value from left side
		value = formatExpr(pass, binExpr.X)
		return varName, op, value, true
	}

	return "", "", "", false
}

// getConditionVariable extracts a variable name from an expression for condition checking.
// Returns the variable name (or selector path) and true if this is a valid variable expression.
// Filters out builtin identifiers like nil, true, false.
func getConditionVariable(expr ast.Expr) (string, bool) {
	// Handle simple identifier
	if ident, isIdent := expr.(*ast.Ident); isIdent {
		if isBuiltinIdent(ident.Name) {
			return "", false
		}
		return ident.Name, true
	}

	// Handle selector expression (c.User, c.User.Email)
	if sel, isSel := expr.(*ast.SelectorExpr); isSel {
		// Build the full selector path
		base, ok := getConditionVariable(sel.X)
		if !ok {
			return "", false
		}
		return base + "." + sel.Sel.Name, true
	}

	// Handle parenthesized expression
	if paren, isParen := expr.(*ast.ParenExpr); isParen {
		return getConditionVariable(paren.X)
	}

	return "", false
}

// isBuiltinIdent checks if an identifier name is a Go builtin that shouldn't be treated as a variable.
func isBuiltinIdent(name string) bool {
	switch name {
	case "nil", "true", "false", "iota":
		return true
	}
	return false
}

// negateOperator returns the logical negation of a comparison operator.
// For example, "==" becomes "!=", ">" becomes "<=".
func negateOperator(op string) string {
	switch op {
	case "==":
		return "!="
	case "!=":
		return "=="
	case ">":
		return "<="
	case "<":
		return ">="
	case ">=":
		return "<"
	case "<=":
		return ">"
	}
	return ""
}

// conditionFactPart represents a single fact extracted from a condition.
type conditionFactPart struct {
	varName string
	op      string
	value   string
}

// extractConditionFacts extracts all constraints from a condition expression.
// For simple conditions (x != nil), returns a single fact.
// For AND conditions (x != nil && y != nil), returns facts for both sides.
// For OR conditions (x != nil || y != nil), returns empty (can't assert either individually).
//
// requires: pass != nil
func extractConditionFacts(cond ast.Expr, pass *analysis.Pass) []conditionFactPart {
	// Unwrap parentheses
	if parenExpr, ok := cond.(*ast.ParenExpr); ok {
		return extractConditionFacts(parenExpr.X, pass)
	}

	// Handle AND (&&) - both conditions are true inside the if-body
	if binExpr, ok := cond.(*ast.BinaryExpr); ok && binExpr.Op == token.LAND {
		leftFacts := extractConditionFacts(binExpr.X, pass)
		rightFacts := extractConditionFacts(binExpr.Y, pass)
		return append(leftFacts, rightFacts...)
	}

	// Handle OR (||) - can't assert either side individually in the if-body
	if binExpr, ok := cond.(*ast.BinaryExpr); ok && binExpr.Op == token.LOR {
		return nil
	}

	// Handle simple condition
	varName, op, value, ok := extractConditionFact(cond, pass)
	if !ok {
		return nil
	}

	return []conditionFactPart{{varName: varName, op: op, value: value}}
}

// extractNegatedConditionFacts returns the negation of a condition using De Morgan's laws.
// For A && B, negation is !A || !B (can't assert either)
// For A || B, negation is !A && !B (both must be false)
// This is used for early-return patterns: `if A || B { return }` means !A && !B holds after.
//
// requires: pass != nil
func extractNegatedConditionFacts(cond ast.Expr, pass *analysis.Pass) []conditionFactPart {
	// Unwrap parentheses
	if parenExpr, ok := cond.(*ast.ParenExpr); ok {
		return extractNegatedConditionFacts(parenExpr.X, pass)
	}

	// Handle OR (||) - negation is AND of negated conditions (De Morgan)
	// !(A || B) = !A && !B
	if binExpr, ok := cond.(*ast.BinaryExpr); ok && binExpr.Op == token.LOR {
		leftFacts := extractNegatedConditionFacts(binExpr.X, pass)
		rightFacts := extractNegatedConditionFacts(binExpr.Y, pass)
		return append(leftFacts, rightFacts...)
	}

	// Handle AND (&&) - negation is OR (can't assert either)
	// !(A && B) = !A || !B
	if binExpr, ok := cond.(*ast.BinaryExpr); ok && binExpr.Op == token.LAND {
		return nil
	}

	// Handle simple condition - negate it
	varName, op, value, ok := extractConditionFact(cond, pass)
	if !ok {
		return nil
	}

	negatedOp := negateOperator(op)
	if negatedOp == "" {
		return nil
	}

	return []conditionFactPart{{varName: varName, op: negatedOp, value: value}}
}

// collectAllIfBranchFacts collects facts from if-statement conditions.
// Inside `if x != nil { ... }`, the fact x != nil holds.
// After `if x == nil { return }`, the fact x != nil holds for the rest of the function.
// Inside `if v, ok := x.(Type); ok { }`, v is known non-nil for pointer/interface types.
// Inside `if v, ok := m[k]; ok { }`, v is known non-nil for pointer/interface types.
//
// requires: pass != nil
// requires: insp != nil
// returns: result != nil
func collectAllIfBranchFacts(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]ifBranchFact {
	result := make(map[string][]ifBranchFact)

	// Track type assertion assignments for the pattern: v, ok := x.(Type); if ok { }
	typeAssertAssignments := make(map[string]typeAssertInfo)

	// Track map lookup assignments for the pattern: v, ok := m[k]; if ok { }
	mapLookupAssignments := make(map[string]mapLookupInfo)

	funcFilter := []ast.Node{(*ast.FuncDecl)(nil)}
	insp.Preorder(funcFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if fn.Body == nil {
			return
		}
		funcName := fn.Name.Name

		// Clear type assertion tracking for each function
		for k := range typeAssertAssignments {
			delete(typeAssertAssignments, k)
		}

		// Clear map lookup tracking for each function
		for k := range mapLookupAssignments {
			delete(mapLookupAssignments, k)
		}

		// Walk function body looking for if statements, type assertion assignments, and map lookups
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			// Track type assertion assignments: v, ok := x.(Type)
			// Also track map lookup assignments: v, ok := m[k]
			if assign, isAssign := node.(*ast.AssignStmt); isAssign {
				if info, ok := extractTypeAssertInfo(assign, pass); ok {
					typeAssertAssignments[info.okVar] = info
				}
				if info, ok := extractMapLookupInfo(assign, pass); ok {
					mapLookupAssignments[info.okVar] = info
				}
				return true
			}

			ifStmt, isIf := node.(*ast.IfStmt)
			if !isIf {
				return true
			}

			// Check for type assertion pattern in if-init: if v, ok := x.(Type); ok { }
			if ifStmt.Init != nil {
				if assign, isAssign := ifStmt.Init.(*ast.AssignStmt); isAssign {
					if info, isTypeAssert := extractTypeAssertInfo(assign, pass); isTypeAssert {
						// Check if condition is just checking the ok variable
						if isOkCheck(ifStmt.Cond, info.okVar) {
							// Add fact for the asserted value if it's a pointer or interface type
							if info.isPointerOrInterface {
								constraint := types.Constraint{
									Variable: info.valueVar,
									Operator: "!=",
									Value:    "nil",
									Raw:      info.valueVar + " != nil",
								}
								result[funcName] = append(result[funcName], ifBranchFact{
									varName:    info.valueVar,
									constraint: constraint,
									startPos:   ifStmt.Body.Lbrace,
									endPos:     ifStmt.Body.Rbrace,
								})
							}
							// Continue to also process any other condition facts
						}
					}

					// Check for map lookup pattern in if-init: if v, ok := m[k]; ok { }
					if info, isMapLookup := extractMapLookupInfo(assign, pass); isMapLookup {
						// Check if condition is just checking the ok variable
						if isOkCheck(ifStmt.Cond, info.okVar) {
							// Add fact for the map value if it's a pointer or interface type
							if info.isPointerOrInterface {
								constraint := types.Constraint{
									Variable: info.valueVar,
									Operator: "!=",
									Value:    "nil",
									Raw:      info.valueVar + " != nil",
								}
								result[funcName] = append(result[funcName], ifBranchFact{
									varName:    info.valueVar,
									constraint: constraint,
									startPos:   ifStmt.Body.Lbrace,
									endPos:     ifStmt.Body.Rbrace,
								})
							}
							// Continue to also process any other condition facts
						}
					}
				}
			}

			// Check for type assertion pattern: v, ok := x.(Type); if ok { }
			if okIdent, isIdentCond := ifStmt.Cond.(*ast.Ident); isIdentCond {
				if info, exists := typeAssertAssignments[okIdent.Name]; exists {
					// Add fact for the asserted value if it's a pointer or interface type
					if info.isPointerOrInterface {
						constraint := types.Constraint{
							Variable: info.valueVar,
							Operator: "!=",
							Value:    "nil",
							Raw:      info.valueVar + " != nil",
						}
						result[funcName] = append(result[funcName], ifBranchFact{
							varName:    info.valueVar,
							constraint: constraint,
							startPos:   ifStmt.Body.Lbrace,
							endPos:     ifStmt.Body.Rbrace,
						})
					}
				}

				// Check for map lookup pattern: v, ok := m[k]; if ok { }
				if info, exists := mapLookupAssignments[okIdent.Name]; exists {
					// Add fact for the map value if it's a pointer or interface type
					if info.isPointerOrInterface {
						constraint := types.Constraint{
							Variable: info.valueVar,
							Operator: "!=",
							Value:    "nil",
							Raw:      info.valueVar + " != nil",
						}
						result[funcName] = append(result[funcName], ifBranchFact{
							varName:    info.valueVar,
							constraint: constraint,
							startPos:   ifStmt.Body.Lbrace,
							endPos:     ifStmt.Body.Rbrace,
						})
					}
				}
			}

			// Check for negated ok check: if !ok { ... }
			// Handles both early return and else branch patterns
			if unaryExpr, isUnary := ifStmt.Cond.(*ast.UnaryExpr); isUnary && unaryExpr.Op == token.NOT {
				if okIdent, isIdent := unaryExpr.X.(*ast.Ident); isIdent {
					// Early return pattern: if !ok { return } - fact applies after the if
					if isEarlyExit(ifStmt.Body) {
						// Check if this is a type assertion ok variable
						if info, exists := typeAssertAssignments[okIdent.Name]; exists {
							if info.isPointerOrInterface {
								constraint := types.Constraint{
									Variable: info.valueVar,
									Operator: "!=",
									Value:    "nil",
									Raw:      info.valueVar + " != nil",
								}
								result[funcName] = append(result[funcName], ifBranchFact{
									varName:    info.valueVar,
									constraint: constraint,
									startPos:   ifStmt.End(),
									endPos:     fn.Body.Rbrace,
								})
							}
						}

						// Check if this is a map lookup ok variable
						if info, exists := mapLookupAssignments[okIdent.Name]; exists {
							if info.isPointerOrInterface {
								constraint := types.Constraint{
									Variable: info.valueVar,
									Operator: "!=",
									Value:    "nil",
									Raw:      info.valueVar + " != nil",
								}
								result[funcName] = append(result[funcName], ifBranchFact{
									varName:    info.valueVar,
									constraint: constraint,
									startPos:   ifStmt.End(),
									endPos:     fn.Body.Rbrace,
								})
							}
						}
					}

					// Else branch pattern: if !ok { } else { use(v) } - fact applies in else
					if ifStmt.Else != nil {
						if elseBlock, ok := ifStmt.Else.(*ast.BlockStmt); ok {
							// Check if this is a type assertion ok variable
							if info, exists := typeAssertAssignments[okIdent.Name]; exists {
								if info.isPointerOrInterface {
									constraint := types.Constraint{
										Variable: info.valueVar,
										Operator: "!=",
										Value:    "nil",
										Raw:      info.valueVar + " != nil",
									}
									result[funcName] = append(result[funcName], ifBranchFact{
										varName:    info.valueVar,
										constraint: constraint,
										startPos:   elseBlock.Lbrace,
										endPos:     elseBlock.Rbrace,
									})
								}
							}

							// Check if this is a map lookup ok variable
							if info, exists := mapLookupAssignments[okIdent.Name]; exists {
								if info.isPointerOrInterface {
									constraint := types.Constraint{
										Variable: info.valueVar,
										Operator: "!=",
										Value:    "nil",
										Raw:      info.valueVar + " != nil",
									}
									result[funcName] = append(result[funcName], ifBranchFact{
										varName:    info.valueVar,
										constraint: constraint,
										startPos:   elseBlock.Lbrace,
										endPos:     elseBlock.Rbrace,
									})
								}
							}
						}
					}
				}
			}

			// Extract all facts from the condition (handles && compound conditions)
			facts := extractConditionFacts(ifStmt.Cond, pass)

			// Add facts for the if-body (true branch)
			for _, fact := range facts {
				constraint := types.Constraint{
					Variable: fact.varName,
					Operator: fact.op,
					Value:    fact.value,
					Raw:      fact.varName + " " + fact.op + " " + fact.value,
				}
				result[funcName] = append(result[funcName], ifBranchFact{
					varName:    fact.varName,
					constraint: constraint,
					startPos:   ifStmt.Body.Lbrace,
					endPos:     ifStmt.Body.Rbrace,
				})
			}

			// Add facts for the else branch (negated constraints)
			// For simple conditions and && conditions, we can negate each part
			// For || conditions, the else branch gets all negated facts (De Morgan)
			if ifStmt.Else != nil {
				if elseBlock, ok := ifStmt.Else.(*ast.BlockStmt); ok {
					negatedFacts := extractNegatedConditionFacts(ifStmt.Cond, pass)
					for _, fact := range negatedFacts {
						constraint := types.Constraint{
							Variable: fact.varName,
							Operator: fact.op,
							Value:    fact.value,
							Raw:      fact.varName + " " + fact.op + " " + fact.value,
						}
						result[funcName] = append(result[funcName], ifBranchFact{
							varName:    fact.varName,
							constraint: constraint,
							startPos:   elseBlock.Lbrace,
							endPos:     elseBlock.Rbrace,
						})
					}
				}
			}

			// Handle early-return pattern with compound conditions
			// For `if A || B { return }`, after the block !A && !B holds (De Morgan)
			// For `if A && B { return }`, we can't assert anything (one could be false)
			if isEarlyExit(ifStmt.Body) {
				negatedFacts := extractNegatedConditionFacts(ifStmt.Cond, pass)
				for _, fact := range negatedFacts {
					constraint := types.Constraint{
						Variable: fact.varName,
						Operator: fact.op,
						Value:    fact.value,
						Raw:      fact.varName + " " + fact.op + " " + fact.value,
					}
					result[funcName] = append(result[funcName], ifBranchFact{
						varName:    fact.varName,
						constraint: constraint,
						startPos:   ifStmt.End(),
						endPos:     fn.Body.Rbrace,
					})
				}
			}

			return true
		})
	})

	return result
}

// extractTypeAssertInfo extracts information from a type assertion assignment.
// Handles patterns like: v, ok := x.(Type)
// Returns the info and true if this is a valid type assertion assignment.
//
// requires: pass != nil
func extractTypeAssertInfo(assign *ast.AssignStmt, pass *analysis.Pass) (typeAssertInfo, bool) {
	// Must have exactly 2 LHS values and 1 RHS value
	if len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
		return typeAssertInfo{}, false
	}

	// RHS must be a type assertion
	typeAssert, isTypeAssert := assign.Rhs[0].(*ast.TypeAssertExpr)
	if !isTypeAssert {
		return typeAssertInfo{}, false
	}

	// Get the value variable name (first LHS)
	valueIdent, isValueIdent := assign.Lhs[0].(*ast.Ident)
	if !isValueIdent || valueIdent.Name == "_" {
		return typeAssertInfo{}, false
	}

	// Get the ok variable name (second LHS)
	okIdent, isOkIdent := assign.Lhs[1].(*ast.Ident)
	if !isOkIdent || okIdent.Name == "_" {
		return typeAssertInfo{}, false
	}

	// Check if the asserted type is a pointer or interface type
	isPointerOrInterface := false
	if typeAssert.Type != nil && pass.TypesInfo != nil {
		assertedType := pass.TypesInfo.TypeOf(typeAssert.Type)
		if assertedType != nil {
			isPointerOrInterface = isPointerType(assertedType) || isInterfaceType(assertedType)
		}
	}

	return typeAssertInfo{
		valueVar:             valueIdent.Name,
		okVar:                okIdent.Name,
		isPointerOrInterface: isPointerOrInterface,
	}, true
}

// extractMapLookupInfo extracts information from a map lookup assignment.
// Handles patterns like: v, ok := m[k]
// Returns the info and true if this is a valid map lookup assignment with ok.
//
// requires: pass != nil
func extractMapLookupInfo(assign *ast.AssignStmt, pass *analysis.Pass) (mapLookupInfo, bool) {
	// Must have exactly 2 LHS values and 1 RHS value
	if len(assign.Lhs) != 2 || len(assign.Rhs) != 1 {
		return mapLookupInfo{}, false
	}

	// RHS must be an index expression (map access)
	indexExpr, isIndexExpr := assign.Rhs[0].(*ast.IndexExpr)
	if !isIndexExpr {
		return mapLookupInfo{}, false
	}

	// Check that the indexed expression is a map type
	if pass.TypesInfo == nil {
		return mapLookupInfo{}, false
	}
	mapType := pass.TypesInfo.TypeOf(indexExpr.X)
	if mapType == nil {
		return mapLookupInfo{}, false
	}
	mapT, isMap := mapType.Underlying().(*gotypes.Map)
	if !isMap {
		return mapLookupInfo{}, false
	}

	// Get the value variable name (first LHS)
	valueIdent, isValueIdent := assign.Lhs[0].(*ast.Ident)
	if !isValueIdent || valueIdent.Name == "_" {
		return mapLookupInfo{}, false
	}

	// Get the ok variable name (second LHS)
	okIdent, isOkIdent := assign.Lhs[1].(*ast.Ident)
	if !isOkIdent || okIdent.Name == "_" {
		return mapLookupInfo{}, false
	}

	// Check if the map value type is a pointer or interface type
	// (slices, maps, and channels can still be nil even when key exists)
	isPointerOrInterface := false
	elemType := mapT.Elem()
	if elemType != nil {
		isPointerOrInterface = isPointerType(elemType) || isInterfaceType(elemType)
	}

	return mapLookupInfo{
		valueVar:             valueIdent.Name,
		okVar:                okIdent.Name,
		isPointerOrInterface: isPointerOrInterface,
	}, true
}

// isOkCheck checks if a condition is just checking a boolean variable (the ok from type assertion).
// Handles: ok, ok == true
func isOkCheck(cond ast.Expr, okVarName string) bool {
	// Direct identifier check: if ok { }
	if ident, isIdent := cond.(*ast.Ident); isIdent {
		return ident.Name == okVarName
	}

	// Binary expression check: if ok == true { } (less common but valid)
	if binExpr, isBinary := cond.(*ast.BinaryExpr); isBinary {
		if binExpr.Op == token.EQL {
			// Check for okVar == true
			if ident, isIdent := binExpr.X.(*ast.Ident); isIdent && ident.Name == okVarName {
				if trueIdent, isTrueIdent := binExpr.Y.(*ast.Ident); isTrueIdent && trueIdent.Name == "true" {
					return true
				}
			}
		}
	}

	return false
}

// isPointerType checks if a type is a pointer type.
func isPointerType(t gotypes.Type) bool {
	_, ok := t.Underlying().(*gotypes.Pointer)
	return ok
}

// isInterfaceType checks if a type is an interface type.
func isInterfaceType(t gotypes.Type) bool {
	_, ok := t.Underlying().(*gotypes.Interface)
	return ok
}

// isEarlyExit checks if a block always exits (return, panic, continue, break).
func isEarlyExit(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}
	lastStmt := body.List[len(body.List)-1]
	switch stmt := lastStmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt: // continue, break
		return true
	case *ast.ExprStmt:
		// Check for panic()
		if call, ok := stmt.X.(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
				return true
			}
		}
	}
	return false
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

// hasExitStatement checks if a block body ends with an exit statement.
// Returns true for return, continue, break, or panic.
func hasExitStatement(body *ast.BlockStmt) bool {
	if body == nil || len(body.List) == 0 {
		return false
	}

	// Check the last statement
	lastStmt := body.List[len(body.List)-1]

	switch stmt := lastStmt.(type) {
	case *ast.ReturnStmt:
		return true
	case *ast.BranchStmt:
		switch stmt.Tok {
		case token.CONTINUE, token.BREAK:
			return true
		}
	case *ast.ExprStmt:
		// Check for panic(...)
		if call, ok := stmt.X.(*ast.CallExpr); ok {
			if ident, ok := call.Fun.(*ast.Ident); ok && ident.Name == "panic" {
				return true
			}
		}
	}

	return false
}

// checkAllCallSites checks all function call sites for constraint violations.
//
// requires: pass != nil
// requires: insp != nil
func checkAllCallSites(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo, funcLiteralAssignments map[string][]literalAssignment, funcVariableAliases map[string][]variableAlias, funcParamReassignments map[string]map[string]token.Pos, funcReturnFacts map[string][]returnFact, funcErrorChecks map[string][]errorCheck, funcParameterFacts map[string][]parameterFact, funcIfBranchFacts map[string][]ifBranchFact) {
	callFilter := []ast.Node{(*ast.CallExpr)(nil)}
	insp.Preorder(callFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		checkCallSite(pass, call, funcConstraints, funcAssumes, funcLiteralAssignments, funcVariableAliases, funcParamReassignments, funcReturnFacts, funcErrorChecks, funcParameterFacts, funcIfBranchFacts)
	})
}

// checkAllReturnStmts checks all return statements for constraint violations.
//
// requires: pass != nil
// requires: insp != nil
func checkAllReturnStmts(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo, funcLiteralAssignments map[string][]literalAssignment, funcReturnFacts map[string][]returnFact, funcErrorChecks map[string][]errorCheck, funcParameterFacts map[string][]parameterFact, funcIfBranchFacts map[string][]ifBranchFact) {
	returnFilter := []ast.Node{(*ast.ReturnStmt)(nil)}
	insp.Preorder(returnFilter, func(n ast.Node) {
		ret := n.(*ast.ReturnStmt)
		checkReturnStmt(pass, ret, funcConstraints, funcAssumes, funcLiteralAssignments, funcReturnFacts, funcErrorChecks, funcParameterFacts, funcIfBranchFacts)
	})
}

// requiresForChecking represents a constraint to check, tracking whether it was inferred.
type requiresForChecking struct {
	constraint types.Constraint
	isInferred bool
	source     constraintSource // Only set if isInferred
}

// getAllRequiresForChecking returns all requires (explicit and inferred) for checking.
// Explicit requires come first, followed by inferred requires.
func getAllRequiresForChecking(info *funcInfo) []requiresForChecking {
	var result []requiresForChecking

	// Add explicit requires
	for _, req := range info.requires {
		result = append(result, requiresForChecking{
			constraint: req,
			isInferred: false,
		})
	}

	// Add inferred requires
	for _, inf := range info.inferredRequires {
		result = append(result, requiresForChecking{
			constraint: inf.constraint,
			isInferred: true,
			source:     inf.source,
		})
	}

	return result
}

// formatInferenceChain formats a chain like ["g", "h", "k"] as "g -> h -> k".
func formatInferenceChain(callerFunc string, chain []string) string {
	if len(chain) == 0 {
		return callerFunc
	}
	// Chain format: callerFunc -> chain[0] -> chain[1] -> ...
	parts := append([]string{callerFunc}, chain...)
	return strings.Join(parts, " -> ")
}

// checkCallSite checks if a function call satisfies the callee's requires constraints.
//
// requires: pass != nil
// requires: call != nil
func checkCallSite(pass *analysis.Pass, call *ast.CallExpr, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo, funcLiteralAssignments map[string][]literalAssignment, funcVariableAliases map[string][]variableAlias, funcParamReassignments map[string]map[string]token.Pos, funcReturnFacts map[string][]returnFact, funcErrorChecks map[string][]errorCheck, funcParameterFacts map[string][]parameterFact, funcIfBranchFacts map[string][]ifBranchFact) {
	// Get the function name being called
	funcName := getFuncName(call.Fun)
	if funcName == "" {
		return
	}

	// Look up constraints for this function
	info, ok := funcConstraints[funcName]
	if !ok || (len(info.requires) == 0 && len(info.inferredRequires) == 0) {
		return
	}

	// Find which function this call is in (for assumes context)
	callPos := pass.Fset.Position(call.Pos())
	callerFunc := findContainingFunctionInFile(pass, call.Pos(), funcConstraints)

	// Get assumes that are before this call line
	activeAssumes := getActiveAssumes(funcAssumes, callerFunc, callPos.Line)

	// Get literal assignments that are before this call line
	activeLiterals := getActiveLiteralAssignments(funcLiteralAssignments, callerFunc, callPos.Line)

	// Get variable aliases that are before this call position
	activeAliases := getActiveVariableAliases(funcVariableAliases, callerFunc, call.Pos())

	// Get parameter reassignments for this function
	paramReassignments := funcParamReassignments[callerFunc]

	// Get error checks that completed before this call line
	activeErrorChecks := getActiveErrorChecks(funcErrorChecks, callerFunc, callPos.Line)

	// Get if-branch facts that apply at this call position
	activeIfBranchFacts := getActiveIfBranchFacts(pass, funcIfBranchFacts, callerFunc, call.Pos())

	// Get return facts that apply before this call line, considering error checks and if-branch facts for conditions
	activeReturnFacts := getActiveReturnFacts(funcReturnFacts, callerFunc, callPos.Line, activeErrorChecks, activeIfBranchFacts)

	// Get parameter facts for the caller function (filtering out reassigned ones)
	activeParamFacts := getActiveParameterFacts(funcParameterFacts[callerFunc], paramReassignments, call.Pos())

	// Build call expression string for error messages
	callExprStr := formatCallExpr(pass, funcName, call.Args)

	// Get all requires (explicit + inferred) for checking
	allRequires := getAllRequiresForChecking(info)

	// Check each requires constraint
	for _, reqCheck := range allRequires {
		constraint := reqCheck.constraint

		// Find which parameter this constraint is for
		// For compound constraints, get variable from the first child
		constraintVar := getConstraintVariable(constraint)

		// Check if this constraint is for the receiver (method call)
		if info.receiverName != "" && constraintVar == info.receiverName {
			// This is a receiver constraint - check the receiver expression
			if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
				receiverExpr := sel.X
				result := checkArgAgainstConstraintWithContext(pass, receiverExpr, constraint, activeAssumes, activeLiterals, activeAliases, activeReturnFacts, funcConstraints, activeParamFacts, activeIfBranchFacts)

				// Build a method call expression string: receiver.Method()
				methodCallStr := formatExpr(pass, receiverExpr) + "." + funcName + "()"

				switch result {
				case violated:
					if reqCheck.isInferred {
						chainStr := formatInferenceChain(funcName, reqCheck.source.chain)
						pass.Reportf(call.Pos(), "constraint violated: %s (inferred from %s)",
							constraint.Raw, chainStr)
					} else {
						pass.Reportf(call.Pos(), "constraint violated: %s in call %s",
							constraint.Raw, methodCallStr)
					}
				case unknown:
					// For "cannot prove" warnings, suggest adding an assumes comment
					lineStart := getLineStart(pass, call.Pos())
					var msg string
					if reqCheck.isInferred {
						chainStr := formatInferenceChain(funcName, reqCheck.source.chain)
						msg = fmt.Sprintf("cannot prove constraint: %s (inferred from %s)", constraint.Raw, chainStr)
					} else {
						msg = fmt.Sprintf("cannot prove constraint: %s in call %s", constraint.Raw, methodCallStr)
					}
					pass.Report(analysis.Diagnostic{
						Pos:     call.Pos(),
						Message: msg,
						SuggestedFixes: []analysis.SuggestedFix{{
							Message: fmt.Sprintf("add assumes: %s", constraint.Raw),
							TextEdits: []analysis.TextEdit{{
								Pos:     lineStart,
								End:     lineStart,
								NewText: []byte(fmt.Sprintf("\t// assumes: %s\n", constraint.Raw)),
							}},
						}},
					})
				}
			}
			continue
		}

		// Check parameter constraints
		paramIdx, fieldSuffix := findParamIndex(constraintVar, info.paramNames)

		if paramIdx < 0 || paramIdx >= len(call.Args) {
			continue
		}

		arg := call.Args[paramIdx]

		// For field selector constraints like c.User != nil, we need to check if arg.User != nil is known
		// Transform the constraint to use the argument's name instead of the parameter name
		var result checkResult
		if fieldSuffix != "" {
			// Build the substituted expression: argName + fieldSuffix (e.g., "myContainer" + ".User")
			argStr, ok := getSelectorString(arg)
			if !ok {
				// Can't get argument string, fall back to unknown
				result = unknown
			} else {
				substitutedVar := argStr + fieldSuffix
				// Create a constraint with the substituted variable
				substConstraint := types.Constraint{
					Variable: substitutedVar,
					Operator: constraint.Operator,
					Value:    constraint.Value,
					Raw:      constraint.Raw,
				}
				result = checkFieldConstraint(substConstraint, activeParamFacts, activeIfBranchFacts)
			}
		} else {
			result = checkArgAgainstConstraintWithContext(pass, arg, constraint, activeAssumes, activeLiterals, activeAliases, activeReturnFacts, funcConstraints, activeParamFacts, activeIfBranchFacts)
		}

		switch result {
		case violated:
			if reqCheck.isInferred {
				chainStr := formatInferenceChain(funcName, reqCheck.source.chain)
				pass.Reportf(call.Pos(), "constraint violated: %s (inferred from %s)",
					constraint.Raw, chainStr)
			} else {
				pass.Reportf(call.Pos(), "constraint violated: %s in call %s",
					constraint.Raw, callExprStr)
			}
		case unknown:
			// For "cannot prove" warnings, suggest adding an assumes comment
			lineStart := getLineStart(pass, call.Pos())
			var msg string
			if reqCheck.isInferred {
				chainStr := formatInferenceChain(funcName, reqCheck.source.chain)
				msg = fmt.Sprintf("cannot prove constraint: %s (inferred from %s)", constraint.Raw, chainStr)
			} else {
				msg = fmt.Sprintf("cannot prove constraint: %s in call %s", constraint.Raw, callExprStr)
			}
			pass.Report(analysis.Diagnostic{
				Pos:     call.Pos(),
				Message: msg,
				SuggestedFixes: []analysis.SuggestedFix{{
					Message: fmt.Sprintf("add assumes: %s", constraint.Raw),
					TextEdits: []analysis.TextEdit{{
						Pos:     lineStart,
						End:     lineStart,
						NewText: []byte(fmt.Sprintf("\t// assumes: %s\n", constraint.Raw)),
					}},
				}},
			})
		}
	}
}

// getActiveLiteralAssignments returns literal assignments that are before a given line in a function.
// Uses the latest assignment for each variable (handles reassignments).
//
// returns: result != nil
func getActiveLiteralAssignments(funcLiteralAssignments map[string][]literalAssignment, funcName string, line int) map[string]literalAssignment {
	result := make(map[string]literalAssignment)
	if funcName == "" {
		return result
	}

	for _, la := range funcLiteralAssignments[funcName] {
		if la.line < line {
			// Always use the latest assignment for each variable
			result[la.variable] = la
		}
	}
	return result
}

// getActiveVariableAliases returns variable aliases that are before a given position.
// Maps from variable name to the variable it's an alias of.
//
// returns: result != nil
func getActiveVariableAliases(funcVariableAliases map[string][]variableAlias, funcName string, pos token.Pos) map[string]string {
	result := make(map[string]string)
	if funcName == "" {
		return result
	}

	for _, va := range funcVariableAliases[funcName] {
		if va.pos < pos {
			// Track the latest alias for each variable
			result[va.variable] = va.aliasOf
		}
	}
	return result
}

// getActiveParameterFacts returns parameter facts that are still valid at a given position.
// A parameter fact is invalid if the parameter was reassigned before this position.
//
// returns: result != nil
func getActiveParameterFacts(paramFacts []parameterFact, reassignments map[string]token.Pos, pos token.Pos) []parameterFact {
	var result []parameterFact
	for _, pf := range paramFacts {
		// Check if this parameter was reassigned before our position
		if reassignPos, wasReassigned := reassignments[pf.paramName]; wasReassigned {
			if reassignPos < pos {
				// Parameter was reassigned before this position, skip this fact
				continue
			}
		}
		result = append(result, pf)
	}
	return result
}

// getActiveErrorChecks returns error checks that completed before a given line in a function.
// A check is "completed" when afterLine < targetLine, meaning we're past the if block.
//
// returns: result != nil
func getActiveErrorChecks(funcErrorChecks map[string][]errorCheck, funcName string, line int) []errorCheck {
	var result []errorCheck
	if funcName == "" {
		return result
	}

	for _, ec := range funcErrorChecks[funcName] {
		// The error check is active if we're past the closing brace of the if block
		if ec.afterLine < line {
			result = append(result, ec)
		}
	}
	return result
}

// getActiveReturnFacts returns return facts that apply before a given line.
// For conditional facts, evaluates whether the condition is satisfied based on error checks.
//
// returns: result != nil
func getActiveReturnFacts(funcReturnFacts map[string][]returnFact, funcName string, line int, errorChecks []errorCheck, ifBranchFacts []types.Constraint) []types.Constraint {
	var result []types.Constraint
	if funcName == "" {
		return result
	}

	// Build a set of variables known to be nil (from error checks or if-branch facts)
	knownNilVars := make(map[string]bool)
	for _, ec := range errorChecks {
		knownNilVars[ec.varName] = true
	}
	// Also check if-branch facts for "var == nil" conditions
	for _, fact := range ifBranchFacts {
		if fact.Operator == "==" && fact.Value == "nil" {
			knownNilVars[fact.Variable] = true
		}
	}

	for _, rf := range funcReturnFacts[funcName] {
		if rf.line >= line {
			continue // Assignment is after the target line
		}

		// Check if this fact has a condition
		if rf.condition != nil {
			// For condition "err == nil", check if we know the target var is nil
			if rf.condition.Operator == "==" && rf.condition.Value == "nil" {
				// The condition variable might be mapped to a different actual variable name
				targetVar := rf.conditionTargetVar
				if targetVar == "" {
					// Fall back to the condition variable name itself
					targetVar = rf.condition.Variable
				}

				// Check if we know this variable is nil (from an error check or if-branch fact)
				if !knownNilVars[targetVar] {
					// Condition not satisfied, skip this fact
					continue
				}
			}
		}

		result = append(result, rf.fact)
	}

	return result
}

// getActiveIfBranchFacts returns if-branch facts that apply at a given position.
// A fact applies if the position is within the fact's range (startPos to endPos).
//
// requires: pass != nil
// returns: result != nil
func getActiveIfBranchFacts(pass *analysis.Pass, funcIfBranchFacts map[string][]ifBranchFact, funcName string, pos token.Pos) []types.Constraint {
	var result []types.Constraint
	if funcName == "" {
		return result
	}

	for _, fact := range funcIfBranchFacts[funcName] {
		// Check if the position is within the fact's range
		if pos > fact.startPos && pos < fact.endPos {
			result = append(result, fact.constraint)
		}
	}

	return result
}

// checkFieldConstraint checks if a field selector constraint is satisfied by parameter facts or if-branch facts.
// Used for constraints like c.User != nil when we need to check if the substituted arg.User != nil is known.
func checkFieldConstraint(constraint types.Constraint, paramFacts []parameterFact, ifBranchFacts []types.Constraint) checkResult {
	varName := constraint.Variable

	// Check parameter facts
	for _, pf := range paramFacts {
		if pf.paramName == varName && constraintSatisfies(pf.constraint, constraint) {
			return satisfied
		}
	}

	// Check if-branch facts
	for _, fact := range ifBranchFacts {
		if fact.Variable == varName && constraintSatisfies(fact, constraint) {
			return satisfied
		}
	}

	return unknown
}

// checkArgAgainstConstraintWithContext extends checkArgAgainstConstraint with additional context.
// It considers literal assignments, return facts, error check facts, function return constraints,
// parameter facts from the caller's requires annotations, variable aliases, and if-branch facts.
func checkArgAgainstConstraintWithContext(pass *analysis.Pass, arg ast.Expr, constraint types.Constraint, assumes []types.Constraint, literals map[string]literalAssignment, aliases map[string]string, returnFacts []types.Constraint, funcConstraints map[string]*funcInfo, paramFacts []parameterFact, ifBranchFacts []types.Constraint) checkResult {
	// Handle compound constraints with && (AND)
	if constraint.Logic == "&&" {
		for _, child := range constraint.Children {
			result := checkArgAgainstConstraintWithContext(pass, arg, child, assumes, literals, aliases, returnFacts, funcConstraints, paramFacts, ifBranchFacts)
			if result == violated {
				return violated // If any child fails, overall fails
			}
			if result == unknown {
				return unknown // If any child is unknown, overall is unknown
			}
		}
		return satisfied // All children satisfied
	}

	// Handle compound constraints with || (OR)
	if constraint.Logic == "||" {
		hasUnknown := false
		for _, child := range constraint.Children {
			result := checkArgAgainstConstraintWithContext(pass, arg, child, assumes, literals, aliases, returnFacts, funcConstraints, paramFacts, ifBranchFacts)
			if result == satisfied {
				return satisfied // If any child passes, overall passes
			}
			if result == unknown {
				hasUnknown = true
			}
		}
		if hasUnknown {
			return unknown // Some children unknown, can't prove violation
		}
		return violated // All children violated
	}

	// First check if any assumes directly matches this constraint
	for _, assume := range assumes {
		if assumeSatisfiesConstraint(assume, constraint, arg) {
			return satisfied
		}
	}

	// Check return facts (e.g., cfg from NewConfig() with returns: result != nil)
	for _, fact := range returnFacts {
		if assumeSatisfiesConstraint(fact, constraint, arg) {
			return satisfied
		}
	}

	// Check parameter facts: if arg is an identifier or selector matching a parameter with a constraint
	// that satisfies the required constraint, we're good.
	// e.g., outer(x *int) has "requires: x != nil", and calls inner(x) which also requires != nil
	// Also handles field selectors: "requires: c.User != nil" with call inner(c.User)
	// Also check aliases: if arg is an alias of a constrained parameter, propagate the constraint.
	if selectorStr, ok := getSelectorString(arg); ok {
		// Direct parameter/field check
		for _, pf := range paramFacts {
			if pf.paramName == selectorStr && constraintSatisfies(pf.constraint, constraint) {
				return satisfied
			}
		}

		// For simple identifiers, also check aliases
		if ident, isIdent := arg.(*ast.Ident); isIdent {
			if aliasOf, isAlias := aliases[ident.Name]; isAlias {
				for _, pf := range paramFacts {
					if pf.paramName == aliasOf && constraintSatisfies(pf.constraint, constraint) {
						return satisfied
					}
				}
			}
		}
	}

	// Check if-branch facts: if arg is an identifier or selector and we're inside an if-branch
	// that provides a fact about this variable/field, use it.
	// e.g., inside `if x != nil { ... }`, x satisfies != nil constraints
	// e.g., inside `if c.User != nil { ... }`, c.User satisfies != nil constraints
	if selectorStr, ok := getSelectorString(arg); ok {
		for _, fact := range ifBranchFacts {
			if fact.Variable == selectorStr && constraintSatisfies(fact, constraint) {
				return satisfied
			}
		}
	}

	// Handle len() constraints - check if constraint.Variable is like len(param)
	if strings.HasPrefix(constraint.Variable, "len(") && strings.HasSuffix(constraint.Variable, ")") {
		// Get the literal length of the argument
		if litLen, ok := getLiteralLength(arg); ok {
			// Parse the constraint value and compare
			constraintVal, valOk := parseConstraintValue(constraint.Value)
			if valOk {
				return compareValues(int64(litLen), constraint.Operator, constraintVal)
			}
		}
		// Could not determine length of argument - fall through to unknown
	}

	// Check literal assignments
	if ident, ok := arg.(*ast.Ident); ok {
		if la, exists := literals[ident.Name]; exists {
			// Check nil constraint
			if constraint.Value == "nil" {
				if la.isNil {
					if constraint.Operator == "==" {
						return satisfied
					}
					return violated
				}
				// Check if assigned from non-nil expression (&x, new(), make())
				if la.isNonNil {
					if constraint.Operator == "!=" {
						return satisfied
					}
					return violated
				}
				// Non-nil literal (numeric or string)
				if constraint.Operator == "!=" {
					return satisfied
				}
				return violated
			}
			// Check numeric constraint
			constraintVal, ok := parseConstraintValue(constraint.Value)
			if ok {
				return compareValues(la.value, constraint.Operator, constraintVal)
			}
		}
	}

	// Check for non-nil constraint satisfaction via built-in non-nil expressions
	if constraint.Value == "nil" && constraint.Operator == "!=" {
		if isNonNilExpr(arg, pass.TypesInfo) {
			return satisfied
		}
	}

	// Try to evaluate the expression using type info (handles constants, const expressions)
	if result := checkExprUsingTypeInfo(pass, arg, constraint); result != unknown {
		return result
	}

	// Fallback: Check if arg is a literal we can evaluate directly
	switch e := arg.(type) {
	case *ast.BasicLit:
		return checkLiteralConstraint(e, constraint)
	case *ast.Ident:
		if e.Name == "nil" {
			return checkNilConstraint(constraint)
		}
		// Unknown variable
		return unknown
	case *ast.UnaryExpr:
		// Handle negative numbers like -1
		if e.Op.String() == "-" {
			if lit, ok := e.X.(*ast.BasicLit); ok {
				return checkNegativeLiteralConstraint(lit, constraint)
			}
		}
		// &x is non-nil (also handled by isNonNilExpr, but kept for clarity)
		if e.Op.String() == "&" && constraint.Value == "nil" && constraint.Operator == "!=" {
			return satisfied
		}
	case *ast.CompositeLit:
		// Composite literals like &Foo{} are non-nil (also handled by isNonNilExpr)
		if constraint.Value == "nil" && constraint.Operator == "!=" {
			return satisfied
		}
	case *ast.CallExpr:
		// Check if the called function has return constraints that satisfy the requirement
		// e.g., UseConfig(NewConfig()) where NewConfig has "returns: result != nil"
		if funcConstraints != nil {
			calledFuncName := getFuncName(e.Fun)
			if calledFuncName != "" {
				if calledInfo, ok := funcConstraints[calledFuncName]; ok {
					// Check if any return constraint (position 0) satisfies our requirement
					for _, returnConstraint := range calledInfo.returns {
						// For now, only check the first return value (position 0)
						// which is what would be passed as an argument
						if returnConstraint.Condition != nil {
							// Skip conditional constraints - we can't evaluate them without assignment
							continue
						}
						// Check if this return constraint matches what we need
						if constraintSatisfies(returnConstraint, constraint) {
							return satisfied
						}
					}
				}
			}
		}

		// Check builtin functions with known return properties
		// e.g., len() >= 0, cap() >= 0, make() != nil, new() != nil
		calledFuncName := getFuncName(e.Fun)
		if builtins.SatisfiesConstraint(calledFuncName, 0, constraint) {
			return satisfied
		}
	}

	// Can't prove either way for non-literals
	return unknown
}

// constraintSatisfies checks if a return constraint satisfies a requires constraint.
// For example, "returns: result != nil" satisfies "requires: x != nil".
func constraintSatisfies(returnConstraint, requiresConstraint types.Constraint) bool {
	// Simple matching: same operator and value
	if returnConstraint.Operator == requiresConstraint.Operator &&
		returnConstraint.Value == requiresConstraint.Value {
		return true
	}

	// Could add more sophisticated implication checking here
	// e.g., x > 5 implies x > 0

	return false
}

// getConstraintVariable extracts the variable name from a constraint.
// For compound constraints (&&, ||), it returns the variable from the first child.
// This assumes all children in a compound constraint refer to the same parameter.
func getConstraintVariable(constraint types.Constraint) string {
	// For compound constraints, get variable from first child
	if constraint.Logic != "" && len(constraint.Children) > 0 {
		return getConstraintVariable(constraint.Children[0])
	}
	return constraint.Variable
}

// findParamIndex finds the parameter index for a constraint variable.
// Also returns the field suffix if the constraint is on a field (e.g., "c.User" returns index of "c" and ".User").
//
// returns: result >= -1
func findParamIndex(variable string, paramNames []string) (int, string) {
	for j, name := range paramNames {
		if name == variable {
			return j, ""
		}
		// Handle field selectors: c.User for param c
		if strings.HasPrefix(variable, name+".") {
			fieldSuffix := variable[len(name):] // ".User"
			return j, fieldSuffix
		}
		// Handle len(param) constraints
		if strings.HasPrefix(variable, "len(") && strings.HasSuffix(variable, ")") {
			inner := variable[4 : len(variable)-1]
			if name == inner {
				return j, ""
			}
		}
	}
	return -1, ""
}

// findContainingFunctionInFile finds which function contains a given position.
// It checks both the file path and line number to ensure accurate matching
// in multi-file packages.
//
// requires: pass != nil
func findContainingFunctionInFile(pass *analysis.Pass, pos token.Pos, funcConstraints map[string]*funcInfo) string {
	posInfo := pass.Fset.Position(pos)
	posFile := posInfo.Filename
	posLine := posInfo.Line

	for name, info := range funcConstraints {
		if info.decl == nil || info.decl.Body == nil {
			continue
		}
		bodyStart := pass.Fset.Position(info.decl.Body.Pos())
		bodyEnd := pass.Fset.Position(info.decl.Body.End())
		// Must be in the same file AND within the line range
		if posFile == bodyStart.Filename &&
			posLine >= bodyStart.Line && posLine <= bodyEnd.Line {
			return name
		}
	}
	return ""
}

// getActiveAssumes returns assumes that are active before a given line.
//
// returns: result != nil
func getActiveAssumes(funcAssumes map[string][]assumeInfo, funcName string, line int) []types.Constraint {
	var activeAssumes []types.Constraint
	if funcName != "" {
		for _, assume := range funcAssumes[funcName] {
			if assume.line < line {
				activeAssumes = append(activeAssumes, assume.constraint)
			}
		}
	}
	return activeAssumes
}

// checkReturnStmt checks if a return statement satisfies the function's returns constraints.
//
// requires: pass != nil
// requires: ret != nil
func checkReturnStmt(pass *analysis.Pass, ret *ast.ReturnStmt, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo, funcLiteralAssignments map[string][]literalAssignment, funcReturnFacts map[string][]returnFact, funcErrorChecks map[string][]errorCheck, funcParameterFacts map[string][]parameterFact, funcIfBranchFacts map[string][]ifBranchFact) {
	if len(ret.Results) == 0 {
		return
	}

	// Find which function this return is in
	retPos := pass.Fset.Position(ret.Pos())
	containingName := findContainingFunctionInFile(pass, ret.Pos(), funcConstraints)
	if containingName == "" {
		return
	}

	containingInfo := funcConstraints[containingName]
	if containingInfo == nil || len(containingInfo.returns) == 0 {
		return
	}

	// Get assumes that are before this return
	activeAssumes := getActiveAssumes(funcAssumes, containingName, retPos.Line)

	// Get literal assignments that are before this return
	activeLiterals := getActiveLiteralAssignments(funcLiteralAssignments, containingName, retPos.Line)

	// Get error checks that completed before this return
	activeErrorChecks := getActiveErrorChecks(funcErrorChecks, containingName, retPos.Line)

	// Get if-branch facts that apply at this return position
	activeIfBranchFacts := getActiveIfBranchFacts(pass, funcIfBranchFacts, containingName, ret.Pos())

	// Get return facts that apply before this return, considering error checks and if-branch facts for conditions
	activeReturnFacts := getActiveReturnFacts(funcReturnFacts, containingName, retPos.Line, activeErrorChecks, activeIfBranchFacts)

	// Get parameter facts for the containing function (so we can prove return constraints from parameter constraints)
	// For example: requires: qb != nil + return qb -> satisfies returns: result != nil
	activeParamFacts := funcParameterFacts[containingName]

	// Check return values against constraints
	for _, constraint := range containingInfo.returns {
		// For simplicity, check the first return value against constraints with variable "result"
		// or any constraint (for single-value returns)
		for i, result := range ret.Results {
			if constraint.Variable == "result" || i == 0 {
				// Pass paramFacts so that returning a constrained parameter can satisfy return constraints
				checkResult := checkArgAgainstConstraintWithContext(pass, result, constraint, activeAssumes, activeLiterals, nil, activeReturnFacts, funcConstraints, activeParamFacts, activeIfBranchFacts)
				switch checkResult {
				case violated:
					pass.Reportf(ret.Pos(), "return violates constraint: %s (returning %s)",
						constraint.Raw, formatExpr(pass, result))
				case unknown:
					// For "cannot prove" warnings, suggest adding an assumes comment
					lineStart := getLineStart(pass, ret.Pos())
					pass.Report(analysis.Diagnostic{
						Pos:     ret.Pos(),
						Message: fmt.Sprintf("cannot prove return constraint: %s", constraint.Raw),
						SuggestedFixes: []analysis.SuggestedFix{{
							Message: fmt.Sprintf("add assumes: %s", constraint.Raw),
							TextEdits: []analysis.TextEdit{{
								Pos:     lineStart,
								End:     lineStart,
								NewText: []byte(fmt.Sprintf("\t// assumes: %s\n", constraint.Raw)),
							}},
						}},
					})
				}
				break // Only check first matching return value
			}
		}
	}
}

type checkResult int

const (
	satisfied checkResult = iota
	violated
	unknown
)

// checkArgAgainstConstraint checks if an argument satisfies a constraint.
// Uses pass.TypesInfo to evaluate constant expressions and resolve named constants.
// Handles compound constraints (&&, ||) by recursively evaluating children.
//
// requires: pass != nil
// requires: arg != nil
func checkArgAgainstConstraint(pass *analysis.Pass, arg ast.Expr, constraint types.Constraint, assumes []types.Constraint) checkResult {
	// Handle compound constraints with && (AND)
	if constraint.Logic == "&&" {
		for _, child := range constraint.Children {
			result := checkArgAgainstConstraint(pass, arg, child, assumes)
			if result == violated {
				return violated // If any child fails, overall fails
			}
			if result == unknown {
				return unknown // If any child is unknown, overall is unknown
			}
		}
		return satisfied // All children satisfied
	}

	// Handle compound constraints with || (OR)
	if constraint.Logic == "||" {
		hasUnknown := false
		for _, child := range constraint.Children {
			result := checkArgAgainstConstraint(pass, arg, child, assumes)
			if result == satisfied {
				return satisfied // If any child passes, overall passes
			}
			if result == unknown {
				hasUnknown = true
			}
		}
		if hasUnknown {
			return unknown // Some children unknown, can't prove violation
		}
		return violated // All children violated
	}

	// First check if any assumes directly matches this constraint
	for _, assume := range assumes {
		if assumeSatisfiesConstraint(assume, constraint, arg) {
			return satisfied
		}
	}

	// Check for non-nil constraint satisfaction via built-in non-nil expressions
	if constraint.Value == "nil" && constraint.Operator == "!=" {
		if isNonNilExpr(arg, pass.TypesInfo) {
			return satisfied
		}
	}

	// Try to evaluate the expression using type info (handles constants, const expressions)
	if result := checkExprUsingTypeInfo(pass, arg, constraint); result != unknown {
		return result
	}

	// Fallback: Check if arg is a literal we can evaluate directly
	switch e := arg.(type) {
	case *ast.BasicLit:
		return checkLiteralConstraint(e, constraint)
	case *ast.Ident:
		if e.Name == "nil" {
			return checkNilConstraint(constraint)
		}
		// Unknown variable
		return unknown
	case *ast.UnaryExpr:
		// Handle negative numbers like -1
		if e.Op.String() == "-" {
			if lit, ok := e.X.(*ast.BasicLit); ok {
				return checkNegativeLiteralConstraint(lit, constraint)
			}
		}
		// &x is non-nil (also handled by isNonNilExpr, but kept for clarity)
		if e.Op.String() == "&" && constraint.Value == "nil" && constraint.Operator == "!=" {
			return satisfied
		}
	case *ast.CompositeLit:
		// Composite literals like &Foo{} are non-nil (also handled by isNonNilExpr)
		if constraint.Value == "nil" && constraint.Operator == "!=" {
			return satisfied
		}
	}

	// Can't prove either way for non-literals
	return unknown
}

// checkExprUsingTypeInfo uses pass.TypesInfo to evaluate constant expressions.
// This handles named constants, const expressions like 1+2, and iota values.
//
// requires: pass != nil
// requires: expr != nil
func checkExprUsingTypeInfo(pass *analysis.Pass, expr ast.Expr, constraint types.Constraint) checkResult {
	tv, ok := pass.TypesInfo.Types[expr]
	if !ok {
		return unknown
	}

	// Handle nil checks using type info
	if tv.IsNil() {
		if constraint.Value == "nil" {
			if constraint.Operator == "==" {
				return satisfied
			}
			if constraint.Operator == "!=" {
				return violated
			}
		}
		return unknown
	}

	// For non-nil constraints, check if we know the value is addressable/non-nil
	if constraint.Value == "nil" && constraint.Operator == "!=" {
		// Addressable expressions (except map indexing) are non-nil when addressed
		if tv.Addressable() {
			return unknown // Can't prove either way for addressable values
		}
	}

	// Try to extract constant value
	if tv.Value == nil {
		return unknown // Not a constant
	}

	// Handle different constant kinds
	switch tv.Value.Kind() {
	case constant.Int:
		intVal, ok := constant.Int64Val(tv.Value)
		if !ok {
			return unknown
		}

		constraintVal, ok := parseConstraintValue(constraint.Value)
		if !ok {
			return unknown
		}

		return compareValues(intVal, constraint.Operator, constraintVal)

	case constant.String:
		strVal := constant.StringVal(tv.Value)
		return checkStringValueConstraint(strVal, constraint)

	case constant.Bool:
		// Boolean constants - could add bool constraint checking later
		return unknown
	}

	return unknown
}

// checkStringValueConstraint checks a string value against a constraint.
func checkStringValueConstraint(strVal string, constraint types.Constraint) checkResult {
	if constraint.Value == `""` {
		isEmpty := strVal == ""
		switch constraint.Operator {
		case "!=":
			if isEmpty {
				return violated
			}
			return satisfied
		case "==":
			if isEmpty {
				return satisfied
			}
			return violated
		}
	}
	return unknown
}

// assumeSatisfiesConstraint checks if an assumes statement satisfies a constraint.
func assumeSatisfiesConstraint(assume, constraint types.Constraint, arg ast.Expr) bool {
	// Get the argument name if it's an identifier
	argName := ""
	if ident, ok := arg.(*ast.Ident); ok {
		argName = ident.Name
	}

	// Check if assume is about the same variable as the argument
	if argName != "" && assume.Variable == argName {
		// Check if the assumed constraint implies the required constraint
		if assume.Operator == constraint.Operator && assume.Value == constraint.Value {
			return true
		}
		// More sophisticated implication checking could go here
		// e.g., x > 5 implies x > 0
	}

	return false
}

// checkLiteralConstraint checks a basic literal against a constraint.
//
// requires: lit != nil
func checkLiteralConstraint(lit *ast.BasicLit, constraint types.Constraint) checkResult {
	litValue, ok := parseLiteralValue(lit.Value, lit.Kind)
	if !ok {
		return unknown
	}

	// Handle string constraints
	if lit.Kind == token.STRING {
		return checkStringConstraint(lit.Value, constraint)
	}

	// Parse the constraint value
	constraintValue, ok := parseConstraintValue(constraint.Value)
	if !ok {
		return unknown
	}

	// Compare based on operator
	return compareValues(litValue, constraint.Operator, constraintValue)
}

// checkStringConstraint checks a string literal against a constraint.
func checkStringConstraint(litValue string, constraint types.Constraint) checkResult {
	// Remove quotes from literal
	unquoted := strings.Trim(litValue, "\"")

	if constraint.Value == `""` {
		isEmpty := unquoted == ""
		switch constraint.Operator {
		case "!=":
			if isEmpty {
				return violated
			}
			return satisfied
		case "==":
			if isEmpty {
				return satisfied
			}
			return violated
		}
	}

	return unknown
}

// checkNegativeLiteralConstraint handles negative number literals like -1.
//
// requires: lit != nil
func checkNegativeLiteralConstraint(lit *ast.BasicLit, constraint types.Constraint) checkResult {
	litValue, ok := parseLiteralValue(lit.Value, lit.Kind)
	if !ok {
		return unknown
	}

	// Negate the value
	negValue := -litValue

	constraintValue, ok := parseConstraintValue(constraint.Value)
	if !ok {
		return unknown
	}

	return compareValues(negValue, constraint.Operator, constraintValue)
}

// checkNilConstraint checks a nil literal against a constraint.
func checkNilConstraint(constraint types.Constraint) checkResult {
	if constraint.Value == "nil" {
		if constraint.Operator == "!=" {
			return violated // nil != nil is false
		}
		if constraint.Operator == "==" {
			return satisfied // nil == nil is true
		}
	}
	return unknown
}

// getLiteralLength returns the length of a literal expression.
// Supports:
//   - Slice literals: []int{1,2,3} -> 3
//   - Array literals: [3]int{1,2,3} -> 3
//   - String literals: "hello" -> 5
//   - Empty literals: []int{} -> 0, "" -> 0
//
// Returns the length and true if the expression has a determinable length,
// otherwise returns 0 and false.
func getLiteralLength(expr ast.Expr) (int, bool) {
	switch e := expr.(type) {
	case *ast.CompositeLit:
		// Slice and array literals: []int{1,2,3} or [3]int{1,2,3}
		// The length is the number of elements in the literal
		return len(e.Elts), true

	case *ast.BasicLit:
		// String literals: "hello"
		if e.Kind == token.STRING {
			// Remove quotes and get string length
			// Handle both "" and `` strings
			s := e.Value
			if len(s) >= 2 {
				if s[0] == '"' {
					// Interpret escape sequences
					unquoted, err := strconv.Unquote(s)
					if err == nil {
						return len(unquoted), true
					}
				} else if s[0] == '`' {
					// Raw string literal - just remove backticks
					return len(s) - 2, true
				}
			}
		}

	case *ast.CallExpr:
		// Type conversions like []byte("hello") or []rune("test")
		// Check if this is a type conversion to a slice type
		if _, ok := e.Fun.(*ast.ArrayType); ok {
			// []byte("hello") - the argument determines length
			if len(e.Args) == 1 {
				return getLiteralLength(e.Args[0])
			}
		}
	}

	return 0, false
}

// parseLiteralValue parses a Go literal string to an int64.
func parseLiteralValue(s string, kind token.Token) (int64, bool) {
	switch kind {
	case token.INT:
		val, err := strconv.ParseInt(s, 0, 64)
		return val, err == nil
	case token.STRING:
		// For strings, return 0 for empty, 1 for non-empty (simplified)
		unquoted := strings.Trim(s, "\"")
		if unquoted == "" {
			return 0, true
		}
		return 1, true
	}
	return 0, false
}

// parseConstraintValue parses the value part of a constraint.
func parseConstraintValue(s string) (int64, bool) {
	// Handle special values
	if s == `""` {
		return 0, true // empty string
	}

	// Parse integer
	val, err := strconv.ParseInt(s, 0, 64)
	return val, err == nil
}

// compareValues compares two values with an operator.
func compareValues(left int64, op string, right int64) checkResult {
	var result bool
	switch op {
	case ">":
		result = left > right
	case ">=":
		result = left >= right
	case "<":
		result = left < right
	case "<=":
		result = left <= right
	case "==":
		result = left == right
	case "!=":
		result = left != right
	default:
		return unknown
	}

	if result {
		return satisfied
	}
	return violated
}

// getFuncName extracts the function name from a call expression.
//
// requires: expr != nil
func getFuncName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	default:
		return ""
	}
}

// getStdlibFuncPath extracts the full function path (package.Function) from a call expression.
// This is used to look up stdlib facts. Returns empty strings if not a qualified call.
// For example, os.ReadFile returns ("os", "ReadFile").
//
// requires: pass != nil
// requires: expr != nil
func getStdlibFuncPath(pass *analysis.Pass, expr ast.Expr) (pkgName, funcName string) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", ""
	}

	funcName = sel.Sel.Name

	// The X part should be an identifier referring to a package
	ident, ok := sel.X.(*ast.Ident)
	if !ok {
		return "", ""
	}

	// Use type info to verify this is a package reference
	if pass.TypesInfo != nil {
		if obj, ok := pass.TypesInfo.Uses[ident]; ok {
			if _, isPkg := obj.(*gotypes.PkgName); isPkg {
				pkgName = ident.Name
				return pkgName, funcName
			}
		}
	}

	// Fallback: just use the identifier name
	// This may not be accurate for all cases but handles common patterns
	pkgName = ident.Name
	return pkgName, funcName
}

// getSelectorString extracts the full selector path from an expression.
// Returns the selector string and true if the expression is a simple identifier
// or a selector expression (like "c" or "c.User" or "c.User.Email").
// Returns "", false for other expression types.
func getSelectorString(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name, true
	case *ast.SelectorExpr:
		base, ok := getSelectorString(e.X)
		if !ok {
			return "", false
		}
		return base + "." + e.Sel.Name, true
	case *ast.ParenExpr:
		return getSelectorString(e.X)
	}
	return "", false
}

// formatExpr formats an expression as a string for diagnostic messages.
//
// requires: pass != nil
// requires: expr != nil
func formatExpr(pass *analysis.Pass, expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Value
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return formatExpr(pass, e.X) + "." + e.Sel.Name
	case *ast.UnaryExpr:
		if lit, ok := e.X.(*ast.BasicLit); ok {
			return e.Op.String() + lit.Value
		}
		return e.Op.String() + formatExpr(pass, e.X)
	case *ast.BinaryExpr:
		return formatExpr(pass, e.X) + " " + e.Op.String() + " " + formatExpr(pass, e.Y)
	case *ast.ParenExpr:
		return "(" + formatExpr(pass, e.X) + ")"
	case *ast.CompositeLit:
		return "{...}"
	case *ast.CallExpr:
		return formatExpr(pass, e.Fun) + "(...)"
	}
	return "?"
}

// formatCallExpr formats a function call expression as "FuncName(arg1, arg2, ...)".
// This is used in error messages to provide context about the call site.
//
// requires: pass != nil
// requires: funcName != ""
func formatCallExpr(pass *analysis.Pass, funcName string, args []ast.Expr) string {
	var argStrs []string
	for _, arg := range args {
		argStrs = append(argStrs, formatExpr(pass, arg))
	}
	return funcName + "(" + strings.Join(argStrs, ", ") + ")"
}

// isNonNilExpr determines if an expression is guaranteed to be non-nil.
// This recognizes built-in Go expressions that always produce non-nil values:
// - make(T, ...) calls for slices, maps, and channels
// - new(T) calls
// - &x (address-of any expression)
// - &T{} (address-of composite literal)
// - []T{...} (slice literals)
// - map[K]V{...} (map literals)
// - func() {} (function literals)
// - []byte(string) and similar type conversions that produce non-nil slices
//
// requires: expr != nil
func isNonNilExpr(expr ast.Expr, info *gotypes.Info) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		// Unwrap parenthesized expressions: (&Config{}) -> &Config{}
		return isNonNilExpr(e.X, info)

	case *ast.UnaryExpr:
		// &x is always non-nil (address of anything)
		if e.Op == token.AND {
			return true
		}

	case *ast.CompositeLit:
		// Slice, array, and map literals are non-nil: []int{}, map[string]int{}, [3]int{}
		return true

	case *ast.FuncLit:
		// Function literals are non-nil: func() {}
		return true

	case *ast.CallExpr:
		return isNonNilCallExpr(e, info)
	}

	return false
}

// isNonNilCallExpr checks if a call expression produces a non-nil result.
// Handles make(), new(), and type conversions to slice types.
//
// requires: call != nil
func isNonNilCallExpr(call *ast.CallExpr, info *gotypes.Info) bool {
	switch fun := call.Fun.(type) {
	case *ast.Ident:
		// Check if this builtin is known to return non-nil
		if builtins.ReturnsNonNil(fun.Name) {
			return true
		}

	case *ast.ArrayType:
		// Type conversion: []byte("string"), []int{...}, []rune("string")
		// When the function position is an ArrayType, it's a type conversion
		// e.g., []byte("hello") has Fun = []byte (ArrayType)
		return true

	case *ast.MapType:
		// Type conversion to map type (rare but possible with composite lit)
		return true
	}

	// Check if it's a type conversion to a slice type using type info
	// This handles cases where the conversion type might be an identifier
	// referencing a type alias for a slice
	if info != nil {
		if tv, ok := info.Types[call.Fun]; ok {
			// Check if we're converting to a non-nil producing type
			// Type conversions with slice types from non-nil sources produce non-nil
			if tv.IsType() {
				// Check if we're converting from a string to a slice type
				// e.g., []byte("hello") or []rune("test")
				if len(call.Args) == 1 {
					if argTV, ok := info.Types[call.Args[0]]; ok {
						// String to byte/rune slice conversion is always non-nil
						if isStringType(argTV.Type) && isSliceType(tv.Type) {
							return true
						}
					}
				}
			}
		}
	}

	return false
}

// isStringType checks if a type is a string type.
func isStringType(t gotypes.Type) bool {
	if basic, ok := t.Underlying().(*gotypes.Basic); ok {
		return basic.Kind() == gotypes.String
	}
	return false
}

// isSliceType checks if a type is a slice type.
func isSliceType(t gotypes.Type) bool {
	_, ok := t.Underlying().(*gotypes.Slice)
	return ok
}

// getLineStart returns the position of the start of the line containing pos.
// This is used to insert suggested fixes (like assumes comments) at the beginning of a line.
//
// requires: pass != nil
func getLineStart(pass *analysis.Pass, pos token.Pos) token.Pos {
	file := pass.Fset.File(pos)
	line := file.Line(pos)
	return file.LineStart(line)
}
