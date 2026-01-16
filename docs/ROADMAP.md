# Gobound Roadmap

This document contains the complete roadmap for gobound improvements discovered through self-dogfooding. Each task includes context, requirements, acceptance criteria, and implementation guidance.

## Progress Summary

| Task | Description | Status |
|------|-------------|--------|
| 1.1 | Track Built-in Non-Nil Expressions | ✅ Done |
| 1.2 | Propagate Return Constraints to Callers | ✅ Done |
| 1.3 | Parse Conditional Return Constraints | ✅ Done |
| 1.4 | Error-Path Awareness | ✅ Done |
| 1.5 | String Literal Non-Empty Recognition | ✅ Done |
| 2.1 | Assignment Tracking | ✅ Done |
| 2.2 | Method Receiver Nil Checks | ✅ Done |
| 2.3 | `len()` Constraint Verification | ✅ Done |
| 2.4 | Map Existence Checks | ✅ Done |
| 2.5 | Type Assertion Tracking | ✅ Done |
| 2.6 | Parameter Constraint Propagation | ✅ Done |
| 2.7 | If-Branch Fact Propagation | ✅ Done |
| 2.8 | Field/Selector Constraint Support | ✅ Done |
| 2.9 | Compound Condition Facts (&&, \|\|) | ✅ Done |
| 2.10 | Boolean Variable Fact Tracking | ⬜ TODO |
| 3.1 | Standard Library Knowledge | ✅ Done |
| 3.2 | Ensures (Post-conditions) | ⬜ TODO |
| 3.3 | Cross-Package Constraints | ⬜ TODO |
| 4.1 | Bulk Ignore Directives | ✅ Done |
| 5.1 | Control Flow Graph (CFG) Construction | ⬜ TODO |
| 5.2 | SSA-Based Fact Tracking | ⬜ TODO |
| 5.3 | Inter-Procedural Analysis | ⬜ TODO |
| 5.4 | Loop Invariant Detection | ⬜ TODO |
| 4.2 | Better Error Messages with Call Chain | ✅ Done |
| 4.3 | Auto-Fix Suggestions | ✅ Done |
| 4.4 | IDE Integration (via go/analysis) | ✅ Done |

**Completed: 19/24 tasks (79%)**

---

## Current State (v1)

**What v1 does:**
- Parses `// requires:`, `// returns:`, `// assumes:` comments
- Checks literal arguments against constraints (e.g., `needsPositive(-1)` → error)
- Tracks facts from `requires` and `assumes` within a function
- Cross-file constraint checking within the same package
- Ignore directives (`// gobound:ignore`, `// gobound:ignore all`)
- JSON and text output formats
- Exit codes: 0 (clean), 1 (warnings), 2 (errors)

**What v2 (analyzer) now supports:**
- ✅ Track values through assignments (`x := 5; f(x)`)
- ✅ Recognize built-in non-nil expressions (`[]byte()`, `make()`, `&{}`, `new()`)
- ✅ Propagate return constraints to callers
- ✅ Understand error-handling patterns (`if err != nil { return }`)
- ✅ Parse conditional returns (`returns: x != nil (when err == nil)`)
- ✅ Compound constraints (`x > 0 && x < 100`)
- ✅ Uses TypesInfo for accurate constant evaluation

**Self-dogfooding results:**
- 81 warnings when checking gobound's own code
- 0 errors (after adding appropriate ignore directives)
- Most warnings are "cannot prove" for cases v1 doesn't track

---

## Task Categories

### Priority 1: High Impact (Would eliminate 65+ warnings)

### Priority 2: Medium Impact (Common patterns)

### Priority 3: Advanced Features

### Priority 4: Developer Experience

---

## Priority 1 Tasks

### Task 1.1: Track Built-in Non-Nil Expressions ✅ DONE

**Context:**
When checking `Parse(file, []byte(src))`, gobound warns "cannot prove constraint: src != nil" even though `[]byte()` always returns a non-nil slice.

**Current behavior:**
```go
// requires: data != nil
func Process(data []byte) {}

func caller() {
    Process([]byte("hello"))  // WARNING: cannot prove data != nil
}
```

**Expected behavior:**
```go
func caller() {
    Process([]byte("hello"))  // PASS: []byte() always returns non-nil
}
```

**Expressions that are always non-nil:**
| Expression | Example | Reason |
|------------|---------|--------|
| `[]byte(string)` | `[]byte("hi")` | Conversion always succeeds |
| `[]T{...}` | `[]int{1,2,3}` | Slice literal |
| `make([]T, n)` | `make([]int, 10)` | Make never returns nil for slices |
| `make(map[K]V)` | `make(map[string]int)` | Make never returns nil for maps |
| `make(chan T)` | `make(chan int)` | Make never returns nil for channels |
| `new(T)` | `new(int)` | New always returns non-nil pointer |
| `&T{}` | `&Config{}` | Address-of always non-nil |
| `&variable` | `&x` | Address-of always non-nil |
| `func literal` | `func() {}` | Function literals are non-nil |

**Implementation location:** `pkg/solver/literal.go`

**Implementation approach:**
1. In `IsLiteral()`, recognize these patterns
2. Add new function `IsNonNilExpression(expr string) bool`
3. In `checkArgument()` (calls.go), check `IsNonNilExpression()` before returning Unknown
4. For nil constraints (`!= nil`), return `Satisfied` if expression is non-nil

**Files to modify:**
- `pkg/solver/literal.go` - Add `IsNonNilExpression()`
- `pkg/solver/calls.go` - Use it in `checkArgument()`

**Acceptance criteria:**
- [ ] `Process([]byte("x"))` passes for `requires: data != nil`
- [ ] `Process(make([]int, 5))` passes
- [ ] `Process(&Config{})` passes
- [ ] `Process(new(int))` passes
- [ ] All existing tests still pass
- [ ] Self-dogfooding warnings reduced by ~40

**Anti-patterns to avoid:**
- Don't try to evaluate the expressions, just pattern match
- Don't modify the parser, this is solver-level logic
- Don't break existing literal checking (numbers, nil, strings)

---

### Task 1.2: Propagate Return Constraints to Callers ✅ DONE

**Context:**
When `NewContext()` has `// returns: ctx != nil`, callers should know the returned value is non-nil.

**Current behavior:**
```go
// returns: ctx != nil
func NewContext() *Context {
    return &Context{Facts: make([]Fact, 0)}
}

func caller() {
    ctx := NewContext()
    CheckCallSite(call, fc, ctx)  // WARNING: cannot prove ctx != nil
}
```

**Expected behavior:**
```go
func caller() {
    ctx := NewContext()
    CheckCallSite(call, fc, ctx)  // PASS: NewContext guarantees ctx != nil
}
```

**Implementation approach:**
1. When processing a file, build a map of `funcName → returns constraints`
2. When encountering assignment `x := SomeFunc()`, check if `SomeFunc` has return constraints
3. Add those constraints as facts about `x` in the context
4. Handle multiple return values: `x, err := SomeFunc()` - apply constraints to respective variables

**Key insight:**
The return constraint `returns: result != nil` means the *first* return value satisfies that constraint. Need to map return constraint variables to actual assignment targets.

**Files to modify:**
- `pkg/solver/calls.go` - Extract return constraints when building func map
- `pkg/solver/assumes.go` - New function to apply return constraints to assignments
- `pkg/solver/solver.go` - Wire it together

**New data needed:**
```go
type FuncConstraints struct {
    Name       string
    Requires   []types.Constraint
    Returns    []types.Constraint  // Already exists
    ParamNames []string
    ReturnNames []string  // NEW: names of return values for mapping
}
```

**Acceptance criteria:**
- [ ] `ctx := NewContext()` followed by use of `ctx` doesn't warn for `!= nil`
- [ ] Works for functions in same file
- [ ] Works for functions in different files (same package)
- [ ] Multiple return values handled correctly
- [ ] Self-dogfooding warnings reduced by ~25

**Anti-patterns to avoid:**
- Don't assume return variable names match - map by position
- Don't break cross-file constraint checking
- Don't try to track through multiple assignments yet (that's task 2.1)

---

### Task 1.3: Parse Conditional Return Constraints ✅ DONE

**Context:**
Go functions often return `(result, error)` where result is only valid when error is nil. The syntax `returns: x != nil (when err == nil)` should express this.

**Current behavior:**
```go
// returns: cs != nil (when err == nil)
func Parse(filename string, src []byte) (*ConstraintSet, error)
```
The `(when err == nil)` part is not parsed - it's treated as part of the constraint text and fails to match.

**Expected behavior:**
The parser should extract:
- Constraint: `cs != nil`
- Condition: `err == nil`

And the solver should only require `cs != nil` when the caller has checked `err == nil`.

**Implementation approach:**

1. **Parser changes** (`pkg/parser/expr.go`):
```go
type Constraint struct {
    // ... existing fields ...
    Condition *Constraint  // NEW: optional condition for when this applies
}
```

2. **Parse the condition:**
```go
// Match pattern: "returns: X (when Y)"
// Extract X as main constraint, Y as condition
```

3. **Solver changes:**
When checking return constraint propagation, only add the fact if:
- There's no condition, OR
- The condition is satisfied in the current context

**Acceptance criteria:**
- [ ] `returns: x != nil (when err == nil)` parses correctly
- [ ] Condition is stored in Constraint struct
- [ ] Solver respects condition when propagating
- [ ] `if err != nil { return }` followed by use of result doesn't warn
- [ ] Backward compatible - constraints without conditions still work

**Anti-patterns to avoid:**
- Don't change the comment syntax, just parse it better
- Don't require conditions - they're optional
- Don't try to infer conditions automatically (yet)

---

### Task 1.4: Error-Path Awareness ✅ DONE

**Context:**
Go's error handling pattern creates implicit facts: after `if err != nil { return }`, the error-free path knows certain things are valid.

**Current behavior:**
```go
src, err := os.ReadFile(file)
if err != nil {
    continue
}
Parse(file, src)  // WARNING: cannot prove src != nil
```

**Expected behavior:**
```go
src, err := os.ReadFile(file)
if err != nil {
    continue  // After this, we're on the success path
}
Parse(file, src)  // PASS: on success path, src is valid
```

**Implementation approach:**

This is complex and may be deferred to v3. A simpler v2 approach:

1. Recognize the pattern `x, err := f(); if err != nil { return/continue/break }`
2. After the if block, add fact `err == nil` to context
3. Combine with Task 1.3 to propagate conditional returns

**Simpler alternative for v2:**
Add `// assumes: err == nil` implicitly after error-check-and-return patterns.

**Files to modify:**
- `pkg/solver/assumes.go` - Detect error check patterns
- `pkg/solver/solver.go` - Apply implicit assumes

**Acceptance criteria:**
- [ ] After `if err != nil { return }`, `err == nil` is known
- [ ] Combined with conditional returns, this eliminates most warnings
- [ ] Doesn't break existing assumes behavior
- [ ] Works with `return`, `continue`, `break`, `panic`

**Anti-patterns to avoid:**
- Don't try to do full control flow analysis
- Don't modify the AST, work with what the parser gives
- Start simple - exact pattern matching, not general inference

---

### Task 1.5: String Literal Non-Empty Recognition ✅ DONE

**Context:**
String literals like `"hello"` are obviously non-empty, but v1 doesn't recognize this.

**Current behavior:**
```go
// requires: s != ""
func needsNonEmpty(s string) {}

func caller() {
    needsNonEmpty("hello")  // WARNING: cannot prove s != ""
}
```

**Expected behavior:**
```go
func caller() {
    needsNonEmpty("hello")  // PASS: "hello" != ""
}
```

**Implementation location:** `pkg/solver/literal.go`

**Implementation approach:**
1. In `checkStringLiteral()`, handle `!= ""` operator
2. If literal is `"..."` with length > 2 (has content), it's non-empty
3. Return `Satisfied` for `!= ""` when string has content

**Current code in literal.go:**
```go
func checkStringLiteral(literalValue, constraintValue, operator string) CheckResult {
    // ... existing code only handles == and != for specific values
}
```

**Add:**
```go
// Handle non-empty check
if constraintValue == `""` && operator == "!=" {
    // Any string literal with content is non-empty
    if len(litStr) > 0 {
        return Satisfied
    }
    return Violated
}
```

**Acceptance criteria:**
- [ ] `needsNonEmpty("hello")` passes
- [ ] `needsNonEmpty("")` fails (correctly)
- [ ] `needsNonEmpty("x")` passes (single char)
- [ ] Existing string tests still pass

**Anti-patterns to avoid:**
- Don't change how string equality works
- Don't try to handle string concatenation
- Handle the empty string check specifically, not general comparisons

---

## Priority 2 Tasks

### Task 2.1: Assignment Tracking ✅ DONE

**Context:**
When a variable is assigned a known value, that fact should propagate to uses.

**Current behavior:**
```go
x := 5
needsPositive(x)  // WARNING: cannot prove x > 0
```

**Expected behavior:**
```go
x := 5
needsPositive(x)  // PASS: x == 5, and 5 > 0
```

**Implementation approach:**
1. When parsing function bodies, track simple assignments: `x := literal` or `x = literal`
2. Add facts to context: `x == value`
3. In constraint checking, if we know `x == 5` and need `x > 0`, evaluate `5 > 0`

**Scope for v2:**
- Only track direct literal assignments
- Don't track assignments from function calls (covered by Task 1.2)
- Don't track through control flow (if/else branches)

**Files to modify:**
- `pkg/solver/calls.go` - New function to extract assignments
- `pkg/solver/assumes.go` - Add assignment facts to context
- `pkg/solver/fact.go` - May need new fact types

**Acceptance criteria:**
- [ ] `x := 5; needsPositive(x)` passes
- [ ] `x := -1; needsPositive(x)` fails (correctly)
- [ ] `x := nil; needsNonNil(x)` fails (correctly)
- [ ] Reassignment updates fact: `x := 5; x = -1; needsPositive(x)` fails

**Anti-patterns to avoid:**
- Don't try to track through conditionals in v2
- Don't track slice/map element assignments
- Keep it simple: direct variable = literal only

---

### Task 2.2: Method Receiver Nil Checks ✅ DONE

**Context:**
Method receivers can be nil, which causes panics. We should be able to constrain them.

**Current behavior:**
No way to express or check receiver constraints.

**Expected behavior:**
```go
// The receiver is implicitly a parameter
// We could use: requires: c != nil
// Or a new syntax: receiver != nil
func (c *Context) AddFact(f Fact) {
    c.Facts = append(c.Facts, f)  // Panics if c is nil
}
```

**Design decision needed:**
How to express receiver constraints?
- Option A: `// requires: c != nil` (use receiver name)
- Option B: `// requires: receiver != nil` (special keyword)
- Option C: `// method-requires: != nil` (new directive type)

**Recommendation:** Option A - use receiver name, it's already in the signature.

**Implementation approach:**
1. When parsing method constraints, include receiver as first "parameter"
2. Extract receiver name from `func (name Type) Method()`
3. Check calls like `ctx.AddFact(f)` - the receiver `ctx` must satisfy constraints

**Files to modify:**
- `pkg/parser/extract.go` - Extract receiver name
- `pkg/solver/calls.go` - Include receiver in call site checking

**Acceptance criteria:**
- [ ] `// requires: c != nil` on method is parsed
- [ ] `ctx.AddFact(f)` is checked (ctx must be non-nil)
- [ ] `nil.AddFact(f)` fails (if we can detect it)
- [ ] Works with pointer and value receivers

**Anti-patterns to avoid:**
- Don't create new syntax if existing works
- Don't break function constraint parsing

---

### Task 2.3: `len()` Constraint Verification ✅ DONE

**Context:**
Constraints like `requires: len(s) > 0` should be checkable against literals.

**Current behavior:**
```go
// requires: len(s) > 0
func needsNonEmptySlice(s []int) {}

func caller() {
    needsNonEmptySlice([]int{1, 2, 3})  // WARNING: cannot prove len(s) > 0
}
```

**Expected behavior:**
```go
func caller() {
    needsNonEmptySlice([]int{1, 2, 3})  // PASS: len is 3, 3 > 0
}
```

**Implementation approach:**
1. When argument is slice/array/string literal, count elements
2. For constraints with `len(param)`, substitute actual length
3. Evaluate the resulting numeric constraint

**Files to modify:**
- `pkg/solver/literal.go` - Add `GetLiteralLength(expr string) (int, bool)`
- `pkg/solver/calls.go` - Handle `len()` constraints specially

**Acceptance criteria:**
- [ ] `needsNonEmptySlice([]int{1,2,3})` passes for `len(s) > 0`
- [ ] `needsNonEmptySlice([]int{})` fails for `len(s) > 0`
- [ ] Works with string literals: `"hello"` has len 5
- [ ] Works with array literals

**Anti-patterns to avoid:**
- Don't try to track len through variables
- Don't handle runtime-computed lengths
- Only handle literal expressions

---

### Task 2.4: Map Existence Checks

**Context:**
The Go pattern `if v, ok := m[k]; ok { use(v) }` guarantees v is valid.

**Current behavior:**
No tracking of map-ok patterns.

**Expected behavior:**
```go
if cfg, ok := configs[name]; ok {
    ProcessConfig(cfg)  // PASS: cfg is valid because ok is true
}
```

**Implementation approach:**
1. Recognize the pattern `v, ok := m[k]`
2. Inside the `if ok { }` block, add fact that v is the "found" value
3. For non-nil constraints, if map value type is pointer, v != nil when ok

**Note:** This is complex and may require control flow awareness. Consider deferring to v3.

**Simpler v2 alternative:**
Support explicit assumes: `// assumes: cfg != nil` inside the if block.

---

### Task 2.5: Type Assertion Tracking

**Context:**
Type assertions with ok check guarantee the value is of that type.

**Current behavior:**
No tracking.

**Expected behavior:**
```go
if s, ok := x.(string); ok {
    needsNonEmpty(s)  // s is definitely a string
}
```

**Implementation:** Similar to Task 2.4 - defer to v3 or use explicit assumes.

---

### Task 2.6: Parameter Constraint Propagation

**Context:**
When a function receives a parameter with constraints, and passes it to another function, the constraints should flow through.

**Current behavior:**
```go
// requires: data != nil
func Process(data []byte) {}

func wrapper(data []byte) {
    Process(data)  // WARNING: cannot prove data != nil
}

// requires: data != nil
func annotatedWrapper(data []byte) {
    Process(data)  // Should PASS: wrapper has same constraint
}
```

**Expected behavior:**
```go
// requires: data != nil
func annotatedWrapper(data []byte) {
    Process(data)  // PASS: data is constrained by wrapper's requires
}
```

**Implementation approach:**
1. When checking a call site, look up the enclosing function's `requires` constraints
2. If a parameter `p` has constraint `p != nil`, treat it as a known fact
3. When `p` is passed to another function requiring `!= nil`, the constraint is satisfied

**Key insight:**
This is different from tracking assignments - we're propagating the *constraint annotation* as a fact, not a concrete value.

**Files to modify:**
- `pkg/analyzer/analyzer.go` - In `checkCallSite()`, add parameter constraints as facts

**Acceptance criteria:**
- [ ] `// requires: x != nil` + `f(x)` where f requires `!= nil` → PASS
- [ ] Works for numeric constraints: `// requires: x > 0` + `needsPositive(x)` → PASS
- [ ] Works for string constraints: `// requires: s != ""` + `needsNonEmpty(s)` → PASS
- [ ] Self-dogfooding warnings reduced by ~25

**Anti-patterns to avoid:**
- Don't conflate with concrete value tracking (Task 2.1)
- Don't break existing assignment tracking
- Parameter facts should only apply to the original parameter, not reassigned values

**Test cases to add:**
```go
// testdata/src/paramflow/paramflow.go

// requires: x != nil
func outer(x *int) {
    inner(x)  // want no error - x is constrained
}

// requires: x != nil
func inner(x *int) {}

// requires: a > 0
// requires: b > 0
func mathOp(a, b int) {
    needsPositive(a)  // want no error
    needsPositive(b)  // want no error
}

// requires: x > 0
func needsPositive(x int) {}
```

---

### Task 2.7: If-Branch Fact Propagation

**Context:**
After an if-statement checks a condition, the true branch should know that condition holds.

**Current behavior:**
```go
func process(x *int) {
    if x != nil {
        useNonNil(x)  // WARNING: cannot prove x != nil
    }
}
```

**Expected behavior:**
```go
func process(x *int) {
    if x != nil {
        useNonNil(x)  // PASS: inside if x != nil block
    }
}
```

**Implementation approach:**
1. When visiting an `*ast.IfStmt`, extract the condition
2. Parse condition into constraint form (e.g., `x != nil`)
3. Add constraint as fact for statements inside the `if` body
4. For `else` branch, add the negation of the condition

**Scope for v2:**
- Only handle simple conditions: `x != nil`, `x > 0`, `x == value`
- Don't handle compound conditions (`&&`, `||`) initially
- Don't track through nested ifs initially

**Files to modify:**
- `pkg/analyzer/analyzer.go` - Add if-statement visitor
- New helper: `extractConditionFact(cond ast.Expr) (varName, op, value string, ok bool)`

**Acceptance criteria:**
- [ ] `if x != nil { useNonNil(x) }` → PASS
- [ ] `if x > 0 { needsPositive(x) }` → PASS
- [ ] `if x == nil { return } useNonNil(x)` → PASS (early return pattern)
- [ ] `if x != nil { } else { useNonNil(x) }` → ERROR in else branch
- [ ] Self-dogfooding warnings reduced by ~30

**Anti-patterns to avoid:**
- Don't try to handle all expression types at once
- Don't break existing error-path detection (Task 1.4)
- Start with simple binary comparisons only

**Test cases to add:**
```go
// testdata/src/ifbranch/ifbranch.go

// requires: x != nil
func useNonNil(x *int) {}

func testIfNil(x *int) {
    if x != nil {
        useNonNil(x)  // want no error
    }
    useNonNil(x)  // want "cannot prove"
}

func testIfNilEarlyReturn(x *int) {
    if x == nil {
        return
    }
    useNonNil(x)  // want no error - after early return
}

// requires: x > 0
func needsPositive(x int) {}

func testIfNumeric(x int) {
    if x > 0 {
        needsPositive(x)  // want no error
    }
}
```

---

### Task 2.8: Field/Selector Constraint Support

**Context:**
When a function has constraints on struct fields (e.g., `c.User != nil`), those constraints should propagate to call sites that use those fields.

**Current behavior:**
```go
// requires: c != nil
// requires: c.User != nil
func ProcessContainer(c *Container) {
    SendEmail(c.User)  // WARNING: cannot prove u != nil
}

// requires: u != nil
func SendEmail(u *User) {}
```

**Expected behavior:**
```go
// requires: c != nil
// requires: c.User != nil
func ProcessContainer(c *Container) {
    SendEmail(c.User)  // PASS: c.User is constrained by requires
}
```

**Implementation approach:**

1. **Parser changes** (`pkg/parser/expr.go`):
   - Recognize selector expressions in constraint variable position
   - Parse `c.User` as `{Base: "c", Field: "User"}` or as string `"c.User"`

2. **Constraint storage:**
```go
type Constraint struct {
    Variable string  // Now can be "c.User" not just "c"
    // ... existing fields
}
```

3. **Fact tracking:**
   - When function has `// requires: c.User != nil`, store as fact
   - When checking call `SendEmail(c.User)`, match argument against facts

4. **Argument resolution:**
   - In `checkCallSite()`, when argument is `*ast.SelectorExpr`
   - Build the full selector string (e.g., `"c.User"`)
   - Look up in parameter facts

**Scope for initial implementation:**
- Single-level field access: `c.User` ✓
- Nested field access: `c.User.Email` (defer to later)
- Only for parameters with explicit constraints
- Don't track field assignments (e.g., `c.User = x`)

**Files to modify:**
- `pkg/parser/expr.go` - Parse selector expressions in constraints
- `pkg/analyzer/analyzer.go` - Extract selector arguments, match against facts

**Acceptance criteria:**
- [ ] `// requires: c.User != nil` parses correctly
- [ ] `SendEmail(c.User)` passes when `c.User != nil` is constrained
- [ ] Works with pointer fields: `c.Config != nil`
- [ ] Works with value fields accessed by pointer: `c.Data.Buffer != nil`
- [ ] Error message shows field path: "cannot prove c.User != nil"

**Anti-patterns to avoid:**
- Don't try to infer field constraints from struct definitions
- Don't track field assignments initially (complex aliasing issues)
- Don't handle method calls on fields initially (`c.User.String()`)
- Start simple: direct field access in arguments only

**Test cases to add:**
```go
// testdata/src/fieldconstraint/fieldconstraint.go

type User struct {
    Name string
}

type Container struct {
    User *User
    Data []byte
}

// requires: u != nil
func SendEmail(u *User) {}

// requires: c != nil
// requires: c.User != nil
func ProcessContainer(c *Container) {
    SendEmail(c.User)  // want no error - c.User is constrained
}

// requires: c != nil
func ProcessContainerUnconstrained(c *Container) {
    SendEmail(c.User)  // want "cannot prove c.User != nil"
}

// requires: data != nil
func ProcessData(data []byte) {}

// requires: c != nil
// requires: c.Data != nil
func ProcessContainerData(c *Container) {
    ProcessData(c.Data)  // want no error
}
```

---

### Task 2.9: Compound Condition Facts (&&, ||) ✅ DONE

**Context:**
When an if-statement has compound conditions using `&&` or `||`, the individual facts should be extracted and tracked appropriately.

**Current behavior:**
```go
func process(x, y *int) {
    if x != nil && y != nil {
        useNonNil(x)  // WARNING: cannot prove x != nil
        useNonNil(y)  // WARNING: cannot prove y != nil
    }
}
```

**Expected behavior:**
```go
func process(x, y *int) {
    if x != nil && y != nil {
        useNonNil(x)  // PASS: both x != nil and y != nil are known
        useNonNil(y)  // PASS
    }
}
```

**Implementation approach:**

1. **Parse compound conditions:**
   - When condition is `*ast.BinaryExpr` with `&&` or `||` operator
   - Recursively extract facts from left and right operands

2. **AND (`&&`) handling:**
   - Inside the if-body, ALL conditions are true
   - `if A && B { }` → facts: A is true, B is true
   - Both facts apply within the if-body

3. **OR (`||`) handling:**
   - Inside the if-body, AT LEAST ONE condition is true
   - `if A || B { }` → cannot assert either A or B individually
   - However, in the else-branch, NEITHER is true (both A and B are false)
   - `if A || B { } else { }` → in else: !A and !B

4. **Nested compound conditions:**
   - `if (a && b) || c { }` → complex, may defer
   - Start with simple: `A && B` and `A || B` at top level

**Files to modify:**
- `pkg/analyzer/analyzer.go` - Extend `extractConditionFact()` to handle `&&` and `||`

**Acceptance criteria:**
- [ ] `if x != nil && y != nil { use(x); use(y) }` → both pass
- [ ] `if x > 0 && y > 0 { needsPositive(x); needsPositive(y) }` → both pass
- [ ] `if x != nil || y != nil { use(x) }` → still warns (correct)
- [ ] `if x == nil || y == nil { return } use(x); use(y)` → both pass (De Morgan)
- [ ] Mixed: `if x != nil && n > 0 { use(x); needsPositive(n) }` → both pass

**Anti-patterns to avoid:**
- Don't try to handle deeply nested compound conditions initially
- Don't break existing simple condition handling
- Be careful with operator precedence

**Test cases to add:**
```go
// testdata/src/compound/compound.go

// requires: x != nil
func useNonNil(x *int) {}

// requires: n > 0
func needsPositive(n int) {}

func testAndBothNonNil(x, y *int) {
    if x != nil && y != nil {
        useNonNil(x)  // want no error
        useNonNil(y)  // want no error
    }
}

func testAndMixed(x *int, n int) {
    if x != nil && n > 0 {
        useNonNil(x)     // want no error
        needsPositive(n) // want no error
    }
}

func testOrEarlyReturn(x, y *int) {
    if x == nil || y == nil {
        return
    }
    // De Morgan: !(x == nil || y == nil) => x != nil && y != nil
    useNonNil(x)  // want no error
    useNonNil(y)  // want no error
}

func testOrCannotProve(x, y *int) {
    if x != nil || y != nil {
        // At least one is non-nil, but don't know which
        useNonNil(x)  // want "cannot prove"
        useNonNil(y)  // want "cannot prove"
    }
}

func testTripleAnd(a, b, c *int) {
    if a != nil && b != nil && c != nil {
        useNonNil(a)  // want no error
        useNonNil(b)  // want no error
        useNonNil(c)  // want no error
    }
}
```

---

### Task 2.10: Boolean Variable Fact Tracking

**Context:**
When a boolean variable is assigned from a condition, and then used in an if-statement, the underlying fact should be tracked.

**Current behavior:**
```go
func process(x *int) {
    isValid := x != nil
    if isValid {
        useNonNil(x)  // WARNING: cannot prove x != nil
    }
}
```

**Expected behavior:**
```go
func process(x *int) {
    isValid := x != nil
    if isValid {
        useNonNil(x)  // PASS: isValid means x != nil
    }
}
```

**Implementation approach:**

1. **Track boolean assignments:**
   - When `boolVar := condition` is encountered
   - Parse the condition and store: `boolVar → {variable: "x", op: "!=", value: "nil"}`

2. **Resolve boolean conditions:**
   - When `if boolVar { }` is encountered
   - Look up what `boolVar` represents
   - Apply the underlying fact

3. **Handle negation:**
   - `if !isValid { }` → apply negated fact
   - `isInvalid := x == nil; if !isInvalid { }` → x != nil

4. **Scope and reassignment:**
   - Track position of boolean assignment
   - If boolean is reassigned, invalidate previous fact
   - Only apply fact if boolean hasn't been modified

**Files to modify:**
- `pkg/analyzer/analyzer.go` - Track boolean variable assignments
- New map: `booleanFacts map[string]conditionFact`

**Acceptance criteria:**
- [ ] `ok := x != nil; if ok { use(x) }` → passes
- [ ] `ok := x > 0; if ok { needsPositive(x) }` → passes
- [ ] `ok := x != nil; if !ok { return }; use(x)` → passes
- [ ] `ok := true; if ok { use(x) }` → still warns (ok doesn't encode x's state)
- [ ] Reassignment invalidates: `ok := x != nil; ok = false; if ok { use(x) }` → warns

**Anti-patterns to avoid:**
- Don't track complex boolean expressions (`ok := x != nil && y > 0`)
- Don't track boolean fields (`s.isValid`)
- Don't track booleans passed as parameters
- Start simple: local variable, direct condition assignment

**Test cases to add:**
```go
// testdata/src/boolfact/boolfact.go

// requires: x != nil
func useNonNil(x *int) {}

// requires: n > 0
func needsPositive(n int) {}

func testBooleanNilCheck(x *int) {
    isNonNil := x != nil
    if isNonNil {
        useNonNil(x)  // want no error
    }
}

func testBooleanNumericCheck(n int) {
    isPositive := n > 0
    if isPositive {
        needsPositive(n)  // want no error
    }
}

func testBooleanNegation(x *int) {
    isNil := x == nil
    if !isNil {
        useNonNil(x)  // want no error
    }
}

func testBooleanEarlyReturn(x *int) {
    isNil := x == nil
    if isNil {
        return
    }
    useNonNil(x)  // want no error
}

func testBooleanReassignment(x *int) {
    ok := x != nil
    ok = false  // Reassigned - invalidates fact
    if ok {
        useNonNil(x)  // want "cannot prove" - ok no longer means x != nil
    }
}

func testBooleanUnrelated(x *int) {
    ok := true  // Not a condition about x
    if ok {
        useNonNil(x)  // want "cannot prove"
    }
}

func testBooleanFromCall(x *int) {
    ok := someCheck()  // Can't track through function calls
    if ok {
        useNonNil(x)  // want "cannot prove"
    }
}

func someCheck() bool { return true }
```

---

## Priority 3 Tasks (Advanced)

### Task 3.1: Standard Library Knowledge ✅ DONE

**Context:**
Common stdlib functions have known behaviors that could be built-in.

**Examples:**
| Function | Guarantee |
|----------|-----------|
| `os.ReadFile` | Returns `([]byte, error)` - bytes non-nil when err == nil |
| `json.Marshal` | Returns `([]byte, error)` |
| `strings.Split` | Always returns non-nil slice |
| `fmt.Sprintf` | Always returns non-empty string (unless format is "") |

**Implementation:**
Created `pkg/stdlib/facts.go` with built-in knowledge for 25+ stdlib functions:
- `os.ReadFile`, `os.ReadDir`, `os.Open`, `os.Create`, `os.Stat`
- `strings.Split`, `strings.Fields`, `strings.Join`, `strings.Replace`
- `fmt.Sprintf`, `fmt.Sprint`, `fmt.Sprintln`, `fmt.Errorf`
- `encoding/json.Marshal`, `encoding/json.Unmarshal`
- `bytes.Split`, `bytes.Buffer.Bytes`, `bytes.Buffer.String`
- `regexp.MustCompile`, `regexp.Compile`
- `strconv.Itoa`, `strconv.Atoi`, `strconv.ParseInt`
- `filepath.Join`, `filepath.Dir`, `filepath.Base`

Features:
- Conditional return facts (e.g., `data != nil when err == nil`)
- Unconditional return facts (e.g., `strings.Split` always returns non-nil)
- Query by full path (`os.ReadFile`) or parts (`os`, `ReadFile`)
- Integrated into analyzer for automatic constraint propagation

---

### Task 3.2: Ensures (Post-conditions)

**Context:**
Post-conditions describe what's true after a function returns successfully.

**Syntax proposal:**
```go
// ensures: len(c.Facts) > old(len(c.Facts))
func (c *Context) AddFact(f Fact) {
    c.Facts = append(c.Facts, f)
}
```

**This is a v3+ feature requiring significant infrastructure.**

---

### Task 3.3: Cross-Package Constraints

**Context:**
Currently constraints only work within a package. Cross-package would require:
1. Serializing constraints to a file (JSON, protobuf)
2. Loading constraints when importing a package
3. Checking calls across package boundaries

**This is a v3+ feature.**

---

## Priority 4 Tasks (Developer Experience)

### Task 4.1: Bulk Ignore Directives

**Context:**
Sometimes you want to ignore a whole file or section.

**Proposed syntax:**
```go
// gobound:ignore-file          - ignore all diagnostics in this file
// gobound:ignore-next N        - ignore diagnostics on next N lines
// gobound:ignore-block start   - start ignoring
// gobound:ignore-block end     - stop ignoring
```

**Files to modify:**
- `pkg/parser/directives.go` - Parse new directive types
- `cmd/gobound/check.go` - Apply them

**Acceptance criteria:**
- [ ] `// gobound:ignore-file` at top ignores all
- [ ] `// gobound:ignore-next 3` ignores lines +1, +2, +3
- [ ] Block directives work for arbitrary sections

---

### Task 4.2: Better Error Messages with Call Chain ✅ DONE

**Context:**
When a constraint is violated through multiple calls, show the chain.

**Current:**
```
caller.go:5: error: constraint violated: x > 0
```

**Proposed:**
```
caller.go:5: error: constraint violated: x > 0
  in call to: Process(value)
  which requires: x > 0 (defined at api.go:10)
  argument 'value' has value: -1
```

**Files to modify:**
- `pkg/solver/calls.go` - Collect more context
- `pkg/report/text.go` - Format enhanced messages

---

### Task 4.3: Auto-Fix Suggestions ✅ DONE

**Context:**
When gobound detects a warning, suggest a fix.

**Example output:**
```
caller.go:5: warning: cannot prove constraint: x > 0
  suggestion: add '// assumes: x > 0' on line 4 if you've validated x
```

**Implementation:**
Add a `Suggestion` field to `Diagnostic` and populate it with actionable advice.

---

### Task 4.4: IDE Integration (via go/analysis) ✅ DONE

**Context:**
Real-time constraint checking in editors.

**Implementation:**
Instead of a custom LSP server, IDE integration is achieved through the standard `go/analysis` framework:
- `go vet -vettool=$(which gobound) ./...`
- Works with gopls, VS Code, GoLand, Neovim, Emacs
- See `docs/ide-integration.md` for complete setup guide

---

## Implementation Order

**Recommended sequence:**

1. **v1.1 (Quick Wins):** (partial)
   - ~~Task 1.1: Non-nil expressions (biggest impact)~~ ✅
   - ~~Task 1.5: String literals~~ ✅
   - Task 4.1: Bulk ignore

2. **v1.2 (Return Propagation):** ✅ COMPLETE
   - ~~Task 1.2: Return constraint propagation~~ ✅
   - Task 1.3: Conditional returns

3. **v2.0 (Assignment Tracking):** ✅ COMPLETE
   - ~~Task 2.1: Assignment tracking~~ ✅
   - ~~Task 1.4: Error-path awareness~~ ✅

4. **v2.1 (Methods & Length):** ✅ COMPLETE
   - ~~Task 2.2: Method receivers~~ ✅
   - ~~Task 2.3: len() constraints~~ ✅

5. **v2.2 (Developer Experience):** ✅ COMPLETE
   - ~~Task 4.2: Better error messages~~ ✅
   - ~~Task 4.3: Auto-fix suggestions~~ ✅

6. **v2.3 (IDE Integration):** ✅ COMPLETE
   - ~~Task 4.4: IDE integration via go/analysis~~ ✅

7. **v3.0 (Advanced):**
   - ~~Task 3.1: Stdlib knowledge~~ ✅
   - Task 3.2: Ensures
   - Task 3.3: Cross-package

8. **v4.0 (Full Dataflow):**
   - Task 5.1: CFG construction
   - Task 5.2: SSA-based tracking
   - Task 5.3: Inter-procedural analysis
   - Task 5.4: Loop invariants

---

## Priority 5 Tasks (Full Dataflow Analysis)

### Task 5.1: Control Flow Graph (CFG) Construction

**Context:**
To accurately track facts through complex control flow (loops, switches, gotos), we need a proper CFG representation.

**Current limitation:**
```go
func example(x *int) {
    for i := 0; i < 10; i++ {
        if x != nil {
            break
        }
    }
    useNonNil(x)  // Cannot reason about this
}
```

**Expected behavior:**
With CFG, we can analyze all paths to `useNonNil(x)` and determine if `x != nil` is guaranteed.

**Implementation approach:**

1. **Use `golang.org/x/tools/go/cfg` package:**
```go
import "golang.org/x/tools/go/cfg"

func buildCFG(fn *ast.FuncDecl, fset *token.FileSet) *cfg.CFG {
    return cfg.New(fn.Body, mayReturn)
}
```

2. **CFG provides:**
   - Basic blocks (sequences of statements with single entry/exit)
   - Successor/predecessor relationships
   - Dominator analysis (which blocks must execute before others)

3. **Integration with analyzer:**
   - Build CFG for each function being analyzed
   - Track facts per basic block
   - Merge facts at join points (where control flow merges)

**Files to modify:**
- `pkg/analyzer/cfg.go` (NEW) - CFG construction and utilities
- `pkg/analyzer/analyzer.go` - Use CFG for fact tracking

**Acceptance criteria:**
- [ ] CFG construction works for all function bodies
- [ ] Basic blocks correctly identified
- [ ] Successor/predecessor relationships correct
- [ ] Handles: if/else, for, switch, select, defer, go
- [ ] Performance: CFG construction < 10ms per function

**Dependencies:**
- `golang.org/x/tools/go/cfg`

**Test cases to add:**
```go
// testdata/src/cfg/cfg.go

func testLoopBreak(x *int) {
    for {
        if x != nil {
            break
        }
        x = getPtr()
    }
    useNonNil(x)  // After break, x != nil
}

func testSwitch(x int) {
    switch {
    case x > 0:
        needsPositive(x)  // want no error
    case x < 0:
        needsNegative(x)  // want no error
    }
}
```

---

### Task 5.2: SSA-Based Fact Tracking

**Context:**
Static Single Assignment (SSA) form gives each variable assignment a unique name, making dataflow analysis precise.

**Current limitation:**
```go
func example(x int) {
    if condition {
        x = 5
    } else {
        x = 10
    }
    // Which value does x have? Need SSA to track both paths
    needsPositive(x)  // x is either 5 or 10, both > 0
}
```

**Expected behavior:**
With SSA, we track:
- `x_1 = 5` (if branch)
- `x_2 = 10` (else branch)
- `x_3 = φ(x_1, x_2)` (merge point)
- Both `x_1 > 0` and `x_2 > 0`, so `x_3 > 0`

**Implementation approach:**

1. **Use `golang.org/x/tools/go/ssa` package:**
```go
import "golang.org/x/tools/go/ssa"
import "golang.org/x/tools/go/ssa/ssautil"

func buildSSA(pkg *packages.Package) *ssa.Package {
    prog := ssautil.CreateProgram(pkgs, ssa.SanityCheckFunctions)
    prog.Build()
    return prog.Package(pkg.Types)
}
```

2. **SSA provides:**
   - Unique names for each assignment (x_1, x_2, ...)
   - Phi (φ) nodes at merge points
   - Explicit control flow
   - Type-safe IR

3. **Fact tracking with SSA:**
   - Each SSA value gets its own fact set
   - φ nodes merge facts (intersection for must-hold, union for may-hold)
   - No aliasing concerns for local variables

**Files to modify:**
- `pkg/analyzer/ssa.go` (NEW) - SSA construction and utilities
- `pkg/analyzer/facts.go` (NEW) - Fact lattice and merge operations
- `pkg/analyzer/analyzer.go` - Use SSA for analysis

**Acceptance criteria:**
- [ ] SSA construction works for all packages
- [ ] Phi nodes correctly placed at merge points
- [ ] Facts correctly merged at phi nodes
- [ ] Handles: assignments, calls, returns, panics
- [ ] Performance: SSA construction < 100ms per package

**Dependencies:**
- `golang.org/x/tools/go/ssa`
- `golang.org/x/tools/go/ssa/ssautil`
- Task 5.1 (CFG) recommended but not required

**Test cases to add:**
```go
// testdata/src/ssa/ssa.go

func testPhiMerge(cond bool) {
    var x int
    if cond {
        x = 5
    } else {
        x = 10
    }
    needsPositive(x)  // want no error - both branches positive
}

func testPhiMergeNegative(cond bool) {
    var x int
    if cond {
        x = 5
    } else {
        x = -1
    }
    needsPositive(x)  // want "cannot prove" - one branch negative
}
```

---

### Task 5.3: Inter-Procedural Analysis

**Context:**
Analyze constraints across function boundaries - what a caller knows should inform callee analysis, and vice versa.

**Current limitation:**
```go
func helper(x *int) *int {
    return x  // Returns same pointer
}

func caller() {
    p := &value
    q := helper(p)
    useNonNil(q)  // WARNING: cannot prove q != nil
}
```

**Expected behavior:**
```go
func caller() {
    p := &value      // p != nil (address-of)
    q := helper(p)   // q != nil (helper returns its input)
    useNonNil(q)     // PASS
}
```

**Implementation approach:**

1. **Build call graph:**
```go
import "golang.org/x/tools/go/callgraph"
import "golang.org/x/tools/go/callgraph/cha"

func buildCallGraph(prog *ssa.Program) *callgraph.Graph {
    return cha.CallGraph(prog)
}
```

2. **Analysis phases:**
   - **Phase 1: Summary generation** - For each function, compute what constraints on inputs lead to what constraints on outputs
   - **Phase 2: Propagation** - Use summaries to propagate facts at call sites

3. **Function summaries:**
```go
type FuncSummary struct {
    // If input[i] satisfies constraint C, then output[j] satisfies constraint D
    InputToOutput map[int]map[Constraint][]OutputFact
    // Unconditional output constraints
    Returns []Constraint
}
```

**Files to modify:**
- `pkg/analyzer/callgraph.go` (NEW) - Call graph construction
- `pkg/analyzer/summary.go` (NEW) - Function summary computation
- `pkg/analyzer/interprocedural.go` (NEW) - Cross-function analysis
- `pkg/analyzer/analyzer.go` - Integrate inter-procedural results

**Acceptance criteria:**
- [ ] Call graph correctly built
- [ ] Function summaries computed for all functions
- [ ] Input-to-output relationships tracked
- [ ] Recursive functions handled (fixed-point iteration)
- [ ] Self-dogfooding warnings reduced by ~60

**Dependencies:**
- `golang.org/x/tools/go/callgraph`
- Task 5.2 (SSA) required

**Test cases to add:**
```go
// testdata/src/interprocedural/interprocedural.go

func identity(x *int) *int {
    return x
}

func testIdentity() {
    p := new(int)
    q := identity(p)
    useNonNil(q)  // want no error - identity preserves non-nil
}

func conditional(x *int, flag bool) *int {
    if flag {
        return x
    }
    return nil
}

func testConditional() {
    p := new(int)
    q := conditional(p, true)
    useNonNil(q)  // want "cannot prove" - conditional may return nil
}
```

---

### Task 5.4: Loop Invariant Detection

**Context:**
Detect facts that hold throughout a loop (invariants) and after loop termination.

**Current limitation:**
```go
func processAll(items []*Item) {
    for _, item := range items {
        if item == nil {
            continue
        }
        process(item)  // WARNING: cannot prove item != nil
    }
}
```

**Expected behavior:**
```go
func processAll(items []*Item) {
    for _, item := range items {
        if item == nil {
            continue  // Skip nil items
        }
        process(item)  // PASS: after nil check, item != nil
    }
}
```

**Implementation approach:**

1. **Identify loop structure from CFG:**
   - Find back edges (edges to earlier blocks)
   - Compute loop headers and bodies
   - Identify loop exits

2. **Compute loop invariants:**
   - Facts that hold at loop entry
   - Facts established by guards before continue/break
   - Facts that hold at all loop exits

3. **Widening for termination:**
   - For numeric constraints, use widening to ensure analysis terminates
   - Example: if `x` increases each iteration, widen to `x > initial_value`

**Files to modify:**
- `pkg/analyzer/loops.go` (NEW) - Loop detection and invariant computation
- `pkg/analyzer/widening.go` (NEW) - Widening operators for numeric domains
- `pkg/analyzer/analyzer.go` - Integrate loop analysis

**Acceptance criteria:**
- [ ] Loops correctly identified in CFG
- [ ] Loop invariants computed
- [ ] Analysis terminates on all inputs (widening works)
- [ ] Common patterns detected: nil-check-continue, bound-check-break
- [ ] Self-dogfooding warnings reduced by ~10

**Dependencies:**
- Task 5.1 (CFG) required
- Task 5.2 (SSA) recommended

**Test cases to add:**
```go
// testdata/src/loops/loops.go

// requires: x != nil
func useNonNil(x *int) {}

func testRangeWithNilCheck(items []*int) {
    for _, item := range items {
        if item == nil {
            continue
        }
        useNonNil(item)  // want no error
    }
}

func testForWithBreak(items []*int) {
    var found *int
    for _, item := range items {
        if item != nil {
            found = item
            break
        }
    }
    if found != nil {
        useNonNil(found)  // want no error
    }
}

// requires: x > 0
func needsPositive(x int) {}

func testCountingLoop(n int) {
    for i := 1; i <= n; i++ {
        needsPositive(i)  // want no error - i starts at 1
    }
}
```

---

## Testing Strategy

For each task:

1. **Add test cases first** (TDD)
2. **Test in isolation** before integration
3. **Run self-dogfooding** after each task to measure improvement
4. **Track warning count** - should decrease with each task

**Baseline metrics:**
- v1.0: 81 warnings on self-check
- Target v1.1: ~40 warnings (after Task 1.1)
- Target v1.2: ~15 warnings (after Tasks 1.2, 1.3)
- Target v2.0: ~5 warnings (after Tasks 2.1, 1.4)

---

## Code Style Guidelines

When implementing tasks:

1. **Don't break existing tests** - run `go test ./...` frequently
2. **Keep changes focused** - one task per PR
3. **Add tests first** - write failing test, then implement
4. **Document new features** - update README and code comments
5. **Run self-dogfooding** - `go run ./cmd/gobound check ./pkg/... ./cmd/...`
6. **Measure improvement** - track warning count before/after

---

## Files Reference

**Parser:**
- `pkg/parser/parser.go` - Main entry point
- `pkg/parser/extract.go` - Extracts constraints from AST
- `pkg/parser/expr.go` - Parses constraint expressions
- `pkg/parser/directives.go` - Parses gobound: directives

**Analyzer (Primary Implementation):**
- `pkg/analyzer/analyzer.go` - go/analysis-based constraint verification
  - Assignment tracking
  - Return constraint propagation
  - Error-path awareness
  - Conditional returns
  - Compound constraints (&&, ||)
  - Non-nil expression recognition
  - Uses `pass.TypesInfo` for constant evaluation

**Report:**
- `pkg/report/text.go` - Human-readable output
- `pkg/report/json.go` - JSON output

**CLI:**
- `cmd/gobound/main.go` - Entry point (uses singlechecker.Main)
