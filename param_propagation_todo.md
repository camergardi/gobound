# Parameter Passthrough Constraint Inference - Implementation Tasks

## Overview

Add automatic constraint inference: when `func g(a) { h(a) }` and `h` requires `a != nil`, gobound infers `g` implicitly requires `a != nil`.

## Task 1: Add Data Structures [SEQUENTIAL - touches analyzer.go]

**File:** `pkg/analyzer/analyzer.go`

**Add after line ~38 (after funcInfo struct):**

```go
// inferredConstraint tracks a constraint inferred from call analysis
type inferredConstraint struct {
    paramName  string            // Parameter that needs the constraint
    constraint types.Constraint  // The inferred constraint
    source     constraintSource  // Provenance for error messages
}

// constraintSource tracks how a constraint was inferred
type constraintSource struct {
    calledFunc  string   // Directly called function
    calledParam string   // Parameter name in callee
    chain       []string // Full chain: ["g", "h", "k"]
    depth       int      // Inference depth
}

// parameterPassthrough records when a param flows directly to a callee
type parameterPassthrough struct {
    callerFunc    string    // Function containing the call
    callerParam   string    // Parameter name in caller
    calleeFunc    string    // Function being called
    calleeParam   int       // Index in callee's params (0-based)
    callPos       token.Pos // Position of the call
    wasReassigned bool      // True if param was reassigned before call
}
```

**Add field to funcInfo struct:**
```go
type funcInfo struct {
    name             string
    requires         []types.Constraint
    returns          []types.Constraint
    paramNames       []string
    receiverName     string
    decl             *ast.FuncDecl
    inferredRequires []inferredConstraint // NEW FIELD
}
```

---

## Task 2: Add collectParameterPassthroughs() [SEQUENTIAL - touches analyzer.go]

**File:** `pkg/analyzer/analyzer.go`

**Add new function that:**
1. Iterates all `*ast.CallExpr` nodes using `insp.Preorder`
2. For each call, finds which function contains it
3. For each argument, checks if it traces back to a parameter
4. Uses existing `funcVariableAliases` to follow alias chains
5. Uses existing `funcParamReassignments` to detect modifications
6. Returns `map[string][]parameterPassthrough` (funcName -> passthroughs)

**Signature:**
```go
func collectParameterPassthroughs(
    pass *analysis.Pass,
    insp *inspector.Inspector,
    funcConstraints map[string]*funcInfo,
    funcVariableAliases map[string][]variableAlias,
    funcParamReassignments map[string]map[string]token.Pos,
) map[string][]parameterPassthrough
```

**Helper function to add:**
```go
// traceToParameter checks if expr traces back to a parameter
// Returns (paramName, wasReassigned) or ("", false) if not a passthrough
func traceToParameter(
    expr ast.Expr,
    paramNames []string,
    receiverName string,
    aliases map[string]string, // varName -> aliasOf
    reassignments map[string]token.Pos,
    callPos token.Pos,
) (paramName string, wasReassigned bool)
```

**Logic for traceToParameter:**
1. If expr is not `*ast.Ident`, return ("", false)
2. Get the identifier name
3. Check if it's directly a parameter name
4. If not, follow alias chain (with visited set to prevent loops)
5. Check reassignment: if param was reassigned before callPos, set wasReassigned=true

**Reference existing patterns:**
- Look at `collectVariableAliases()` for how aliases are tracked
- Look at `collectParameterReassignments()` for reassignment tracking
- Look at `checkCallSite()` for how to iterate calls

---

## Task 3: Add inferTransitiveConstraints() [SEQUENTIAL - touches analyzer.go]

**File:** `pkg/analyzer/analyzer.go`

**Add fixed-point iteration function:**

```go
// inferTransitiveConstraints performs fixed-point iteration to infer constraints.
// It propagates callee requires constraints to callers through parameter passthroughs.
func inferTransitiveConstraints(
    funcConstraints map[string]*funcInfo,
    passthroughs map[string][]parameterPassthrough,
    maxDepth int,
)
```

**Algorithm:**
```
1. If maxDepth == 0, return (inference disabled)

2. Build reverse call graph: map[callee] -> []parameterPassthrough
   (who calls this function with parameter passthroughs)

3. Fixed-point loop (max 1000 iterations):
   changed := false

   For each funcName, info in funcConstraints:
     allRequires := getAllRequires(info) // explicit + already inferred

     For each passthrough where calleeFunc == funcName:
       If passthrough.wasReassigned: continue

       calleeParamName := info.paramNames[passthrough.calleeParam]

       For each req in allRequires:
         If req.constraint.Variable != calleeParamName: continue

         newDepth := req.source.depth + 1
         If maxDepth > 0 && newDepth > maxDepth: continue

         Create inferred constraint for caller:
           - Rewrite Variable to caller's param name
           - Build chain: [callerFunc] + req.source.chain

         callerInfo := funcConstraints[passthrough.callerFunc]
         If not hasInferredConstraint(callerInfo, newConstraint):
           Append to callerInfo.inferredRequires
           changed = true

   If !changed: break
```

**Helper functions to add:**
```go
// getAllRequires returns explicit + inferred requires as slice
func getAllRequires(info *funcInfo) []inferredConstraint

// hasInferredConstraint checks if equivalent constraint already exists
func hasInferredConstraint(info *funcInfo, c inferredConstraint) bool

// buildReverseCallGraph creates callee -> callers mapping
func buildReverseCallGraph(passthroughs map[string][]parameterPassthrough) map[string][]parameterPassthrough
```

---

## Task 4: Update checkCallSite() [SEQUENTIAL - touches analyzer.go]

**File:** `pkg/analyzer/analyzer.go`

**Modify checkCallSite() (~line 1498) to:**
1. Get both explicit `requires` and `inferredRequires`
2. Track whether each constraint is inferred
3. Use different error message format for inferred constraints

**Add helper struct:**
```go
type requiresForChecking struct {
    constraint types.Constraint
    isInferred bool
    source     constraintSource // Only set if isInferred
}

func getAllRequiresForChecking(info *funcInfo) []requiresForChecking
```

**Modify error messages:**
- Explicit violation: `"constraint violated: x != nil in call f(nil)"`
- Inferred violation: `"constraint violated: x != nil (inferred from f -> g -> h)"`
- Explicit unknown: `"cannot prove constraint: x != nil in call f(x)"`
- Inferred unknown: `"cannot prove constraint: x != nil (inferred from f -> g -> h)"`

**Add helper:**
```go
// formatInferenceChain formats ["g", "h", "k"] as "g -> h -> k"
func formatInferenceChain(chain []string) string
```

---

## Task 5: Update run() Pipeline [SEQUENTIAL - touches analyzer.go]

**File:** `pkg/analyzer/analyzer.go`

**In run() function (~line 121), add after existing collections:**

```go
// Collect parameter passthroughs
funcPassthroughs := collectParameterPassthroughs(pass, insp, funcConstraints,
    funcVariableAliases, funcParamReassignments)

// Infer transitive constraints (fixed-point iteration)
maxDepth := 3 // Default depth limit
inferTransitiveConstraints(funcConstraints, funcPassthroughs, maxDepth)
```

**Insert AFTER these existing lines:**
```go
funcIfBranchFacts := collectAllIfBranchFacts(pass, insp, funcConstraints)
```

**And BEFORE:**
```go
checkAllCallSites(...)
```

---

## Task 6: Create Test File [CAN RUN PARALLEL - different directory]

**File:** `pkg/analyzer/testdata/src/parampassthrough/parampassthrough.go`

**Create directory and test file with these cases:**

```go
package parampassthrough

// ==== Basic Inference ====

// requires: x != nil
func inner(x *int) {}

// No explicit requires - should infer x != nil
func outer(p *int) {
    inner(p)
}

func testBasic() {
    outer(nil) // want "cannot prove constraint: p != nil \\(inferred from outer -> inner\\)"
}

// ==== Alias Handling ====

func withAlias(a *int) {
    b := a
    inner(b) // Should infer a != nil through alias
}

func testAlias() {
    withAlias(nil) // want "cannot prove constraint: a != nil \\(inferred from"
}

// ==== Reassignment Blocks Inference ====

func withReassignment(p *int) {
    p = nil       // Reassignment!
    inner(p)      // Should NOT infer requires on outer p
}

func testReassignment() {
    withReassignment(nil) // No inferred constraint error (only inner's check fails)
}

// ==== Transitive Inference ====

func level3(x *int) { inner(x) }
func level2(x *int) { level3(x) }
func level1(x *int) { level2(x) }

func testTransitive() {
    level1(nil) // want "inferred from level1 -> level2 -> level3 -> inner"
}

// ==== Explicit Takes Precedence ====

// requires: n != nil
func hasExplicit(n *int) {
    inner(n)
}

func testExplicit() {
    hasExplicit(nil) // want "constraint violated: n != nil" (explicit, not inferred message)
}

// ==== Multiple Parameters ====

// requires: a != nil
// requires: b != nil
func needsBoth(a, b *int) {}

func passesFirst(x *int, y *int) {
    needsBoth(x, y) // Should infer x != nil, NOT y (y has no constraint)
}

func testMultipleParams() {
    var i int
    passesFirst(nil, &i) // want "cannot prove constraint: x != nil \\(inferred from"
}
```

---

## Execution Order

**MUST BE SEQUENTIAL (same file):**
1. Task 1: Data Structures
2. Task 2: collectParameterPassthroughs()
3. Task 3: inferTransitiveConstraints()
4. Task 4: Update checkCallSite()
5. Task 5: Update run() Pipeline

**CAN RUN IN PARALLEL:**
- Task 6: Create Test File (different directory)

---

## Verification After All Tasks

```bash
# Build
go build ./...

# Run existing tests (should still pass)
go test ./pkg/analyzer/...

# Run gobound on test file manually
go run ./cmd/gobound ./pkg/analyzer/testdata/src/parampassthrough/
```
