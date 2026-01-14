# Solver Facts Research

**Date:** 2026-01-14
**Task:** 1.3.1 Research: Representing Known Facts

## Overview

The gobound constraint solver needs to track "known facts" about variables at each program point. This document defines the data structures and algorithms for representing and checking these facts.

## Research Questions & Answers

### 1. What data structure represents "known facts" at a program point?

A **Fact** represents a single known constraint about a variable. A **Context** aggregates all facts known at a given program point.

```go
// Fact represents a single known constraint about a variable.
type Fact struct {
    Variable string      // Variable name: "x", "len(s)"
    Operator string      // Comparison operator: ">", "<", ">=", "<=", "==", "!="
    Value    interface{} // Concrete value: int64, string, or nil
}

// Context represents all facts known at a specific program point.
type Context struct {
    Facts []Fact
}
```

**Design rationale:**
- Using `interface{}` for Value allows handling int64, string, and nil uniformly
- Facts are stored as a slice for simplicity (v1 doesn't need complex indexing)
- The Context is passed through the analysis, accumulating facts from `requires` and `assumes`

### 2. How do we represent "x > 0 is known to be true"?

A fact with:
```go
Fact{Variable: "x", Operator: ">", Value: int64(0)}
```

When a function has `// requires: x > 0`, we add this fact to the context before analyzing the function body.

When we encounter `// assumes: x > 0` inside a function, we add this fact to the context for subsequent analysis.

### 3. How do we check if a constraint is satisfied by known facts?

The core operation is checking a **constraint** against **known facts** or **concrete arguments**.

For v1, we focus on three scenarios:

**A. Checking a literal against a constraint:**
```go
// Does literal 5 satisfy "x > 0"?
// -> Compare: 5 > 0 = true -> SATISFIED

// Does literal -1 satisfy "x > 0"?
// -> Compare: -1 > 0 = false -> VIOLATED
```

**B. Checking an unknown variable against known facts:**
```go
// Does variable "val" satisfy "x > 0"?
// Look for any fact about "val" that implies "val > 0"
// - If we have Fact{Variable: "val", Operator: ">", Value: 0} -> SATISFIED
// - If we have no facts about "val" -> UNKNOWN
```

**C. Compound constraints (&&, ||):**
```go
// For &&: ALL children must be satisfied
// For ||: ANY child must be satisfied
```

### 4. For v1, what information do we need at function calls and returns?

**At function call sites:**
- The callee's `requires` constraints
- The concrete arguments being passed (literals, or variable names)
- The current context (facts from `requires` and `assumes`)

**At return statements:**
- The function's `returns` constraints
- The concrete return expression (literal, or variable name)
- The current context

## Data Structure Design

### Fact Representation

```go
// pkg/solver/fact.go

package solver

// Fact represents a single known constraint about a variable.
type Fact struct {
    Variable string      // Variable name: "x", "len(s)", "ptr"
    Operator string      // ">", "<", ">=", "<=", "==", "!="
    Value    interface{} // int64, string, or nil
}

// Context holds all known facts at a program point.
type Context struct {
    Facts []Fact
}

// NewContext creates an empty context.
func NewContext() *Context {
    return &Context{Facts: make([]Fact, 0)}
}

// AddFact adds a known fact to the context.
func (c *Context) AddFact(f Fact) {
    c.Facts = append(c.Facts, f)
}

// Clone creates a copy of the context (for branching analysis).
func (c *Context) Clone() *Context {
    newFacts := make([]Fact, len(c.Facts))
    copy(newFacts, c.Facts)
    return &Context{Facts: newFacts}
}
```

### Check Result Representation

```go
// CheckResult represents the outcome of checking a constraint.
type CheckResult int

const (
    Unknown   CheckResult = iota // Cannot prove either way
    Satisfied                     // Constraint is proven true
    Violated                      // Constraint is proven false
)
```

### Checking Logic

```go
// CanProve checks if a constraint is satisfied, violated, or unknown
// given a concrete value or variable with known facts.
func (c *Context) CanProve(constraint types.Constraint, argValue interface{}) CheckResult {
    // Handle compound constraints
    if constraint.Logic == "&&" {
        for _, child := range constraint.Children {
            result := c.CanProve(child, argValue)
            if result == Violated {
                return Violated
            }
            if result == Unknown {
                return Unknown
            }
        }
        return Satisfied
    }

    if constraint.Logic == "||" {
        hasUnknown := false
        for _, child := range constraint.Children {
            result := c.CanProve(child, argValue)
            if result == Satisfied {
                return Satisfied
            }
            if result == Unknown {
                hasUnknown = true
            }
        }
        if hasUnknown {
            return Unknown
        }
        return Violated
    }

    // Simple constraint: check against concrete value or facts
    return checkSimple(constraint, argValue, c.Facts)
}
```

## Examples

### Example 1: Representing `requires: x > 0` as a known fact

When entering function body where `x` has `requires: x > 0`:
```go
ctx := NewContext()
ctx.AddFact(Fact{Variable: "x", Operator: ">", Value: int64(0)})
```

### Example 2: Checking if literal `5` satisfies `x > 0`

```go
constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0"}
result := checkLiteral(5, constraint) // -> Satisfied
```

### Example 3: Checking if literal `-1` violates `x > 0`

```go
constraint := types.Constraint{Variable: "x", Operator: ">", Value: "0"}
result := checkLiteral(-1, constraint) // -> Violated
```

### Example 4: Representing "unknown" (can't prove either way)

When checking `process(unknownVar)` where `unknownVar` has no known facts:
```go
ctx := NewContext() // empty context
// No fact about unknownVar
// checkVariable("unknownVar", constraint, ctx) -> Unknown
```

## v1 Scope Limitations

For v1, the solver is deliberately simple:

1. **Only checks literals directly** - If an argument is a literal (5, -1, "hello", nil), we can definitively check it
2. **Only uses explicit assumptions** - Facts come from `requires` (at function entry) and `assumes` (inline assertions)
3. **No control flow analysis** - We don't track through if-statements
4. **No assignment tracking** - We don't track `y := x` to know `y` has same constraints as `x`
5. **No expression evaluation** - We don't evaluate `x + 1` to derive constraints

This keeps the v1 implementation tractable while still catching obvious bugs.

## Implementation Plan

1. **`pkg/solver/fact.go`** - Fact and Context types
2. **`pkg/solver/literal.go`** - Literal value checking against constraints
3. **`pkg/solver/calls.go`** - Function call site checking
4. **`pkg/solver/returns.go`** - Return statement checking
5. **`pkg/solver/assumes.go`** - Assumes handling to build context
6. **`pkg/solver/solver.go`** - Main Check() function tying it together
