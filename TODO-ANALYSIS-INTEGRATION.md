# gobound - go/analysis Framework Integration TODO

> **For LLM Agents:** This document tracks the integration of gobound with the standard `golang.org/x/tools/go/analysis` framework. Each task includes context, exact file changes, acceptance criteria, and verification commands. Read the full task before implementing.

---

## Before You Start

1. **Read this entire document** - Understand the overall architecture change
2. **Read `docs/plans/go-analysis-integration.md`** - High-level design rationale
3. **Claim your task** - Mark `[→]` before starting ANY work
4. **Check dependencies** - Don't work on blocked tasks
5. **Run tests after each task** - `go test ./...` must pass

---

## Document Conventions

### Task Status
- `[ ]` = Not started
- `[→]` = In progress (YOU MUST SET THIS BEFORE STARTING)
- `[x]` = Complete (only after ALL acceptance criteria met AND tests pass)
- `[!]` = Blocked (add note explaining why)

### Task Tags
- `[R]` = Research task (no code changes, document findings)
- `[D]` = Has dependencies (see "Depends on" field)
- `[B]` = Blocking other tasks (complete ASAP)
- `[BREAKING]` = Changes existing API (update callers)

---

## Architecture Overview

### Current Flow (What Exists)
```
cmd/gobound/main.go
    ↓ calls
cmd/gobound/check.go (expandFiles, runs analysis)
    ↓ for each file
pkg/parser/parser.go: Parse(filename, src []byte)
    ↓ creates token.FileSet, calls parser.ParseFile internally
    ↓ returns *types.ConstraintSet
pkg/solver/solver.go: Check([]*types.ConstraintSet)
    ↓ calls os.ReadFile() to read files AGAIN
    ↓ calls parser.ParseFile() AGAIN to build AST
    ↓ returns []types.Diagnostic
pkg/report/: formats output
```

**Problem:** Files are read and parsed multiple times. No type information available.

### Target Flow (What We're Building)
```
cmd/gobound/main.go
    ↓ calls
singlechecker.Main(analyzer.Analyzer)  ← framework entry point
    ↓ framework provides
pkg/analyzer/analyzer.go: run(pass *analysis.Pass)
    ↓ pass.Files = pre-parsed AST (no file I/O needed)
    ↓ pass.TypesInfo = full type information
    ↓ pass.Fset = file positions
    ↓ calls
pkg/parser/: ParseFromAST(pass.Fset, pass.Files)  ← NO file I/O
    ↓ returns *types.ConstraintSet
pkg/solver/: CheckWithPass(pass, constraints)  ← uses pass.TypesInfo
    ↓ pass.Reportf() for diagnostics  ← framework handles output
```

**Benefit:** Single parse, type info available, works with `go vet` and IDEs.

---

## Key Concepts for Agents

### What is `*analysis.Pass`?
The framework calls your analyzer's `run` function with a `Pass` object containing:
```go
type Pass struct {
    Fset      *token.FileSet    // File positions (USE THIS, don't create new)
    Files     []*ast.File       // Pre-parsed AST (USE THIS, don't parse again)
    Pkg       *types.Package    // Package being analyzed
    TypesInfo *types.Info       // Full type information (USE THIS for type checks)
    ResultOf  map[*Analyzer]interface{}  // Results from dependent analyzers
    Report    func(Diagnostic)  // How to report issues
    // ...
}
```

### What is `inspector.Inspector`?
An efficient way to traverse the AST. Instead of `ast.Inspect(file, ...)`, use:
```go
inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
inspect.Preorder(nodeFilter, func(n ast.Node) { ... })
```

### Reporting Diagnostics
Instead of returning `[]types.Diagnostic`, call:
```go
pass.Reportf(node.Pos(), "message: %s", args...)
```

---

# Phase 1: Add Framework Dependency

## 1.1 Add golang.org/x/tools to go.mod [B]

**Status:** [x]

**Context:** The analysis framework is in `golang.org/x/tools`. We need this dependency before any other work.

**File to modify:** `go.mod`

**Current content:**
```
module github.com/gobound/gobound

go 1.21

require gopkg.in/yaml.v3 v3.0.1 // indirect
```

**Commands to run:**
```bash
cd /Users/owner/Desktop/dev/gobound
go get golang.org/x/tools/go/analysis@latest
go get golang.org/x/tools/go/analysis/passes/inspect@latest
go get golang.org/x/tools/go/analysis/singlechecker@latest
go get golang.org/x/tools/go/analysis/analysistest@latest
go mod tidy
```

**Acceptance criteria:**
- [ ] `go.mod` contains `golang.org/x/tools` dependency
- [ ] Running `go build ./...` succeeds
- [ ] Running `go mod verify` succeeds

**Verification:**
```bash
go build ./... && echo "SUCCESS"
grep "golang.org/x/tools" go.mod && echo "DEPENDENCY ADDED"
```

**DO NOT:**
- Modify any Go source files in this task
- Change the module name

**Depends on:** Nothing

---

# Phase 2: Create Analyzer Package

## 2.1 Create pkg/analyzer/analyzer.go Skeleton [B]

**Status:** [x]

**Context:** This is the bridge between the framework and gobound's existing code. Start with a skeleton that compiles but does nothing.

**File to create:** `pkg/analyzer/analyzer.go`

**Exact content to write:**
```go
// Package analyzer provides the go/analysis integration for gobound.
package analyzer

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer is the gobound analyzer for use with go/analysis framework.
// It verifies constraint annotations (requires/returns/assumes) on function boundaries.
var Analyzer = &analysis.Analyzer{
	Name:     "gobound",
	Doc:      "verifies constraint annotations (requires/returns/assumes) on function boundaries",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	// Get the inspector for efficient AST traversal
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Placeholder: just verify we can access the AST
	_ = inspect
	_ = pass.Files
	_ = pass.Fset
	_ = pass.TypesInfo

	// TODO: Phase 2.3 will implement actual analysis
	return nil, nil
}
```

**Acceptance criteria:**
- [ ] File exists at `pkg/analyzer/analyzer.go`
- [ ] Package name is `analyzer`
- [ ] `Analyzer` variable is exported
- [ ] `run` function accepts `*analysis.Pass` and returns `(interface{}, error)`
- [ ] Running `go build ./...` succeeds
- [ ] Running `go vet ./pkg/analyzer/...` succeeds

**Verification:**
```bash
go build ./pkg/analyzer/... && echo "ANALYZER BUILDS"
test -f pkg/analyzer/analyzer.go && echo "FILE EXISTS"
```

**DO NOT:**
- Implement actual analysis logic yet (that's task 2.3)
- Import gobound's parser or solver yet
- Add any flags to the analyzer yet

**Depends on:** 1.1

---

## 2.2 Create Analyzer Entry Point (Alternate Main) [D]

**Status:** [x]

**Context:** Create a new main file that uses the analysis framework. Keep the old main.go for now so we can compare behavior.

**File to create:** `cmd/gobound-analyzer/main.go`

**Exact content to write:**
```go
// Command gobound-analyzer is the go/analysis-based version of gobound.
// This is a transitional binary while we migrate from the custom CLI.
package main

import (
	"github.com/gobound/gobound/pkg/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
```

**Acceptance criteria:**
- [ ] File exists at `cmd/gobound-analyzer/main.go`
- [ ] Running `go build ./cmd/gobound-analyzer/` produces binary
- [ ] Running `./gobound-analyzer --help` shows analysis framework help
- [ ] Running `./gobound-analyzer ./examples/basic/` runs without errors (may produce no output since analysis is empty)

**Verification:**
```bash
go build -o gobound-analyzer ./cmd/gobound-analyzer/
./gobound-analyzer --help 2>&1 | head -5
./gobound-analyzer ./examples/basic/ && echo "ANALYZER RUNS"
```

**DO NOT:**
- Delete or modify `cmd/gobound/main.go`
- Add custom flags yet

**Depends on:** 2.1

---

## 2.3 Implement Basic Constraint Extraction in Analyzer [D][B]

**Status:** [x]

**Context:** Now make the analyzer actually extract constraints from comments. This connects the framework to the existing parser logic, but we'll call parser functions that work with AST nodes.

**File to modify:** `pkg/analyzer/analyzer.go`

**What to implement:**
1. Iterate over `pass.Files` (the pre-parsed AST files)
2. For each file, find `*ast.FuncDecl` nodes
3. Extract constraint comments from `fn.Doc` (the doc comment)
4. Extract assumes comments from function body
5. For now, just print/log what's found (diagnostics come later)

**Updated content (replace entire file):**
```go
// Package analyzer provides the go/analysis integration for gobound.
package analyzer

import (
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/gobound/gobound/pkg/types"
)

// Analyzer is the gobound analyzer for use with go/analysis framework.
var Analyzer = &analysis.Analyzer{
	Name:     "gobound",
	Doc:      "verifies constraint annotations (requires/returns/assumes) on function boundaries",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Collect all function constraints
	funcConstraints := make(map[string]*funcInfo)

	// First pass: extract constraints from function declarations
	nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		info := extractFuncInfo(fn, pass)
		if info != nil && (len(info.requires) > 0 || len(info.returns) > 0) {
			funcConstraints[fn.Name.Name] = info
		}
	})

	// Second pass: check call sites and returns
	// TODO: Implement in Phase 3

	// For now, just verify extraction works by reporting constraint count
	// Remove this debug output in Phase 3
	_ = funcConstraints

	return nil, nil
}

// funcInfo holds parsed constraint information for a function.
type funcInfo struct {
	name       string
	requires   []types.Constraint
	returns    []types.Constraint
	paramNames []string
}

// extractFuncInfo extracts constraint annotations from a function declaration.
func extractFuncInfo(fn *ast.FuncDecl, pass *analysis.Pass) *funcInfo {
	info := &funcInfo{
		name: fn.Name.Name,
	}

	// Extract parameter names
	if fn.Type.Params != nil {
		for _, field := range fn.Type.Params.List {
			for _, name := range field.Names {
				info.paramNames = append(info.paramNames, name.Name)
			}
		}
	}

	// Extract constraints from doc comment
	if fn.Doc != nil {
		for _, comment := range fn.Doc.List {
			text := strings.TrimPrefix(comment.Text, "//")
			text = strings.TrimSpace(text)

			pos := pass.Fset.Position(comment.Pos())

			if strings.HasPrefix(text, "requires:") {
				raw := strings.TrimPrefix(text, "requires:")
				raw = strings.TrimSpace(raw)
				constraint := parseConstraintExpr(raw, "requires", pos.Filename, pos.Line)
				if constraint != nil {
					info.requires = append(info.requires, *constraint)
				}
			} else if strings.HasPrefix(text, "returns:") {
				raw := strings.TrimPrefix(text, "returns:")
				raw = strings.TrimSpace(raw)
				constraint := parseConstraintExpr(raw, "returns", pos.Filename, pos.Line)
				if constraint != nil {
					info.returns = append(info.returns, *constraint)
				}
			}
		}
	}

	return info
}

// parseConstraintExpr parses a constraint expression string.
// This is a simplified version - reuse parser.ParseExpr in Phase 4.
func parseConstraintExpr(raw, kind, file string, line int) *types.Constraint {
	// Simple parsing for now - extract variable, operator, value
	// Format: "variable op value" e.g., "x > 0", "name != nil"

	operators := []string{">=", "<=", "!=", "==", ">", "<"}

	for _, op := range operators {
		if idx := strings.Index(raw, op); idx > 0 {
			variable := strings.TrimSpace(raw[:idx])
			value := strings.TrimSpace(raw[idx+len(op):])

			return &types.Constraint{
				Raw:      raw,
				Variable: variable,
				Operator: op,
				Value:    value,
				Kind:     kind,
				File:     file,
				Line:     line,
			}
		}
	}

	return nil
}
```

**Acceptance criteria:**
- [ ] Running `go build ./...` succeeds
- [ ] Running `./gobound-analyzer ./examples/basic/` succeeds (no errors)
- [ ] The `extractFuncInfo` function correctly parses doc comments
- [ ] Constraints are extracted with correct Kind ("requires" or "returns")
- [ ] Position information (File, Line) is captured from `pass.Fset`

**Verification:**
```bash
go build ./... && echo "BUILDS"
go build -o gobound-analyzer ./cmd/gobound-analyzer/
./gobound-analyzer ./examples/basic/ && echo "RUNS WITHOUT ERROR"
```

**DO NOT:**
- Report diagnostics yet (that's Phase 3)
- Handle assumes comments yet (that's a separate task)
- Modify existing parser package yet

**Depends on:** 2.1, 2.2

---

## 2.4 Add Analyzer Unit Tests [D]

**Status:** [x]

**Context:** The analysis framework has its own test helper `analysistest`. Tests use special `// want "pattern"` comments to specify expected diagnostics.

**File to create:** `pkg/analyzer/analyzer_test.go`

**Exact content to write:**
```go
package analyzer_test

import (
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/gobound/gobound/pkg/analyzer"
)

func TestAnalyzer(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, analyzer.Analyzer, "basic")
}
```

**Directory to create:** `pkg/analyzer/testdata/src/basic/`

**File to create:** `pkg/analyzer/testdata/src/basic/basic.go`

**Exact content:**
```go
package basic

// requires: x > 0
func NeedsPositive(x int) {}

// requires: s != ""
func NeedsNonEmpty(s string) {}

// returns: result >= 0
func ReturnsNonNegative() (result int) {
	return 0
}

func TestCalls() {
	NeedsPositive(5)  // OK - no diagnostic expected
	NeedsPositive(-1) // want "constraint violated: x > 0"
	NeedsPositive(0)  // want "constraint violated: x > 0"

	NeedsNonEmpty("hello") // OK
	NeedsNonEmpty("")      // want "constraint violated: s != \"\""
}
```

**Note:** The `// want "pattern"` comments tell the test framework what diagnostics to expect. Since we haven't implemented diagnostic reporting yet, this test will FAIL. That's expected - we'll make it pass in Phase 3.

**Acceptance criteria:**
- [ ] File `pkg/analyzer/analyzer_test.go` exists
- [ ] Directory `pkg/analyzer/testdata/src/basic/` exists
- [ ] File `pkg/analyzer/testdata/src/basic/basic.go` exists
- [ ] Running `go test ./pkg/analyzer/...` compiles (test may fail - that's expected)
- [ ] Test output shows which `// want` patterns were not matched

**Verification:**
```bash
go build ./pkg/analyzer/... && echo "BUILDS"
go test ./pkg/analyzer/... 2>&1 | head -20  # Will show failures, that's OK
```

**DO NOT:**
- Expect tests to pass yet (diagnostics not implemented)
- Add complex test cases yet

**Depends on:** 2.3

---

# Phase 3: Implement Diagnostic Reporting

## 3.1 Implement Call Site Checking [D][B]

**Status:** [x]

**Context:** When a function with `requires` constraints is called, check if the arguments satisfy those constraints. Report diagnostics using `pass.Reportf()`.

**File to modify:** `pkg/analyzer/analyzer.go`

**What to add:**
1. In the `run` function, add a second inspector pass for `*ast.CallExpr`
2. For each call, look up the callee's constraints in `funcConstraints`
3. Check each argument against the corresponding `requires` constraint
4. Call `pass.Reportf(pos, "message")` for violations

**Code to add (inside `run` function, after first pass):**
```go
	// Second pass: check call sites
	callFilter := []ast.Node{(*ast.CallExpr)(nil)}
	inspect.Preorder(callFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)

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

		// Check each argument against constraints
		checkCallArgs(pass, call, info)
	})
```

**Helper functions to add:**
```go
// getFuncName extracts the function name from a call expression.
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

// checkCallArgs checks if call arguments satisfy the function's requires constraints.
func checkCallArgs(pass *analysis.Pass, call *ast.CallExpr, info *funcInfo) {
	// Map parameter names to argument positions
	for i, constraint := range info.requires {
		// Find which parameter this constraint is for
		paramIdx := -1
		for j, name := range info.paramNames {
			if name == constraint.Variable {
				paramIdx = j
				break
			}
		}

		if paramIdx < 0 || paramIdx >= len(call.Args) {
			continue
		}

		arg := call.Args[paramIdx]
		result := checkArgAgainstConstraint(pass, arg, constraint)

		switch result {
		case violated:
			pass.Reportf(call.Pos(), "constraint violated: %s (argument is %s)",
				constraint.Raw, formatExpr(arg, pass))
		case unknown:
			pass.Reportf(call.Pos(), "cannot prove constraint: %s",
				constraint.Raw)
		}
		_ = i // avoid unused variable if loop uses i
	}
}

type checkResult int

const (
	satisfied checkResult = iota
	violated
	unknown
)

// checkArgAgainstConstraint checks if an argument satisfies a constraint.
func checkArgAgainstConstraint(pass *analysis.Pass, arg ast.Expr, constraint types.Constraint) checkResult {
	// Check if arg is a literal we can evaluate directly
	switch e := arg.(type) {
	case *ast.BasicLit:
		return checkLiteralConstraint(e, constraint)
	case *ast.Ident:
		if e.Name == "nil" {
			return checkNilConstraint(constraint)
		}
	case *ast.UnaryExpr:
		// Handle negative numbers like -1
		if e.Op.String() == "-" {
			if lit, ok := e.X.(*ast.BasicLit); ok {
				return checkNegativeLiteralConstraint(lit, constraint)
			}
		}
	}

	// Can't prove either way for non-literals
	return unknown
}

// checkLiteralConstraint checks a basic literal against a constraint.
func checkLiteralConstraint(lit *ast.BasicLit, constraint types.Constraint) checkResult {
	// Parse the literal value
	litValue, ok := parseLiteral(lit.Value)
	if !ok {
		return unknown
	}

	// Parse the constraint value
	constraintValue, ok := parseConstraintValue(constraint.Value)
	if !ok {
		return unknown
	}

	// Compare based on operator
	return compareValues(litValue, constraint.Operator, constraintValue)
}

// checkNegativeLiteralConstraint handles negative number literals like -1.
func checkNegativeLiteralConstraint(lit *ast.BasicLit, constraint types.Constraint) checkResult {
	litValue, ok := parseLiteral(lit.Value)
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

// parseLiteral parses a Go literal string to an int64.
func parseLiteral(s string) (int64, bool) {
	// Remove quotes for string literals
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		// String literal - return length for len() comparisons, or 0 for empty check
		if s == `""` {
			return 0, true // empty string
		}
		return 1, true // non-empty string (simplified)
	}

	// Parse integer
	var val int64
	_, err := fmt.Sscanf(s, "%d", &val)
	return val, err == nil
}

// parseConstraintValue parses the value part of a constraint.
func parseConstraintValue(s string) (int64, bool) {
	// Handle special values
	if s == `""` {
		return 0, true // empty string has "length" 0 for comparison purposes
	}

	// Parse integer
	var val int64
	_, err := fmt.Sscanf(s, "%d", &val)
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

// formatExpr formats an expression as a string for diagnostic messages.
func formatExpr(expr ast.Expr, pass *analysis.Pass) string {
	start := pass.Fset.Position(expr.Pos()).Offset
	end := pass.Fset.Position(expr.End()).Offset

	// Find the file containing this expression
	for _, f := range pass.Files {
		fileStart := pass.Fset.Position(f.Pos()).Offset
		fileEnd := pass.Fset.Position(f.End()).Offset
		if start >= fileStart && end <= fileEnd {
			// Read from the file's content via pass
			// For simplicity, just use the AST representation
			break
		}
	}

	// Fallback: use fmt to get a reasonable representation
	switch e := expr.(type) {
	case *ast.BasicLit:
		return e.Value
	case *ast.Ident:
		return e.Name
	case *ast.UnaryExpr:
		if lit, ok := e.X.(*ast.BasicLit); ok {
			return e.Op.String() + lit.Value
		}
	}
	return "?"
}
```

**Also add import:**
```go
import (
	"fmt"
	// ... existing imports
)
```

**Acceptance criteria:**
- [ ] Running `go build ./...` succeeds
- [ ] Running `./gobound-analyzer ./examples/basic/` reports violations
- [ ] `NeedsPositive(-1)` produces diagnostic "constraint violated: x > 0"
- [ ] `NeedsPositive(5)` produces NO diagnostic
- [ ] `NeedsPositive(someVar)` produces warning "cannot prove constraint: x > 0"
- [ ] Running `go test ./pkg/analyzer/...` passes for basic literal tests

**Verification:**
```bash
go build -o gobound-analyzer ./cmd/gobound-analyzer/
./gobound-analyzer ./examples/basic/ 2>&1
go test ./pkg/analyzer/... -v
```

**DO NOT:**
- Check return statements yet (that's 3.2)
- Handle assumes yet (that's 3.3)
- Handle string constraints beyond empty string check

**Depends on:** 2.3, 2.4

---

## 3.2 Implement Return Statement Checking [D]

**Status:** [x]

**Context:** When a function with `returns` constraints has a return statement, check if the returned value satisfies the constraint.

**File to modify:** `pkg/analyzer/analyzer.go`

**What to add:**
1. Third inspector pass for `*ast.ReturnStmt`
2. Find which function contains this return statement
3. Check return values against `returns` constraints

**Code to add (in `run` function, after call checking):**
```go
	// Third pass: check return statements
	returnFilter := []ast.Node{(*ast.ReturnStmt)(nil)}

	// Build a map of position ranges to function info for containment checking
	funcRanges := make(map[*ast.FuncDecl]*funcInfo)
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		fn := n.(*ast.FuncDecl)
		if info, ok := funcConstraints[fn.Name.Name]; ok {
			funcRanges[fn] = info
		}
	})

	inspect.Preorder(returnFilter, func(n ast.Node) {
		ret := n.(*ast.ReturnStmt)

		// Find which function this return is in
		var containingFunc *ast.FuncDecl
		var containingInfo *funcInfo
		for fn, info := range funcRanges {
			if fn.Body != nil && ret.Pos() >= fn.Body.Pos() && ret.End() <= fn.Body.End() {
				containingFunc = fn
				containingInfo = info
				break
			}
		}

		if containingFunc == nil || containingInfo == nil || len(containingInfo.returns) == 0 {
			return
		}

		// Check return values against constraints
		checkReturnValues(pass, ret, containingInfo)
	})
```

**Helper function to add:**
```go
// checkReturnValues checks if return values satisfy the function's returns constraints.
func checkReturnValues(pass *analysis.Pass, ret *ast.ReturnStmt, info *funcInfo) {
	if len(ret.Results) == 0 {
		return // No explicit return values
	}

	// For simplicity, check the first return value against constraints
	// that reference "result" or the first return value name
	for _, constraint := range info.returns {
		// Check if this constraint applies to any return value
		for i, result := range ret.Results {
			// Simple check: constraint variable is "result" or matches position
			if constraint.Variable == "result" || i == 0 {
				checkResult := checkArgAgainstConstraint(pass, result, constraint)
				switch checkResult {
				case violated:
					pass.Reportf(ret.Pos(), "return violates constraint: %s (returning %s)",
						constraint.Raw, formatExpr(result, pass))
				case unknown:
					pass.Reportf(ret.Pos(), "cannot prove return constraint: %s",
						constraint.Raw)
				}
			}
		}
	}
}
```

**Acceptance criteria:**
- [ ] Running `go build ./...` succeeds
- [ ] Return statements are checked against `returns` constraints
- [ ] `return -1` in a function with `returns: result >= 0` produces diagnostic
- [ ] `return 5` in a function with `returns: result >= 0` produces NO diagnostic

**Test file to add:** `pkg/analyzer/testdata/src/basic/returns.go`
```go
package basic

// returns: result > 0
func MustReturnPositive() (result int) {
	return 5  // OK
}

// returns: result > 0
func BadReturn() (result int) {
	return -1 // want "return violates constraint: result > 0"
}

// returns: result >= 0
func ZeroOK() (result int) {
	return 0 // OK
}
```

**DO NOT:**
- Handle multiple return values with named constraints
- Handle naked returns (return without values)

**Depends on:** 3.1

---

## 3.3 Implement Assumes Handling [D]

**Status:** [x]

**Context:** `// assumes: expr` comments inside function bodies should add facts that help prove constraints at subsequent call sites.

**File to modify:** `pkg/analyzer/analyzer.go`

**What to implement:**
1. Extract `// assumes:` comments from inside function bodies
2. Track which line each assumes is on
3. When checking a call site, gather assumes that appear before that line
4. Use assumes to satisfy constraints (if assumes matches constraint exactly, it's satisfied)

**Data structure to add:**
```go
// assumeInfo tracks an assumes comment and its location.
type assumeInfo struct {
	constraint types.Constraint
	line       int
}

// Add to funcInfo:
type funcInfo struct {
	// ... existing fields ...
	assumes []assumeInfo
}
```

**Code to add for extracting assumes (in `extractFuncInfo`):**
```go
	// Extract assumes from function body comments
	if fn.Body != nil {
		for _, stmt := range fn.Body.List {
			// Look for comment groups associated with statements
			// Note: Go AST doesn't directly associate comments with statements
			// We need to look at comment map or iterate all comments in file
		}

		// Alternative: search all comments in the file within function body range
		// This requires access to the file's comments, which we can get from pass.Files
	}
```

**Note:** Extracting assumes is tricky because Go's AST doesn't directly associate comments with statements. You may need to:
1. Get all comments from the file: iterate `f.Comments` for each file in `pass.Files`
2. Filter to comments within the function body's position range
3. Check if they match the `// assumes:` pattern

**Acceptance criteria:**
- [ ] `// assumes: x > 0` before a call prevents "cannot prove" warning when `x > 0` is required
- [ ] Assumes only affect code AFTER the assumes comment
- [ ] Multiple assumes accumulate

**Test case:**
```go
package basic

// requires: x > 0
func NeedsPositive(x int) {}

func TestAssumes() {
	val := getUnknown()
	// assumes: val > 0
	NeedsPositive(val)  // Should NOT warn - assumes provides the proof
}

func TestNoAssumes() {
	val := getUnknown()
	NeedsPositive(val)  // want "cannot prove constraint: x > 0"
}

func getUnknown() int { return 1 }
```

**DO NOT:**
- Track assumes through control flow
- Handle assumes after the call site

**Depends on:** 3.1, 3.2

---

# Phase 4: Integrate Existing Parser/Solver Code

## 4.1 Refactor Parser to Accept Pre-parsed AST [D][BREAKING]

**Status:** [x]

**Context:** The existing `pkg/parser` package reads files and parses them. We need a new function that accepts pre-parsed AST from the framework.

**File to modify:** `pkg/parser/parser.go`

**Current function (KEEP THIS):**
```go
func Parse(filename string, src []byte) (*types.ConstraintSet, error)
```

**New function to ADD:**
```go
// ParseFromAST extracts constraints from pre-parsed AST files.
// Use this when integrating with go/analysis framework.
//
// requires: fset != nil
// requires: len(files) > 0
func ParseFromAST(fset *token.FileSet, files []*ast.File) ([]*types.ConstraintSet, error) {
	var results []*types.ConstraintSet

	for _, file := range files {
		cs := &types.ConstraintSet{
			File:    fset.Position(file.Pos()).Filename,
			Package: file.Name.Name,
		}

		// Reuse existing extraction logic
		ast.Inspect(file, func(n ast.Node) bool {
			if fn, ok := n.(*ast.FuncDecl); ok {
				funcConstraints := extractFunctionConstraintsFromAST(fn, fset)
				cs.Constraints = append(cs.Constraints, funcConstraints...)

				bodyConstraints := extractBodyConstraintsFromAST(fn, file, fset)
				cs.Constraints = append(cs.Constraints, bodyConstraints...)
			}
			return true
		})

		results = append(results, cs)
	}

	return results, nil
}
```

**What to refactor:**
1. Create `extractFunctionConstraintsFromAST(fn *ast.FuncDecl, fset *token.FileSet)` - same logic as `extractFunctionConstraints` but without filename parameter
2. Create `extractBodyConstraintsFromAST(fn *ast.FuncDecl, file *ast.File, fset *token.FileSet)` - same logic but without filename
3. Have the original functions call these new ones internally

**Acceptance criteria:**
- [ ] New `ParseFromAST` function exists
- [ ] Original `Parse` function still works (backwards compatible)
- [ ] Running `go test ./pkg/parser/...` passes (existing tests)
- [ ] New function produces same results as old function for same input

**Verification:**
```bash
go test ./pkg/parser/... -v
go build ./...
```

**DO NOT:**
- Delete the original `Parse` function
- Change the return type
- Modify existing tests

**Depends on:** 2.3

---

## 4.2 Update Analyzer to Use Parser Package [D]

**Status:** [x]

**Context:** Replace the simplified parsing in `pkg/analyzer/analyzer.go` with calls to the real parser package.

**File to modify:** `pkg/analyzer/analyzer.go`

**Changes:**
1. Import `"github.com/gobound/gobound/pkg/parser"`
2. Replace `extractFuncInfo` with call to `parser.ParseFromAST`
3. Convert between parser's `types.ConstraintSet` and analyzer's internal representation

**Updated run function:**
```go
func run(pass *analysis.Pass) (interface{}, error) {
	// Use the real parser to extract constraints
	constraintSets, err := parser.ParseFromAST(pass.Fset, pass.Files)
	if err != nil {
		return nil, err
	}

	// Build function constraints map from parsed constraints
	funcConstraints := buildFuncConstraintsFromSets(constraintSets, pass)

	// ... rest of checking logic
}
```

**Acceptance criteria:**
- [ ] Analyzer imports and uses `pkg/parser`
- [ ] All parser tests still pass
- [ ] All analyzer tests still pass
- [ ] Complex constraint expressions (compound `&&`/`||`) are correctly parsed

**Depends on:** 4.1

---

## 4.3 Refactor Solver to Work Without File I/O [D][BREAKING]

**Status:** [ ]

**Context:** The current solver calls `os.ReadFile()` and `parser.ParseFile()` internally. We need a version that accepts AST and type info from the framework.

**Files to modify:**
- `pkg/solver/solver.go`
- `pkg/solver/calls.go`

**Current problematic patterns to fix:**

In `solver.go`:
```go
// BAD - reads files
src, err := os.ReadFile(set.File)
```

In `calls.go`:
```go
// BAD - parses files again
fset := token.NewFileSet()
file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
```

**New functions to add:**

```go
// CheckWithAST verifies constraints using pre-parsed AST and type information.
// Use this when integrating with go/analysis framework.
//
// requires: fset != nil
// requires: files != nil
// requires: info != nil (type information)
func CheckWithAST(fset *token.FileSet, files []*ast.File, info *types.Info, constraints []*types.ConstraintSet) []types.Diagnostic {
	// ... implementation using AST nodes directly
}
```

**Acceptance criteria:**
- [ ] New `CheckWithAST` function exists
- [ ] Original `Check` function still works (backwards compatible)
- [ ] No `os.ReadFile` or `parser.ParseFile` calls in new code path
- [ ] Existing solver tests still pass

**Depends on:** 4.2

---

## 4.4 Leverage pass.TypesInfo for Better Checking [D]

**Status:** [ ]

**Context:** The framework provides `pass.TypesInfo` which contains full type information. We can use this to:
1. Get constant values via `pass.TypesInfo.Types[expr].Value`
2. Resolve identifiers via `pass.TypesInfo.Uses[ident]`
3. Check types of expressions

**File to modify:** `pkg/analyzer/analyzer.go`

**Example usage:**
```go
// Check if expression is a constant we can evaluate
if tv, ok := pass.TypesInfo.Types[arg]; ok && tv.Value != nil {
	// tv.Value is a constant.Value - extract the actual value
	if intVal, ok := constant.Int64Val(tv.Value); ok {
		// Use intVal for comparison
	}
}
```

**Import to add:**
```go
import "go/constant"
```

**Acceptance criteria:**
- [ ] Constant expressions like `1 + 2` are correctly evaluated as `3`
- [ ] Named constants are resolved to their values
- [ ] Type mismatches (comparing int to string) are detected

**Depends on:** 4.3

---

# Phase 5: Update CLI and Tests

## 5.1 Replace Main CLI with singlechecker [D]

**Status:** [ ]

**Context:** Once the analyzer is fully working, replace the custom CLI with the framework's entry point.

**File to modify:** `cmd/gobound/main.go`

**New content:**
```go
// Command gobound verifies constraint annotations in Go code.
package main

import (
	"github.com/gobound/gobound/pkg/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
```

**Backup:** Before replacing, copy old main.go to `cmd/gobound-legacy/main.go` if you want to preserve it.

**Acceptance criteria:**
- [ ] `gobound ./...` works (no subcommand needed)
- [ ] `gobound --help` shows framework help
- [ ] Exit codes match framework conventions (0=pass, nonzero=diagnostics)
- [ ] JSON output works with `-json` flag

**Verification:**
```bash
go build -o gobound ./cmd/gobound/
./gobound ./examples/basic/
./gobound -json ./examples/basic/
./gobound --help
```

**DO NOT:**
- Delete check.go, files.go etc. until confirmed working
- Break the existing test suite

**Depends on:** 4.4

---

## 5.2 Migrate CLI Tests to analysistest [D]

**Status:** [ ]

**Context:** The existing `cmd/gobound/main_test.go` tests the old CLI. Convert to use `analysistest`.

**File to modify:** `cmd/gobound/main_test.go` (or delete and use `pkg/analyzer/analyzer_test.go`)

**Pattern to follow:**
```go
func TestGobound(t *testing.T) {
	testdata := analysistest.TestData()
	analysistest.Run(t, testdata, analyzer.Analyzer,
		"basic",
		"returns",
		"assumes",
		"violations",
		"warnings",
	)
}
```

**Test directories to create:**
```
pkg/analyzer/testdata/src/
├── basic/
│   └── basic.go
├── violations/
│   └── violations.go
├── warnings/
│   └── warnings.go
├── assumes/
│   └── assumes.go
└── crossfile/
    ├── api.go
    └── caller.go
```

**Acceptance criteria:**
- [ ] All test scenarios from old tests are covered
- [ ] `go test ./...` passes
- [ ] Test coverage is comparable to before

**Depends on:** 5.1

---

## 5.3 Delete Old CLI Code [D]

**Status:** [ ]

**Context:** Once all tests pass with the new framework-based CLI, remove the old custom CLI code.

**Files to delete:**
- [ ] `cmd/gobound/check.go` (old check command)
- [ ] `cmd/gobound/files.go` (old file expansion)
- [ ] `cmd/gobound-analyzer/` (transitional binary)
- [ ] Any backup files

**Files to keep:**
- `cmd/gobound/main.go` (new singlechecker main)
- `pkg/analyzer/` (the analyzer)
- `pkg/parser/` (still needed)
- `pkg/solver/` (still needed, but refactored)
- `pkg/types/` (still needed)
- `pkg/config/` (may need updates for framework flags)
- `pkg/report/` (may be deprecated if using framework output)

**Acceptance criteria:**
- [ ] All tests pass after deletion
- [ ] `go build ./...` succeeds
- [ ] No dead code remains

**DO NOT:**
- Delete until ALL tests pass
- Delete config loading if it's still used

**Depends on:** 5.2

---

# Phase 6: Documentation

## 6.1 Update README.md [D]

**Status:** [ ]

**Context:** Document the new CLI usage and `go vet` integration.

**Sections to update:**
1. Installation - now simpler (just `go install`)
2. Usage - `gobound ./...` instead of `gobound check ./...`
3. IDE Integration - describe gopls integration
4. `go vet` integration - `go vet -vettool=$(which gobound) ./...`

**Acceptance criteria:**
- [ ] Installation instructions work
- [ ] Usage examples are accurate
- [ ] IDE integration is documented
- [ ] `go vet` integration is documented

**Depends on:** 5.1

---

## 6.2 Add IDE Integration Guide [D]

**Status:** [ ]

**File to create:** `docs/ide-integration.md`

**Content outline:**
1. VS Code with gopls
2. GoLand
3. Neovim with nvim-lspconfig
4. Emacs with lsp-mode

**For each editor:**
- Installation steps
- Configuration needed
- Screenshot or example of diagnostics appearing

**Depends on:** 6.1

---

# Appendix: Verification Commands

Run these after completing all phases:

```bash
# Build everything
go build ./...

# Run all tests
go test ./... -v

# Test with go vet integration
go vet -vettool=$(which gobound) ./examples/basic/

# Test JSON output
gobound -json ./examples/basic/

# Test on gobound itself (it has constraint annotations!)
gobound ./pkg/...
```

---

# Appendix: Rollback Plan

If integration fails, you can:

1. **Keep both CLIs:** Have `gobound` (new) and `gobound-legacy` (old)
2. **Revert main.go:** Copy from git history
3. **Keep parallel implementations:** `analyzer/` alongside existing code

The key is: **don't delete working code until the new version passes all tests**.
