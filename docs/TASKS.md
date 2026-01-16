# gobound Task Instructions for LLM Agents

This document provides structured task instructions optimized for LLM agents (Claude, GPT, etc.) to implement gobound features.

## How to Use This Document

1. **Select a task** from the "Available Tasks" section below
2. **Read the full task specification** in ROADMAP.md for context
3. **Follow the checklist** - each checkbox is a verification point
4. **Run tests** after each change
5. **Report completion** only when ALL acceptance criteria pass

## Current Project State

```
gobound/
├── cmd/gobound/main.go          # CLI entry point (singlechecker.Main)
├── pkg/analyzer/analyzer.go     # PRIMARY: All constraint checking logic (~1500 lines)
├── pkg/analyzer/analyzer_test.go # Tests using analysistest framework
├── pkg/analyzer/testdata/src/   # Test cases organized by feature
├── pkg/parser/                  # Constraint parsing from comments
├── pkg/types/                   # Constraint type definitions
└── docs/ROADMAP.md              # Detailed task specifications
```

**Key insight:** All constraint checking happens in `pkg/analyzer/analyzer.go`. This is the main file you'll modify.

---

## Task Template

Each task follows this structure:

```
### Task X.Y: [Name]

**Priority:** [1-5]
**Estimated Complexity:** [Low/Medium/High/Very High]
**Dependencies:** [List of prerequisite tasks]
**Expected Warning Reduction:** [Number]

**Pre-Implementation Checklist:**
- [ ] Read ROADMAP.md Task X.Y completely
- [ ] Run existing tests: `go test ./pkg/analyzer/...`
- [ ] Run self-dogfooding: `./gobound ./pkg/... ./cmd/...`
- [ ] Note current warning count: ___

**Implementation Steps:**
1. [Step 1]
2. [Step 2]
...

**Post-Implementation Checklist:**
- [ ] New test file created: `pkg/analyzer/testdata/src/[feature]/[feature].go`
- [ ] New test function added to `analyzer_test.go`
- [ ] All tests pass: `go test ./pkg/analyzer/... -v`
- [ ] Self-dogfooding warnings reduced
- [ ] No regressions in existing tests

**Pass Criteria:**
- All acceptance criteria from ROADMAP.md satisfied
- Test coverage for happy path and edge cases
- Self-dogfooding shows expected warning reduction
```

---

## Available Tasks (Priority Order)

### Task 2.6: Parameter Constraint Propagation

**Priority:** 2 (Medium Impact)
**Estimated Complexity:** Medium
**Dependencies:** None (uses existing infrastructure)
**Expected Warning Reduction:** ~25

**Pre-Implementation Checklist:**
- [ ] Read ROADMAP.md Task 2.6 completely
- [ ] Run existing tests: `go test ./pkg/analyzer/...`
- [ ] Run self-dogfooding: `./gobound ./pkg/... ./cmd/... 2>&1 | wc -l`
- [ ] Note current warning count: ___

**Implementation Steps:**

1. **Understand the current flow:**
   ```go
   // In analyzer.go, find checkCallSite()
   // It currently checks arguments against callee's requires
   // We need to also consider caller's requires as known facts
   ```

2. **Add parameter facts to context:**
   ```go
   // In findContainingFunction() or checkCallSite(), before checking args:
   // 1. Get the enclosing function's FuncInfo
   // 2. Extract its requires constraints
   // 3. Add them as known facts for parameters
   ```

3. **Modify fact checking logic:**
   ```go
   // When checking if argument satisfies constraint:
   // Check if argument is a parameter name that has a matching constraint
   func parameterSatisfiesConstraint(paramName string, constraint Constraint, enclosingFuncInfo *funcInfo) bool {
       for _, req := range enclosingFuncInfo.Requires {
           if req.Variable == paramName && constraintsCompatible(req, constraint) {
               return true
           }
       }
       return false
   }
   ```

4. **Create test file:**
   ```bash
   mkdir -p pkg/analyzer/testdata/src/paramflow
   ```

   Create `paramflow.go`:
   ```go
   package paramflow

   // requires: x != nil
   func inner(x *int) {}

   // requires: p != nil
   func outer(p *int) {
       inner(p)  // want no diagnostic - p is constrained
   }

   func unconstrained(p *int) {
       inner(p)  // want "cannot prove constraint: x != nil"
   }
   ```

5. **Add test function:**
   ```go
   func TestAnalyzerParamFlow(t *testing.T) {
       testdata := analysistest.TestData()
       analysistest.Run(t, testdata, analyzer.Analyzer, "paramflow")
   }
   ```

**Post-Implementation Checklist:**
- [ ] Test file: `pkg/analyzer/testdata/src/paramflow/paramflow.go`
- [ ] Test function: `TestAnalyzerParamFlow` in `analyzer_test.go`
- [ ] All tests pass: `go test ./pkg/analyzer/... -v`
- [ ] Self-dogfooding warnings reduced by ~25
- [ ] No regressions

**Pass Criteria:**
- `// requires: x != nil` on outer function allows passing `x` to inner function with same constraint
- Works for nil, numeric, and string constraints
- Does NOT allow passing reassigned variables (only original parameters)

---

### Task 2.7: If-Branch Fact Propagation

**Priority:** 2 (Medium Impact)
**Estimated Complexity:** Medium-High
**Dependencies:** None
**Expected Warning Reduction:** ~30

**Pre-Implementation Checklist:**
- [ ] Read ROADMAP.md Task 2.7 completely
- [ ] Run existing tests: `go test ./pkg/analyzer/...`
- [ ] Run self-dogfooding: `./gobound ./pkg/... ./cmd/... 2>&1 | wc -l`
- [ ] Note current warning count: ___

**Implementation Steps:**

1. **Create condition extractor:**
   ```go
   // Extract fact from binary expression like "x != nil"
   func extractConditionFact(cond ast.Expr) (varName, op, value string, ok bool) {
       binExpr, ok := cond.(*ast.BinaryExpr)
       if !ok {
           return "", "", "", false
       }

       // Get variable name from left side
       ident, ok := binExpr.X.(*ast.Ident)
       if !ok {
           return "", "", "", false
       }
       varName = ident.Name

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
       value = formatExpr(nil, binExpr.Y)
       return varName, op, value, true
   }
   ```

2. **Track facts per AST node position:**
   ```go
   // New type to track facts at specific positions
   type positionFacts struct {
       // Map from variable name to known facts
       facts map[string][]Constraint
       // Valid range (start, end positions)
       startPos, endPos token.Pos
   }
   ```

3. **Visit if-statements:**
   ```go
   // In the inspector, add handling for *ast.IfStmt
   insp.Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
       ifStmt := n.(*ast.IfStmt)

       // Extract condition fact
       varName, op, value, ok := extractConditionFact(ifStmt.Cond)
       if !ok {
           return
       }

       // Add fact for the if-body
       // ... store fact with position range of ifStmt.Body
   })
   ```

4. **Use facts when checking calls:**
   ```go
   // In checkCallSite, check if we're inside an if-body with relevant facts
   func getFactsAtPosition(pos token.Pos, allFacts []positionFacts) map[string][]Constraint {
       result := make(map[string][]Constraint)
       for _, pf := range allFacts {
           if pos >= pf.startPos && pos <= pf.endPos {
               for k, v := range pf.facts {
                   result[k] = append(result[k], v...)
               }
           }
       }
       return result
   }
   ```

5. **Create test file:**
   ```go
   // testdata/src/ifbranch/ifbranch.go
   package ifbranch

   // requires: x != nil
   func useNonNil(x *int) {}

   func testIfNil(x *int) {
       if x != nil {
           useNonNil(x)  // want no diagnostic
       }
       useNonNil(x)  // want "cannot prove"
   }

   func testEarlyReturn(x *int) {
       if x == nil {
           return
       }
       useNonNil(x)  // want no diagnostic - after early return
   }
   ```

**Post-Implementation Checklist:**
- [ ] Test file: `pkg/analyzer/testdata/src/ifbranch/ifbranch.go`
- [ ] Test function: `TestAnalyzerIfBranch` in `analyzer_test.go`
- [ ] All tests pass
- [ ] Self-dogfooding warnings reduced by ~30
- [ ] Existing error-path tests still pass (don't break Task 1.4)

**Pass Criteria:**
- `if x != nil { use(x) }` - no warning inside if
- `if x == nil { return } use(x)` - no warning after early return
- `if x > 0 { needsPositive(x) }` - no warning inside if
- Does NOT break existing error-path detection

---

### Task 5.1: Control Flow Graph (CFG) Construction

**Priority:** 5 (Full Dataflow)
**Estimated Complexity:** High
**Dependencies:** None
**Expected Warning Reduction:** Foundation for ~100 warnings

**Pre-Implementation Checklist:**
- [ ] Read ROADMAP.md Task 5.1 completely
- [ ] Add dependency: `go get golang.org/x/tools/go/cfg`
- [ ] Study cfg package: https://pkg.go.dev/golang.org/x/tools/go/cfg
- [ ] Run existing tests

**Implementation Steps:**

1. **Create cfg.go:**
   ```go
   // pkg/analyzer/cfg.go
   package analyzer

   import (
       "go/ast"
       "go/token"
       "golang.org/x/tools/go/cfg"
   )

   // FuncCFG holds the CFG for a function
   type FuncCFG struct {
       Func   *ast.FuncDecl
       CFG    *cfg.CFG
       Blocks []*cfg.Block
   }

   // BuildCFG constructs a CFG for a function body
   func BuildCFG(fn *ast.FuncDecl, fset *token.FileSet) (*FuncCFG, error) {
       if fn.Body == nil {
           return nil, nil
       }

       c := cfg.New(fn.Body, mayReturn)

       return &FuncCFG{
           Func:   fn,
           CFG:    c,
           Blocks: c.Blocks,
       }, nil
   }

   // mayReturn reports whether a call expression may return
   func mayReturn(call *ast.CallExpr) bool {
       // For now, assume all calls may return
       // Could be enhanced to recognize panic(), os.Exit(), etc.
       return true
   }
   ```

2. **Add block-level fact tracking:**
   ```go
   // BlockFacts tracks facts at entry/exit of each block
   type BlockFacts struct {
       BlockIndex int
       EntryFacts map[string][]Constraint
       ExitFacts  map[string][]Constraint
   }

   // ComputeBlockFacts performs dataflow analysis on CFG
   func ComputeBlockFacts(fcfg *FuncCFG, initialFacts map[string][]Constraint) []BlockFacts {
       // Initialize
       facts := make([]BlockFacts, len(fcfg.Blocks))

       // Set entry block facts
       facts[0].EntryFacts = initialFacts

       // Fixed-point iteration
       changed := true
       for changed {
           changed = false
           for i, block := range fcfg.Blocks {
               // Merge facts from predecessors
               // Transfer through block statements
               // Check if exit facts changed
           }
       }

       return facts
   }
   ```

3. **Create test cases:**
   ```go
   // testdata/src/cfg/cfg.go
   package cfg

   // Basic CFG test - just ensure it doesn't crash
   func simpleIf(x int) int {
       if x > 0 {
           return x
       }
       return -x
   }

   func simpleLoop(n int) int {
       sum := 0
       for i := 0; i < n; i++ {
           sum += i
       }
       return sum
   }
   ```

**Post-Implementation Checklist:**
- [ ] New file: `pkg/analyzer/cfg.go`
- [ ] Test file: `pkg/analyzer/testdata/src/cfgtest/cfgtest.go`
- [ ] CFG builds without errors for all test functions
- [ ] Block successors/predecessors are correct
- [ ] No performance regression (< 10ms per function)

**Pass Criteria:**
- CFG construction succeeds for all Go control flow
- Basic blocks correctly identified
- Can iterate through blocks in topological order
- Foundation laid for Task 5.2 (SSA)

---

## Verification Commands

Run these commands to verify your implementation:

```bash
# Run all analyzer tests
go test ./pkg/analyzer/... -v

# Run specific test
go test ./pkg/analyzer/... -v -run TestAnalyzer[FeatureName]

# Run self-dogfooding
go build ./cmd/gobound && ./gobound ./pkg/... ./cmd/...

# Count warnings
./gobound ./pkg/... ./cmd/... 2>&1 | wc -l

# Check for regressions
go test ./... -v
```

---

## Common Patterns in analyzer.go

### Adding a new fact source

```go
// 1. Create collector function
func collectMyFacts(pass *analysis.Pass, insp *inspector.Inspector, funcConstraints map[string]*funcInfo) map[string][]myFact {
    result := make(map[string][]myFact)

    insp.Preorder([]ast.Node{(*ast.SomeNode)(nil)}, func(n ast.Node) {
        // Extract facts from node
        // Store in result keyed by function name
    })

    return result
}

// 2. Call in run() function
myFacts := collectMyFacts(pass, insp, funcConstraints)

// 3. Use in checkCallSite()
if facts, ok := myFacts[funcName]; ok {
    // Use facts when checking constraints
}
```

### Adding a new test case

```go
// 1. Create testdata/src/myfeature/myfeature.go
package myfeature

// requires: x != nil
func needsNonNil(x *int) {}

func testCase() {
    var p *int
    needsNonNil(p)  // want "cannot prove constraint: x != nil"

    q := new(int)
    needsNonNil(q)  // want no diagnostic
}

// 2. Add test function to analyzer_test.go
func TestAnalyzerMyFeature(t *testing.T) {
    testdata := analysistest.TestData()
    analysistest.Run(t, testdata, analyzer.Analyzer, "myfeature")
}
```

### The `// want` comment syntax

```go
// want "exact error message"           - expect this exact message
// want "pattern.*with.*regex"          - expect message matching regex
// want `literal backticks`             - expect literal string
needsNonNil(x)  // want "cannot prove constraint: x != nil"
```

---

## Task Completion Report Template

When completing a task, provide this report:

```markdown
## Task X.Y Completion Report

**Task:** [Name]
**Status:** COMPLETE / PARTIAL / BLOCKED

**Changes Made:**
- [ ] Modified: pkg/analyzer/analyzer.go (lines X-Y)
- [ ] Created: pkg/analyzer/testdata/src/feature/feature.go
- [ ] Added: TestAnalyzerFeature in analyzer_test.go

**Test Results:**
- All tests pass: YES / NO
- New test coverage: X test cases
- Self-dogfooding warnings: Before=X, After=Y (reduced by Z)

**Acceptance Criteria:**
- [x] Criterion 1
- [x] Criterion 2
- [ ] Criterion 3 (partial - explain)

**Known Limitations:**
- [List any edge cases not handled]

**Follow-up Tasks:**
- [Any new tasks discovered during implementation]
```

---

## Task Dependencies Graph

```
v1.0 (Complete)
├── 1.1 Non-nil expressions ✅
├── 1.2 Return propagation ✅
├── 1.3 Conditional returns ✅
├── 1.4 Error-path awareness ✅
├── 1.5 String literals ✅
├── 2.1 Assignment tracking ✅
├── 2.2 Method receivers ✅
├── 2.3 len() constraints ✅
├── 4.2 Better errors ✅
├── 4.3 Auto-fix ✅
└── 4.4 IDE integration ✅

v2.0 (Next)
├── 2.4 Map existence
├── 2.5 Type assertions
├── 2.6 Parameter constraint propagation ← START HERE
├── 2.7 If-branch facts
└── 4.1 Bulk ignore

v3.0 (Advanced)
├── 3.1 Stdlib knowledge
├── 3.2 Ensures
└── 3.3 Cross-package

v4.0 (Full Dataflow)
├── 5.1 CFG construction
├── 5.2 SSA-based tracking ← depends on 5.1
├── 5.3 Inter-procedural ← depends on 5.2
└── 5.4 Loop invariants ← depends on 5.1
```

---

## Quick Reference

| Task | File to Modify | Key Function | Test Pattern |
|------|---------------|--------------|--------------|
| 2.6 | analyzer.go | checkCallSite() | paramflow |
| 2.7 | analyzer.go | NEW: extractConditionFact() | ifbranch |
| 5.1 | cfg.go (NEW) | BuildCFG() | cfgtest |
| 5.2 | ssa.go (NEW) | BuildSSA() | ssatest |
