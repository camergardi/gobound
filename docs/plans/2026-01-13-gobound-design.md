# gobound - Constraint Annotations for Go

**Date:** 2026-01-13
**Status:** Design Complete

## Overview

`gobound` is a static analysis tool that adds constraint annotations to Go code via comments. It enables developers to express and verify assumptions that Go's type system cannot capture—such as non-nil guarantees, numeric ranges, and string properties—without runtime overhead.

## Philosophy

- **Additive, not duplicative** - Extends Go's type system without reimplementing it
- **Gradual adoption** - Add constraints to hot paths first; unconstrained code works fine
- **Documentation that verifies** - Comments become machine-checkable contracts

## What It Is

- A static analysis tool parsing constraint annotations in Go comments
- A constraint solver verifying constraints hold across function boundaries
- A CLI tool integrating into development workflows

## What It Is NOT

- A runtime validator (no generated code, no panics)
- A replacement for Go's type system
- A full theorem prover (practical verification, not academic completeness)

---

## Syntax

### Keywords

| Keyword | Location | Meaning |
|---------|----------|---------|
| `requires` | Before function | Precondition - caller must satisfy |
| `returns` | Before function | Postcondition - function guarantees |
| `assumes` | Inside function | Assertion about current state |

### Examples

**Function contracts:**
```go
// requires: x > 0
// requires: name != ""
// returns: result >= 0
func process(x int, name string) int {
    // ...
}
```

**Multiple constraints:**
```go
// requires: min >= 0
// requires: max > min
// requires: len(items) > 0
// returns: result >= min && result <= max
func clamp(val, min, max int, items []int) int {
    // ...
}
```

**Inline assertions:**
```go
func load() *Config {
    cfg := externalLib.Parse()
    // assumes: cfg != nil
    return cfg
}
```

### v1 Constraint Expressions

- Comparisons: `>`, `<`, `>=`, `<=`, `==`, `!=`
- Logical operators: `&&`, `||`
- Nil checks: `!= nil`, `== nil`
- Length: `len(s) > 0`, `len(arr) >= n`

---

## Verification Levels

| Situation | Level |
|-----------|-------|
| Proven violation | **Error** - constraint provably fails |
| Uncertain | **Warning** - cannot prove either way |
| Proven satisfied | **Pass** - silent |

### Nil Tracking

- `nil` is tracked only for pointers and interfaces
- Zero values (`""`, `0`, `false`) are separate, expressed via comparisons

---

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         CLI Layer                           │
│                    (gobound check ./...)                    │
└─────────────────────────────┬───────────────────────────────┘
                              │
┌─────────────────────────────▼───────────────────────────────┐
│                      Analysis Engine                         │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │   Parser    │  │  Constraint │  │     Reporter        │  │
│  │ (go/ast +   │─▶│   Solver    │─▶│  (errors/warnings)  │  │
│  │  comments)  │  │             │  │                     │  │
│  └─────────────┘  └─────────────┘  └─────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Components

1. **Parser** (`pkg/parser/`)
   - Uses `go/parser` to get AST + comments
   - Uses `go/types` for type information
   - Extracts constraint annotations, associates with declarations
   - Outputs: `ConstraintSet` per file

2. **Constraint Solver** (`pkg/solver/`)
   - Takes `ConstraintSet` + call graph
   - For each function call: does caller's context satisfy callee's `requires`?
   - For each return: does function body satisfy `returns`?
   - Outputs: `[]Diagnostic` (errors, warnings)

3. **Reporter** (`pkg/report/`)
   - Formats diagnostics for CLI (text, JSON) and LSP
   - Respects warn-level configuration

4. **CLI** (`cmd/gobound/`)
   - Thin wrapper: parse flags, invoke engine, output results
   - Exit codes: 0 (pass), 1 (warnings), 2 (errors)

---

## Configuration

### CLI Flags

```bash
gobound check ./...                     # default warn-level
gobound check --warn-level=error ./...  # treat warnings as errors
gobound check --warn-level=off ./...    # errors only
gobound check --output=json ./...       # machine-readable output
```

### Project Configuration (`.gobound.yaml`)

```yaml
warn-level: warn  # error | warn | off

exclude:
  - vendor/
  - "*_test.go"
  - "generated/*.go"
```

### Per-file Override

```go
// gobound:warn-level error
package critical
```

### Per-constraint Suppression

```go
// requires: cfg != nil
// gobound:ignore uncertain
func process(cfg *Config) {}
```

### Output Formats

**Text (default):**
```
main.go:15:5: error: constraint violated: x > 0 (got literal -1)
main.go:23:9: warning: cannot prove: ptr != nil
```

**JSON:**
```json
{"file":"main.go","line":15,"col":5,"level":"error","message":"..."}
```

---

## Solver Design (v1)

### Constraint Representation

```go
type Constraint struct {
    Expr     string
    Variable string
    Operator Operator       // GT, LT, EQ, NEQ, GTE, LTE
    Value    ConstraintVal  // literal, variable ref, len() call
    Logic    LogicOp        // AND, OR
    Children []Constraint   // compound expressions
}
```

### What v1 Can Prove

- Literal values against constraints
- Variables with known constraints (from `requires` or `assumes`)
- Nil checks on explicitly annotated pointers

### Examples

```go
// requires: x > 0
func process(x int) {}

func main() {
    process(5)      // ✓ PASS: literal 5 > 0
    process(-1)     // ✗ ERROR: literal -1 > 0 is false
    process(val)    // ⚠ WARN: can't prove val > 0
}
```

---

## Phased Roadmap

### Phase 1 - Foundation (MVP)
- [ ] Comment parser: `requires`, `returns`, `assumes`
- [ ] Basic constraints: comparisons, `&&`/`||`, `!= nil`, `len()`
- [ ] Solver: literal matching, explicit constraint propagation
- [ ] CLI: `gobound check`, warn-levels, text/JSON output
- [ ] Configuration: `.gobound.yaml`, per-file overrides

### Phase 2 - IDE Integration
- [ ] LSP server implementation
- [ ] Real-time diagnostics on save
- [ ] Hover info showing active constraints
- [ ] Diagnostic severity mapping

### Phase 3 - Control Flow
- [ ] If-statement narrowing
- [ ] Else-branch inverse constraints
- [ ] Switch statement support
- [ ] Early return analysis

### Phase 4 - Expression & Struct Tracking
- [ ] Derived constraints (`y := x + 1` → `y > 1`)
- [ ] Struct field constraints
- [ ] String patterns: `contains()`, `startsWith()`
- [ ] Basic arithmetic reasoning

### Phase 5 - Full Dataflow & Advanced
- [ ] Assignment tracking, return value propagation
- [ ] Cross-function analysis
- [ ] Set membership: `x in (1, 2, 3)`
- [ ] Named/reusable constraints

---

## Implementation Notes

- Built using `go/ast`, `go/parser`, `go/types`
- Analysis engine separated from CLI for LSP reuse
- Designed for gradual adoption in existing codebases
