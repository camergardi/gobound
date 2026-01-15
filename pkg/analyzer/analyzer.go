// Package analyzer provides the go/analysis integration for gobound.
package analyzer

import (
	"go/ast"
	"go/constant"
	"go/token"
	gotypes "go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/gobound/gobound/pkg/parser"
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
	name       string
	requires   []types.Constraint
	returns    []types.Constraint
	paramNames []string
	decl       *ast.FuncDecl
}

// assumeInfo tracks an assumes comment and its location.
type assumeInfo struct {
	constraint types.Constraint
	line       int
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

	// Check call sites
	checkAllCallSites(pass, insp, funcConstraints, funcAssumes)

	// Check return statements
	checkAllReturnStmts(pass, insp, funcConstraints, funcAssumes)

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
//
// requires: pass != nil
func findFunctionForConstraint(pass *analysis.Pass, c types.Constraint, funcConstraints map[string]*funcInfo) string {
	constraintLine := c.Line

	var bestFunc string
	bestDist := int(^uint(0) >> 1) // Max int

	for funcName, info := range funcConstraints {
		if info.decl == nil {
			continue
		}
		funcLine := pass.Fset.Position(info.decl.Pos()).Line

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

// checkAllCallSites checks all function call sites for constraint violations.
//
// requires: pass != nil
// requires: insp != nil
func checkAllCallSites(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo) {
	callFilter := []ast.Node{(*ast.CallExpr)(nil)}
	insp.Preorder(callFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		checkCallSite(pass, call, funcConstraints, funcAssumes)
	})
}

// checkAllReturnStmts checks all return statements for constraint violations.
//
// requires: pass != nil
// requires: insp != nil
func checkAllReturnStmts(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo) {
	returnFilter := []ast.Node{(*ast.ReturnStmt)(nil)}
	insp.Preorder(returnFilter, func(n ast.Node) {
		ret := n.(*ast.ReturnStmt)
		checkReturnStmt(pass, ret, funcConstraints, funcAssumes)
	})
}

// checkCallSite checks if a function call satisfies the callee's requires constraints.
//
// requires: pass != nil
// requires: call != nil
func checkCallSite(pass *analysis.Pass, call *ast.CallExpr, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo) {
	// Get the function name being called
	funcName := getFuncName(call.Fun)
	if funcName == "" {
		return
	}

	// Look up constraints for this function
	info, ok := funcConstraints[funcName]
	if !ok || len(info.requires) == 0 {
		return
	}

	// Find which function this call is in (for assumes context)
	callPos := pass.Fset.Position(call.Pos())
	callerFunc := findContainingFunction(pass, callPos.Line, funcConstraints)

	// Get assumes that are before this call line
	activeAssumes := getActiveAssumes(funcAssumes, callerFunc, callPos.Line)

	// Check each requires constraint
	for _, constraint := range info.requires {
		// Find which parameter this constraint is for
		paramIdx := findParamIndex(constraint.Variable, info.paramNames)

		if paramIdx < 0 || paramIdx >= len(call.Args) {
			continue
		}

		arg := call.Args[paramIdx]
		result := checkArgAgainstConstraint(pass, arg, constraint, activeAssumes)

		switch result {
		case violated:
			pass.Reportf(call.Pos(), "constraint violated: %s (argument is %s)",
				constraint.Raw, formatExpr(pass, arg))
		case unknown:
			pass.Reportf(call.Pos(), "cannot prove constraint: %s",
				constraint.Raw)
		}
	}
}

// findParamIndex finds the parameter index for a constraint variable.
//
// returns: result >= -1
func findParamIndex(variable string, paramNames []string) int {
	for j, name := range paramNames {
		if name == variable {
			return j
		}
		// Handle len(param) constraints
		if strings.HasPrefix(variable, "len(") && strings.HasSuffix(variable, ")") {
			inner := variable[4 : len(variable)-1]
			if name == inner {
				return j
			}
		}
	}
	return -1
}

// findContainingFunction finds which function contains a given line.
//
// requires: pass != nil
func findContainingFunction(pass *analysis.Pass, line int, funcConstraints map[string]*funcInfo) string {
	for name, info := range funcConstraints {
		if info.decl == nil || info.decl.Body == nil {
			continue
		}
		bodyStart := pass.Fset.Position(info.decl.Body.Pos())
		bodyEnd := pass.Fset.Position(info.decl.Body.End())
		if line >= bodyStart.Line && line <= bodyEnd.Line {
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
func checkReturnStmt(pass *analysis.Pass, ret *ast.ReturnStmt, funcConstraints map[string]*funcInfo, funcAssumes map[string][]assumeInfo) {
	if len(ret.Results) == 0 {
		return
	}

	retPos := pass.Fset.Position(ret.Pos())

	// Find which function this return is in
	containingName := findContainingFunction(pass, retPos.Line, funcConstraints)
	if containingName == "" {
		return
	}

	containingInfo := funcConstraints[containingName]
	if containingInfo == nil || len(containingInfo.returns) == 0 {
		return
	}

	// Get assumes that are before this return
	activeAssumes := getActiveAssumes(funcAssumes, containingName, retPos.Line)

	// Check return values against constraints
	for _, constraint := range containingInfo.returns {
		// For simplicity, check the first return value against constraints with variable "result"
		// or any constraint (for single-value returns)
		for i, result := range ret.Results {
			if constraint.Variable == "result" || i == 0 {
				checkResult := checkArgAgainstConstraint(pass, result, constraint, activeAssumes)
				switch checkResult {
				case violated:
					pass.Reportf(ret.Pos(), "return violates constraint: %s (returning %s)",
						constraint.Raw, formatExpr(pass, result))
				case unknown:
					pass.Reportf(ret.Pos(), "cannot prove return constraint: %s",
						constraint.Raw)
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
//
// requires: pass != nil
// requires: arg != nil
func checkArgAgainstConstraint(pass *analysis.Pass, arg ast.Expr, constraint types.Constraint, assumes []types.Constraint) checkResult {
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
		// Built-in functions: make, new
		switch fun.Name {
		case "make", "new":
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
