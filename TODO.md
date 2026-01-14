# gobound - Implementation TODO

> **For LLM Agents:** This document tracks all implementation work for `gobound`, a constraint annotation system for Go. Each task includes context, acceptance criteria, and examples. Read the full task before implementing.

---

## Before You Start

1. **Read `AGENTS.md`** - Coordination rules and your assignment
2. **Read `docs/plans/2026-01-13-gobound-design.md`** - Full system design
3. **Claim your task** - Mark `[→]` before starting ANY work
4. **Check dependencies** - Don't work on blocked tasks

---

## Document Conventions

### Task Status (update these as you work)
- `[ ]` = Not started
- `[→]` = In progress (YOU MUST SET THIS BEFORE STARTING)
- `[x]` = Complete (only after ALL acceptance criteria met)
- `[!]` = Blocked (add note to BLOCKERS.md)
- `[~]` = Skipped (add note why)

### Task Tags
- `[R]` = Research required before implementation
- `[D]` = Has dependencies (see "Depends on" field)
- `[B]` = Blocking other tasks

### Agent Assignments
- `👤A` = Agent A (Parser, Types, Setup)
- `👤B` = Agent B (Solver)
- `👤C` = Agent C (Reporter, CLI, Config)

**File path format:** `pkg/parser/parser.go` means create/edit this file relative to repo root.

**Anti-scope blocks:** Items marked "DO NOT" are explicit boundaries. Do not implement these even if they seem helpful.

---

## Parallelization Overview

```
Phase 1 can run with 3 agents after initial setup:

Agent A: [1.1.1]→[1.1.2]→[1.2.*] (parser)
              ↓
Agent B:   [wait]→[1.3.1 R]→→→[1.3.*] (solver) ← needs 1.2.4 for full tests
                                    ↓
Agent C:                      [wait]→[1.4-1.7.*] (reporter, CLI, config)

Key sync points:
• 1.1.2 unblocks Agent B research
• 1.2.4 unblocks Agent B integration
• 1.3.6 unblocks Agent C
```

---

## Project Context (Read First)

**What is gobound?**
A static analysis CLI tool that parses constraint annotations in Go comments and verifies they hold at function boundaries. It does NOT generate runtime code or modify Go source.

**Core keywords:**
- `requires` - Precondition on function parameters (caller's responsibility)
- `returns` - Postcondition on function return (function's guarantee)
- `assumes` - Inline assertion about current state

**Example usage:**
```go
// requires: x > 0
// requires: name != ""
// returns: result >= 0
func process(x int, name string) int {
    cfg := loadConfig()
    // assumes: cfg != nil
    return cfg.Calculate(x)
}
```

**Verification levels:**
- **Error** = Constraint provably violated (e.g., `process(-1)`)
- **Warning** = Cannot prove constraint holds (e.g., `process(unknownVar)`)
- **Pass** = Constraint provably satisfied (e.g., `process(5)`)

---

# Phase 1: Foundation (MVP)

> **Goal:** Working CLI that parses constraints and catches obvious violations (literals, explicit annotations). This phase proves the concept works.

---

## 1.1 Project Setup

### 1.1.1 Initialize Go Module [B] 👤A

**Status:** [x]

**Context:** Set up the Go module structure. All other tasks depend on this.

**File paths:**
- `go.mod`
- `go.sum`
- `cmd/gobound/main.go`
- `pkg/parser/parser.go`
- `pkg/solver/solver.go`
- `pkg/report/report.go`

**Acceptance criteria:**
- [ ] `go.mod` exists with module name `github.com/USER/gobound` (replace USER)
- [ ] Running `go build ./...` succeeds with no errors
- [ ] Directory structure matches architecture:
  ```
  gobound/
  ├── cmd/gobound/main.go      # CLI entrypoint
  ├── pkg/
  │   ├── parser/parser.go     # Comment + AST parsing
  │   ├── solver/solver.go     # Constraint verification
  │   └── report/report.go     # Output formatting
  ├── docs/plans/              # Design docs (exists)
  ├── go.mod
  └── go.sum
  ```

**DO NOT:**
- Add external dependencies yet (use only stdlib)
- Create test files yet (separate task)
- Add configuration loading yet

**Depends on:** Nothing

---

### 1.1.2 Create Stub Files with Interfaces [B] 👤A

**Status:** [x]

**Context:** Define the public interfaces before implementation so components can be developed independently.

**File paths:**
- `pkg/parser/parser.go`
- `pkg/solver/solver.go`
- `pkg/report/report.go`
- `pkg/types/types.go`

**Acceptance criteria:**
- [ ] `pkg/types/types.go` defines shared types:
  ```go
  package types

  type Constraint struct {
      Raw      string   // Original comment text: "x > 0"
      Variable string   // Variable name: "x"
      Operator string   // Operator: ">", "<", ">=", "<=", "==", "!="
      Value    string   // Compared value: "0", "nil", "len(s)"
      Kind     string   // "requires", "returns", "assumes"
      File     string   // Source file path
      Line     int      // Line number in source
      Column   int      // Column number
  }

  type Diagnostic struct {
      Level    string   // "error", "warning"
      Message  string   // Human-readable message
      File     string
      Line     int
      Column   int
      Constraint Constraint // The constraint that caused this
  }

  type ConstraintSet struct {
      File        string
      Package     string
      Constraints []Constraint
  }
  ```

- [ ] `pkg/parser/parser.go` defines:
  ```go
  package parser

  import "github.com/USER/gobound/pkg/types"

  // Parse extracts constraints from a Go source file.
  // Returns ConstraintSet and any parse errors.
  func Parse(filename string, src []byte) (*types.ConstraintSet, error)
  ```

- [ ] `pkg/solver/solver.go` defines:
  ```go
  package solver

  import "github.com/USER/gobound/pkg/types"

  // Check verifies constraints in the given files.
  // Returns diagnostics (errors and warnings).
  func Check(sets []*types.ConstraintSet) []types.Diagnostic
  ```

- [ ] `pkg/report/report.go` defines:
  ```go
  package report

  import "github.com/USER/gobound/pkg/types"

  // FormatText formats diagnostics as human-readable text.
  func FormatText(diagnostics []types.Diagnostic) string

  // FormatJSON formats diagnostics as JSON.
  func FormatJSON(diagnostics []types.Diagnostic) ([]byte, error)
  ```

- [ ] All files compile: `go build ./...` succeeds

**DO NOT:**
- Implement the functions yet (just return nil/empty)
- Add methods beyond these core interfaces
- Add logging or debug output

**Depends on:** 1.1.1

---

## 1.2 Comment Parser

### 1.2.1 [R] Research: go/ast Comment Association 👤A

**Status:** [x]

**Context:** Before implementing the parser, understand how Go's AST associates comments with declarations.

**Research questions:**
1. How does `go/parser.ParseFile` return comments?
2. What is a `*ast.CommentGroup` and how does it relate to declarations?
3. How do you get the comment immediately preceding a `*ast.FuncDecl`?
4. How do you get comments inside a function body?
5. What parse mode flags are needed? (`parser.ParseComments`?)

**Acceptance criteria:**
- [ ] Document answers in `docs/research/go-ast-comments.md`
- [ ] Include code snippets showing how to:
  - Parse a file with comments
  - Find comments before a function
  - Find comments inside a function body
- [ ] List any edge cases discovered

**Example code to analyze:**
```go
// Package doc comment
package example

// FuncComment before function
// requires: x > 0
func foo(x int) {
    // assumes: x > 0
    bar()
}
```

**DO NOT:**
- Start implementing parser before this research is complete
- Use external packages (stick to `go/ast`, `go/parser`, `go/token`)

**Depends on:** 1.1.1

---

### 1.2.2 Implement Constraint Comment Extraction [B] 👤A

**Status:** [x]

**Context:** Extract lines starting with `// requires:`, `// returns:`, or `// assumes:` from Go source and associate them with their declarations.

**File paths:**
- `pkg/parser/parser.go`
- `pkg/parser/extract.go` (helper functions)

**Input example:**
```go
// requires: x > 0
// requires: name != ""
func process(x int, name string) int {
    // assumes: cfg != nil
    return 0
}
```

**Expected output:**
```go
&types.ConstraintSet{
    File: "example.go",
    Package: "main",
    Constraints: []types.Constraint{
        {Raw: "x > 0", Kind: "requires", Variable: "x", Operator: ">", Value: "0", Line: 1},
        {Raw: "name != \"\"", Kind: "requires", Variable: "name", Operator: "!=", Value: "\"\"", Line: 2},
        {Raw: "cfg != nil", Kind: "assumes", Variable: "cfg", Operator: "!=", Value: "nil", Line: 5},
    },
}
```

**Acceptance criteria:**
- [ ] Parses `// requires:` comments before functions
- [ ] Parses `// returns:` comments before functions
- [ ] Parses `// assumes:` comments inside function bodies
- [ ] Associates constraints with correct line numbers
- [ ] Handles multiple constraints on same function
- [ ] Ignores regular comments (not constraint keywords)
- [ ] Returns useful error for malformed constraint syntax

**Parsing rules:**
- Constraint format: `// keyword: expression`
- Whitespace after `:` is trimmed
- Expression parsing is handled in next task (just extract raw string here)

**DO NOT:**
- Parse the constraint expression yet (just store as `Raw` string)
- Handle compound expressions (`&&`, `||`) yet
- Validate that variables exist in function signature

**Depends on:** 1.2.1

---

### 1.2.3 Implement Constraint Expression Parser [B] 👤A

**Status:** [x]

**Context:** Parse the raw constraint string into structured components (variable, operator, value).

**File paths:**
- `pkg/parser/expr.go`

**Input examples and expected output:**

| Raw String | Variable | Operator | Value |
|------------|----------|----------|-------|
| `x > 0` | `x` | `>` | `0` |
| `name != ""` | `name` | `!=` | `""` |
| `ptr != nil` | `ptr` | `!=` | `nil` |
| `len(s) > 0` | `len(s)` | `>` | `0` |
| `x >= 10` | `x` | `>=` | `10` |

**Acceptance criteria:**
- [ ] Parses simple comparisons: `var OP value`
- [ ] Supports operators: `>`, `<`, `>=`, `<=`, `==`, `!=`
- [ ] Handles string literals with quotes: `name != ""`
- [ ] Handles `nil` as a value
- [ ] Handles `len(var)` as a variable expression
- [ ] Returns clear error for unparseable expressions

**Grammar (informal):**
```
constraint := variable operator value
variable   := identifier | "len(" identifier ")"
operator   := ">" | "<" | ">=" | "<=" | "==" | "!="
value      := number | string_literal | "nil" | identifier
```

**DO NOT:**
- Handle `&&` or `||` yet (next task)
- Handle nested expressions like `len(s) + 1 > x`
- Validate types (that's the solver's job)

**Depends on:** 1.2.2

---

### 1.2.4 Implement Compound Expression Parser [B] 👤A

**Status:** [→]

**Context:** Extend expression parser to handle `&&` (AND) and `||` (OR) operators.

**File paths:**
- `pkg/parser/expr.go`

**Input examples:**
```
x > 0 && x < 100       →  AND of two constraints
x == 1 || x == 2       →  OR of two constraints
x > 0 && y > 0 && z > 0  →  AND of three constraints
```

**Acceptance criteria:**
- [ ] Parses `&&` as logical AND
- [ ] Parses `||` as logical OR
- [ ] Handles chains: `a && b && c`
- [ ] `&&` and `||` cannot be mixed without parentheses (error)
- [ ] Stores compound constraints as tree structure

**Type extension needed:**
```go
type Constraint struct {
    // ... existing fields ...
    Logic    string       // "", "&&", "||"
    Children []Constraint // For compound expressions
}
```

**DO NOT:**
- Handle parentheses for grouping (out of v1 scope)
- Handle mixed `&&` and `||` (require uniform operator)
- Handle negation `!`

**Depends on:** 1.2.3

---

### 1.2.5 Parser Unit Tests 👤A

**Status:** [ ]

**Context:** Comprehensive tests for the parser to ensure correctness.

**File paths:**
- `pkg/parser/parser_test.go`
- `pkg/parser/expr_test.go`
- `pkg/parser/testdata/` (test fixtures)

**Test cases required:**

**Comment extraction:**
- [ ] Single `requires` constraint
- [ ] Multiple `requires` constraints
- [ ] `returns` constraint
- [ ] `assumes` inside function body
- [ ] Mixed constraints on one function
- [ ] Function with no constraints (returns empty)
- [ ] Regular comments ignored
- [ ] Malformed constraint syntax (error case)

**Expression parsing:**
- [ ] Each operator: `>`, `<`, `>=`, `<=`, `==`, `!=`
- [ ] Integer values: `x > 0`, `x > -5`, `x > 100`
- [ ] String values: `s != ""`
- [ ] Nil values: `ptr != nil`
- [ ] `len()` expressions: `len(arr) > 0`
- [ ] Compound `&&`: `x > 0 && x < 100`
- [ ] Compound `||`: `x == 1 || x == 2`
- [ ] Invalid expressions (error cases)

**Acceptance criteria:**
- [ ] All test cases pass: `go test ./pkg/parser/...`
- [ ] Test coverage > 80%
- [ ] Edge cases documented in test comments

**DO NOT:**
- Test solver logic (separate task)
- Test CLI integration (separate task)

**Depends on:** 1.2.4

---

## 1.3 Constraint Solver

### 1.3.1 [R] Research: Representing Known Facts 👤B

**Status:** [ ]

**Context:** The solver needs to track what it knows at each program point. Research how to represent this.

**Research questions:**
1. What data structure represents "known facts" at a program point?
2. How do we represent "x > 0 is known to be true"?
3. How do we check if a constraint is satisfied by known facts?
4. For v1, we only check function calls and returns. What information do we need at those points?

**Acceptance criteria:**
- [ ] Document data structure design in `docs/research/solver-facts.md`
- [ ] Include examples of:
  - Representing `requires: x > 0` as a known fact
  - Checking if literal `5` satisfies `x > 0`
  - Checking if literal `-1` violates `x > 0`
  - Representing "unknown" (can't prove either way)

**Suggested approach:**
```go
type Fact struct {
    Variable string
    Operator string
    Value    interface{}  // int64, string, nil
}

type Context struct {
    Facts []Fact
}

func (c *Context) CanProve(constraint Constraint) (proven bool, violated bool)
// Returns: (true, false) = proven satisfied
// Returns: (false, true) = proven violated
// Returns: (false, false) = unknown
```

**DO NOT:**
- Design for control flow analysis (that's Phase 3)
- Over-engineer for expression tracking

**Depends on:** 1.2.4

---

### 1.3.2 Implement Literal Value Checking [B] 👤B

**Status:** [ ]

**Context:** Check if a literal value (like `5` or `-1`) satisfies or violates a constraint.

**File paths:**
- `pkg/solver/solver.go`
- `pkg/solver/literal.go`

**Input/Output examples:**

| Constraint | Value | Result |
|------------|-------|--------|
| `x > 0` | `5` (literal) | Satisfied |
| `x > 0` | `-1` (literal) | Violated |
| `x > 0` | `val` (unknown) | Unknown |
| `ptr != nil` | `nil` (literal) | Violated |
| `ptr != nil` | `&foo` (literal) | Satisfied |

**Acceptance criteria:**
- [ ] Correctly evaluates integer comparisons against literal ints
- [ ] Correctly evaluates `!= nil` against `nil` literal
- [ ] Correctly evaluates `!= ""` against string literals
- [ ] Returns "unknown" for non-literal values
- [ ] Handles all operators: `>`, `<`, `>=`, `<=`, `==`, `!=`

**DO NOT:**
- Handle variable-to-variable comparisons
- Handle expressions like `x + 1`
- Track constraints through assignments

**Depends on:** 1.3.1

---

### 1.3.3 Implement Function Call Checking [B] 👤B

**Status:** [ ]

**Context:** At each function call site, check if the arguments satisfy the callee's `requires` constraints.

**File paths:**
- `pkg/solver/calls.go`

**Example:**
```go
// requires: x > 0
func process(x int) {}

func main() {
    process(5)    // Check: does 5 satisfy "x > 0"? YES
    process(-1)   // Check: does -1 satisfy "x > 0"? NO → Error
    process(val)  // Check: does val satisfy "x > 0"? UNKNOWN → Warning
}
```

**Acceptance criteria:**
- [ ] Finds all call sites for functions with constraints
- [ ] Maps arguments to parameter names
- [ ] Checks each argument against corresponding `requires`
- [ ] Returns Error diagnostic for proven violations
- [ ] Returns Warning diagnostic for unknown
- [ ] Returns nothing (pass) for proven satisfaction
- [ ] Handles multiple parameters with constraints
- [ ] Handles calls with no constraints (skip silently)

**Information needed from parser:**
- Map of function name → constraints
- For each call: function name, argument expressions

**DO NOT:**
- Check return values (separate task)
- Handle method calls differently from function calls
- Track through intermediate variables

**Depends on:** 1.3.2

---

### 1.3.4 Implement Return Statement Checking 👤B

**Status:** [ ]

**Context:** Check that return statements satisfy the function's `returns` constraints.

**File paths:**
- `pkg/solver/returns.go`

**Example:**
```go
// returns: result > 0
func compute() int {
    return 5    // Check: does 5 satisfy "result > 0"? YES
    return -1   // Check: does -1 satisfy "result > 0"? NO → Error
    return calc() // Check: unknown → Warning
}
```

**Acceptance criteria:**
- [ ] Finds all return statements in functions with `returns` constraints
- [ ] Checks return expression against constraint
- [ ] Handles multiple return values (match by position or name)
- [ ] Error for proven violations
- [ ] Warning for unknown
- [ ] Pass for proven satisfaction

**DO NOT:**
- Track what's returned through variables (e.g., `x := 5; return x`)
- Handle named returns specially (treat same as regular returns)

**Depends on:** 1.3.2

---

### 1.3.5 Implement Assumes Handling 👤B

**Status:** [ ]

**Context:** `assumes` statements inside functions should be treated as facts the solver accepts without proof.

**File paths:**
- `pkg/solver/assumes.go`

**Example:**
```go
// requires: y > 0
func callee(y int) {}

func caller() {
    val := external()
    // assumes: val > 0   ← solver now knows val > 0
    callee(val)           ← should PASS, not warn
}
```

**Acceptance criteria:**
- [ ] `assumes` statements add facts to the solver's context
- [ ] Facts from `assumes` are used when checking subsequent calls
- [ ] Multiple `assumes` accumulate
- [ ] `assumes` only affects code after it (not before)

**Scope clarification:**
In v1, this is simple: if there's an `assumes: X` before a call, and the call requires `X`, it passes. We don't track through control flow or assignments.

**DO NOT:**
- Verify that `assumes` is actually true (it's an assertion)
- Track `assumes` through if-statements
- Handle `assumes` in nested scopes differently

**Depends on:** 1.3.3

---

### 1.3.6 Solver Unit Tests [B] 👤B

**Status:** [ ]

**Context:** Comprehensive tests for the solver.

**File paths:**
- `pkg/solver/solver_test.go`
- `pkg/solver/testdata/` (test fixtures)

**Test cases required:**

**Literal checking:**
- [ ] `x > 0` with positive literal → pass
- [ ] `x > 0` with negative literal → error
- [ ] `x > 0` with zero → error
- [ ] `ptr != nil` with nil → error
- [ ] `ptr != nil` with non-nil → pass
- [ ] `s != ""` with empty string → error
- [ ] `s != ""` with non-empty → pass

**Function call checking:**
- [ ] Call with satisfying literal → pass (no diagnostic)
- [ ] Call with violating literal → error diagnostic
- [ ] Call with unknown variable → warning diagnostic
- [ ] Multiple constraints, all satisfied → pass
- [ ] Multiple constraints, one violated → error
- [ ] Function with no constraints → no diagnostics

**Return checking:**
- [ ] Return satisfying literal → pass
- [ ] Return violating literal → error
- [ ] Return unknown expression → warning

**Assumes handling:**
- [ ] assumes before call, constraint matches → pass
- [ ] assumes before call, constraint doesn't match → warning
- [ ] Multiple assumes accumulate

**Acceptance criteria:**
- [ ] All tests pass: `go test ./pkg/solver/...`
- [ ] Test coverage > 80%

**Depends on:** 1.3.5

---

## 1.4 Reporter

### 1.4.1 Implement Text Output Format 👤C

**Status:** [ ]

**Context:** Human-readable output similar to `go vet`.

**File paths:**
- `pkg/report/text.go`

**Output format:**
```
path/to/file.go:15:5: error: constraint violated: x > 0 (argument is literal -1)
path/to/file.go:23:9: warning: cannot prove constraint: ptr != nil
```

**Format specification:**
```
{file}:{line}:{column}: {level}: {message}
```

**Acceptance criteria:**
- [ ] Outputs one line per diagnostic
- [ ] File paths are relative to current directory
- [ ] Errors sorted by file, then line number
- [ ] `error` for violations, `warning` for uncertain
- [ ] Clear message explaining what constraint failed
- [ ] Empty output for no diagnostics (not "0 issues found")

**DO NOT:**
- Add color (can be added later)
- Add summary lines ("Found 3 errors")
- Wrap long lines

**Depends on:** 1.3.6

---

### 1.4.2 Implement JSON Output Format 👤C

**Status:** [ ]

**Context:** Machine-readable output for CI and editor integration.

**File paths:**
- `pkg/report/json.go`

**Output format:**
```json
[
  {
    "file": "path/to/file.go",
    "line": 15,
    "column": 5,
    "level": "error",
    "message": "constraint violated: x > 0 (argument is literal -1)",
    "constraint": {
      "raw": "x > 0",
      "kind": "requires"
    }
  }
]
```

**Acceptance criteria:**
- [ ] Valid JSON array output
- [ ] Empty array `[]` for no diagnostics
- [ ] All diagnostic fields included
- [ ] Constraint details included for tooling

**DO NOT:**
- Pretty-print by default (single line JSON)
- Add metadata like timestamp or version

**Depends on:** 1.3.6

---

### 1.4.3 Reporter Unit Tests 👤C

**Status:** [ ]

**File paths:**
- `pkg/report/report_test.go`

**Test cases:**
- [ ] Single error → correct text format
- [ ] Single warning → correct text format
- [ ] Multiple diagnostics → sorted correctly
- [ ] No diagnostics → empty output (text) or `[]` (JSON)
- [ ] JSON is valid and parseable
- [ ] Special characters in messages escaped (JSON)

**Depends on:** 1.4.2

---

## 1.5 CLI

### 1.5.1 Implement Basic CLI Structure 👤C

**Status:** [ ]

**Context:** The `gobound check` command that ties everything together.

**File paths:**
- `cmd/gobound/main.go`
- `cmd/gobound/check.go`

**Usage:**
```bash
gobound check ./...                     # Check all Go files
gobound check ./pkg/...                 # Check specific package
gobound check file.go                   # Check single file
gobound check --warn-level=error ./...  # Warnings as errors
gobound check --warn-level=off ./...    # Only errors
gobound check --output=json ./...       # JSON output
```

**Exit codes:**
- `0` = No errors or warnings
- `1` = Warnings only (no errors)
- `2` = Errors (with or without warnings)

**Acceptance criteria:**
- [ ] `gobound check` with no args shows help
- [ ] `gobound check ./...` processes all Go files recursively
- [ ] `gobound check file.go` processes single file
- [ ] `--warn-level` flag works (error, warn, off)
- [ ] `--output` flag works (text, json)
- [ ] Correct exit codes
- [ ] Help text explains usage

**Implementation approach:**
```go
func main() {
    // 1. Parse flags
    // 2. Expand file patterns (./...)
    // 3. For each file: parser.Parse()
    // 4. solver.Check(allConstraintSets)
    // 5. Filter by warn-level
    // 6. report.Format()
    // 7. Exit with appropriate code
}
```

**DO NOT:**
- Use external CLI frameworks (just use `flag` package)
- Add subcommands yet (just `check`)
- Add verbose/debug flags yet

**Depends on:** 1.4.3

---

### 1.5.2 Implement File Pattern Expansion 👤C

**Status:** [ ]

**Context:** Handle `./...` patterns like Go tools do.

**File paths:**
- `cmd/gobound/files.go`

**Examples:**
```
./...        → all .go files recursively
./pkg/...    → all .go files in pkg/ recursively
*.go         → all .go files in current dir
file.go      → single file
```

**Acceptance criteria:**
- [ ] `./...` expands to all Go files recursively
- [ ] Respects directory structure
- [ ] Excludes `vendor/` by default
- [ ] Excludes `testdata/` by default
- [ ] Handles explicit file paths

**DO NOT:**
- Implement full glob syntax (just Go-style patterns)
- Handle symlinks specially

**Depends on:** 1.5.1

---

### 1.5.3 CLI Integration Tests 👤C

**Status:** [ ]

**Context:** End-to-end tests of the full CLI.

**File paths:**
- `cmd/gobound/main_test.go`
- `cmd/gobound/testdata/`

**Test cases:**
- [ ] `gobound check` on file with violations → exit 2, error output
- [ ] `gobound check` on file with warnings → exit 1, warning output
- [ ] `gobound check` on clean file → exit 0, no output
- [ ] `--warn-level=error` converts warnings to errors
- [ ] `--warn-level=off` suppresses warnings
- [ ] `--output=json` produces valid JSON
- [ ] `./...` pattern works

**Depends on:** 1.5.2

---

## 1.6 Configuration

### 1.6.1 Implement Config File Loading 👤C

**Status:** [ ]

**Context:** Load project-level configuration from `.gobound.yaml`.

**File paths:**
- `pkg/config/config.go`
- `pkg/config/load.go`

**Config file format:**
```yaml
# .gobound.yaml
warn-level: warn   # error | warn | off
exclude:
  - vendor/
  - "*_test.go"
```

**Acceptance criteria:**
- [ ] Looks for `.gobound.yaml` in current directory and parents
- [ ] Parses `warn-level` setting
- [ ] Parses `exclude` patterns
- [ ] Defaults if no config file found
- [ ] CLI flags override config file

**DO NOT:**
- Support multiple config formats (just YAML)
- Support config in `go.mod` or other files
- Add complex inheritance rules

**Depends on:** 1.5.3

---

### 1.6.2 Implement Per-File Override 👤C

**Status:** [ ]

**Context:** Allow files to override project-level settings.

**File paths:**
- `pkg/parser/directives.go`

**Syntax:**
```go
// gobound:warn-level error
package critical
```

**Acceptance criteria:**
- [ ] Parses `// gobound:` directives
- [ ] `warn-level` directive overrides project setting for that file
- [ ] Directive must be at top of file (before package or in package comment)

**DO NOT:**
- Support per-function directives (out of scope)
- Support arbitrary key-value pairs

**Depends on:** 1.6.1

---

### 1.6.3 Implement Ignore Directive 👤C

**Status:** [ ]

**Context:** Allow suppressing specific diagnostics.

**Syntax:**
```go
// requires: cfg != nil
// gobound:ignore uncertain
func process(cfg *Config) {}
```

**Acceptance criteria:**
- [ ] `// gobound:ignore` suppresses next constraint's warnings
- [ ] `// gobound:ignore uncertain` only suppresses uncertain warnings
- [ ] `// gobound:ignore all` suppresses all diagnostics for that constraint
- [ ] Ignores are counted and reported in summary (optional)

**Depends on:** 1.6.2

---

## 1.7 Documentation & Polish

### 1.7.1 Write README.md 👤C

**Status:** [ ]

**File paths:**
- `README.md`

**Contents:**
- [ ] Project description (what gobound does)
- [ ] Installation instructions
- [ ] Quick start example
- [ ] Constraint syntax reference
- [ ] Configuration options
- [ ] CLI usage

**Depends on:** 1.6.3

---

### 1.7.2 Add Example Project 👤C

**Status:** [ ]

**File paths:**
- `examples/basic/main.go`
- `examples/basic/README.md`

**Contents:**
- [ ] Simple Go file with various constraints
- [ ] Shows errors, warnings, and passes
- [ ] Demonstrates running `gobound check`

**Depends on:** 1.7.1

---

### 1.7.3 Phase 1 Complete Validation 👤C

**Status:** [ ]

**Context:** Verify all Phase 1 requirements are met.

**Validation checklist:**
- [ ] `go build ./...` succeeds
- [ ] `go test ./...` passes with >80% coverage
- [ ] `gobound check ./examples/basic/` produces expected output
- [ ] Error/warning/pass all work correctly
- [ ] Config file loading works
- [ ] Per-file overrides work
- [ ] Ignore directives work
- [ ] README is complete

**Depends on:** 1.7.2

---

# Phase 2: IDE Integration

> **Goal:** LSP server providing real-time feedback in editors. This phase makes the tool practical for daily use.

> **Prerequisites:** Phase 1 must be complete.

---

## 2.1 LSP Foundation

### 2.1.1 [R] Research: LSP Protocol

**Status:** [ ]

**Research questions:**
1. What LSP messages are needed for diagnostics?
2. How do editors trigger diagnostic refresh?
3. What's the minimal LSP implementation for diagnostics?
4. Which Go LSP library to use? (or implement from scratch?)

**Acceptance criteria:**
- [ ] Document in `docs/research/lsp-protocol.md`
- [ ] List required LSP methods
- [ ] Choose implementation approach

**Depends on:** Phase 1 complete

---

### 2.1.2 Implement LSP Server Skeleton

**Status:** [ ]

**File paths:**
- `pkg/lsp/server.go`
- `pkg/lsp/protocol.go`
- `cmd/gobound/lsp.go`

**Acceptance criteria:**
- [ ] `gobound lsp` starts LSP server on stdin/stdout
- [ ] Handles `initialize` and `shutdown` messages
- [ ] Logs to file for debugging

**Depends on:** 2.1.1

---

### 2.1.3 Implement Diagnostic Publishing

**Status:** [ ]

**Acceptance criteria:**
- [ ] Publishes diagnostics on `textDocument/didSave`
- [ ] Publishes diagnostics on `textDocument/didOpen`
- [ ] Clears diagnostics when file is fixed
- [ ] Maps error/warning to LSP severity

**Depends on:** 2.1.2

---

### 2.1.4 Implement Hover Information

**Status:** [ ]

**Context:** Show active constraints when hovering over variables.

**Acceptance criteria:**
- [ ] Hover over parameter shows `requires` constraints
- [ ] Hover over return shows `returns` constraints
- [ ] Hover inside function shows `assumes` in scope

**Depends on:** 2.1.3

---

### 2.1.5 Editor Integration Testing

**Status:** [ ]

**Acceptance criteria:**
- [ ] Test in VS Code with generic LSP client
- [ ] Test in Neovim
- [ ] Document setup instructions for each editor

**Depends on:** 2.1.4

---

# Phase 3: Control Flow

> **Goal:** If-statements and early returns refine constraints within their scope.

> **Prerequisites:** Phase 2 must be complete.

---

## 3.1 If-Statement Analysis

### 3.1.1 [R] Research: Control Flow Graphs in Go

**Status:** [ ]

**Research questions:**
1. How to build a CFG from Go AST?
2. Existing libraries? (`golang.org/x/tools/go/cfg`?)
3. How to track facts through branches?

**Depends on:** Phase 2 complete

---

### 3.1.2 Implement If-Branch Constraint Narrowing

**Status:** [ ]

**Example:**
```go
func process(x int) {
    if x > 0 {
        // Solver knows: x > 0
        needsPositive(x)  // No warning
    } else {
        // Solver knows: x <= 0
    }
}
```

**Depends on:** 3.1.1

---

### 3.1.3 Implement Early Return Analysis

**Status:** [ ]

**Example:**
```go
func process(x int) {
    if x <= 0 {
        return  // early exit
    }
    // Solver knows: x > 0 (because x <= 0 would have returned)
    needsPositive(x)  // No warning
}
```

**Depends on:** 3.1.2

---

### 3.1.4 Implement Switch Statement Support

**Status:** [ ]

**Depends on:** 3.1.3

---

## 3.2 Struct Field Constraints

### 3.2.1 [R] Research: Tracking Struct Fields

**Status:** [ ]

**Depends on:** 3.1.4

---

### 3.2.2 Implement Struct Field Constraint Declarations

**Status:** [ ]

**Example:**
```go
type User struct {
    // requires: ID > 0
    ID int
}
```

**Depends on:** 3.2.1

---

### 3.2.3 Implement Constructor Checking

**Status:** [ ]

**Depends on:** 3.2.2

---

## 3.3 String Patterns

### 3.3.1 Implement contains() Function

**Status:** [ ]

**Example:** `// requires: email contains "@"`

**Depends on:** 3.2.3

---

### 3.3.2 Implement startsWith() / endsWith()

**Status:** [ ]

**Depends on:** 3.3.1

---

# Phase 4: Expression Tracking

> **Goal:** Derive constraints from expressions and track through assignments.

> **Prerequisites:** Phase 3 must be complete.

---

## 4.1 Expression Derivation

### 4.1.1 [R] Research: Constraint Propagation Algorithms

**Status:** [ ]

**Depends on:** Phase 3 complete

---

### 4.1.2 Implement Arithmetic Expression Tracking

**Status:** [ ]

**Example:**
```go
// requires: x > 0
func f(x int) {
    y := x + 1
    // Solver derives: y > 1
}
```

**Depends on:** 4.1.1

---

### 4.1.3 Implement Assignment Tracking

**Status:** [ ]

**Example:**
```go
// requires: x > 0
func f(x int) {
    y := x
    // Solver knows: y > 0
}
```

**Depends on:** 4.1.2

---

## 4.2 Cross-Function Analysis

### 4.2.1 Implement Return Value Propagation

**Status:** [ ]

**Example:**
```go
// returns: result > 0
func getPositive() int { ... }

func main() {
    x := getPositive()
    // Solver knows: x > 0
}
```

**Depends on:** 4.1.3

---

## 4.3 Advanced Constraints

### 4.3.1 Implement Set Membership

**Status:** [ ]

**Example:** `// requires: x in (1, 2, 3)`

**Depends on:** 4.2.1

---

### 4.3.2 Implement Named Constraints

**Status:** [ ]

**Example:**
```yaml
# .gobound.yaml
constraints:
  positive: "> 0"
  percentage: ">= 0 && <= 100"
```
```go
// requires: x is positive
// requires: pct is percentage
```

**Depends on:** 4.3.1

---

# Phase 5: Full Dataflow

> **Goal:** Complete dataflow analysis tracking constraints through all paths.

> **Prerequisites:** Phase 4 must be complete.

---

## 5.1 Advanced Dataflow

### 5.1.1 [R] Research: SSA Form for Go

**Status:** [ ]

**Depends on:** Phase 4 complete

---

### 5.1.2 Implement Full Path Tracking

**Status:** [ ]

**Depends on:** 5.1.1

---

### 5.1.3 Implement Pointer Analysis

**Status:** [ ]

**Depends on:** 5.1.2

---

---

# Appendix A: Type Reference

```go
// pkg/types/types.go

package types

// Constraint represents a single constraint expression.
type Constraint struct {
    Raw      string       // Original text: "x > 0 && x < 100"
    Variable string       // Left side: "x" or "len(s)"
    Operator string       // ">", "<", ">=", "<=", "==", "!="
    Value    string       // Right side: "0", "nil", "\"\""
    Kind     string       // "requires", "returns", "assumes"
    Logic    string       // "", "&&", "||" for compound
    Children []Constraint // Sub-constraints for compound expressions

    // Location
    File   string
    Line   int
    Column int
}

// Diagnostic represents an error or warning from the solver.
type Diagnostic struct {
    Level      string     // "error", "warning"
    Message    string     // Human-readable explanation
    File       string
    Line       int
    Column     int
    Constraint Constraint // The constraint that triggered this
}

// ConstraintSet contains all constraints from a single file.
type ConstraintSet struct {
    File        string
    Package     string
    Constraints []Constraint
}
```

---

# Appendix B: Example Test Cases

## B.1 Parser Test Cases

**File: `pkg/parser/testdata/simple.go`**
```go
package testdata

// requires: x > 0
func positive(x int) {}

// requires: s != ""
// requires: len(s) < 100
func bounded(s string) {}

// returns: result >= 0
func absolute(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

func withAssumes() {
    val := external()
    // assumes: val != nil
    val.Method()
}
```

## B.2 Solver Test Cases

**File: `pkg/solver/testdata/violations.go`**
```go
package testdata

// requires: x > 0
func needsPositive(x int) {}

func testViolations() {
    needsPositive(5)   // PASS
    needsPositive(-1)  // ERROR: -1 does not satisfy x > 0
    needsPositive(0)   // ERROR: 0 does not satisfy x > 0

    unknown := getInt()
    needsPositive(unknown)  // WARNING: cannot prove unknown > 0
}
```

---

# Appendix C: References

- **Design Document:** `docs/plans/2026-01-13-gobound-design.md`
- **Go AST Package:** https://pkg.go.dev/go/ast
- **Go Parser Package:** https://pkg.go.dev/go/parser
- **Go Types Package:** https://pkg.go.dev/go/types
- **LSP Specification:** https://microsoft.github.io/language-server-protocol/
