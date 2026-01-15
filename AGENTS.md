# Agent Coordination Guide

> **For LLM Agents:** This document coordinates multi-agent work on `gobound`. Read this BEFORE starting any work.

---

## Required Reading Order

1. **This file** (`AGENTS.md`) - Understand coordination rules
2. **Design doc** (`docs/plans/2026-01-13-gobound-design.md`) - Understand the system
3. **TODO.md** - Find and claim your task

---

## Task Status Markers

Update these in `TODO.md` as you work:

| Marker | Meaning | When to Use |
|--------|---------|-------------|
| `[ ]` | Not started | Default state |
| `[→]` | In progress | BEFORE starting work (claim the task) |
| `[x]` | Complete | AFTER all acceptance criteria met |
| `[!]` | Blocked | When you can't proceed (add note why) |
| `[~]` | Skipped | Task intentionally skipped (add note why) |

**Critical rule:** Mark `[→]` BEFORE writing any code. This prevents duplicate work.

---

## Agent Assignments

Phase 1 can be parallelized across 3 agents after initial setup:

### Agent A: Setup + Parser
**Owns:** `pkg/parser/*`, `pkg/types/*`, `docs/research/go-ast-comments.md`

| Task | Status | Notes |
|------|--------|-------|
| 1.1.1 Initialize Go Module | [x] | **START HERE** - blocks all other work |
| 1.1.2 Create Stub Files | [x] | Blocks Agents B and C |
| 1.2.1 [R] Research go/ast | [x] | |
| 1.2.2 Comment Extraction | [x] | |
| 1.2.3 Expression Parser | [x] | |
| 1.2.4 Compound Expressions | [x] | Unblocks Agent B |
| 1.2.5 Parser Tests | [x] | |

### Agent B: Solver
**Owns:** `pkg/solver/*`, `docs/research/solver-facts.md`
**Blocked until:** 1.2.4 complete (needs parser output types)

| Task | Status | Notes |
|------|--------|-------|
| 1.3.1 [R] Research Facts | [x] | Can start after 1.1.2 |
| 1.3.2 Literal Checking | [x] | |
| 1.3.3 Call Checking | [x] | |
| 1.3.4 Return Checking | [x] | |
| 1.3.5 Assumes Handling | [x] | |
| 1.3.6 Solver Tests | [x] | Unblocks Agent C |

### Agent C: Reporter + CLI + Config
**Owns:** `pkg/report/*`, `pkg/config/*`, `cmd/gobound/*`
**Blocked until:** 1.3.6 complete (needs solver output)

| Task | Status | Notes |
|------|--------|-------|
| 1.4.1 Text Output | [x] | |
| 1.4.2 JSON Output | [x] | |
| 1.4.3 Reporter Tests | [x] | |
| 1.5.1 CLI Structure | [x] | |
| 1.5.2 File Patterns | [x] | |
| 1.5.3 CLI Tests | [x] | |
| 1.6.1 Config Loading | [x] | |
| 1.6.2 Per-file Override | [x] | |
| 1.6.3 Ignore Directive | [x] | |
| 1.7.1 README | [x] | |
| 1.7.2 Examples | [x] | |
| 1.7.3 Validation | [x] | |

---

## Parallelization Timeline

```
Timeline →

Agent A: [1.1.1]→[1.1.2]→[1.2.1 R]→[1.2.2]→[1.2.3]→[1.2.4]→[1.2.5]
                    ↓
Agent B:        [wait]→[1.3.1 R]→→→→→→→→→[1.3.2]→[1.3.3]→[1.3.4]→[1.3.5]→[1.3.6]
                                                                              ↓
Agent C:                                                              [wait]→[1.4.*]→[1.5.*]→[1.6.*]→[1.7.*]
```

**Key synchronization points:**
- 1.1.2 must complete before B or C can start anything
- 1.2.4 must complete before B can run full integration tests
- 1.3.6 must complete before C can run full integration tests

---

## File Ownership Rules

**DO NOT modify files owned by another agent.** If you need a change in another agent's files:

1. Document the needed change in `BLOCKERS.md` (create if needed)
2. Mark your task as `[!]` blocked
3. Wait for the owning agent to make the change

**Shared files (coordinate carefully):**
- `go.mod` - Agent A owns initially, all can add dependencies later
- `TODO.md` - All agents update their own task statuses only

---

## Communication Protocol

Since agents can't directly communicate, use these files:

### `BLOCKERS.md` (create when needed)
```markdown
## Blocker: [Task ID] needs [description]

**Blocking agent:** B
**Blocked task:** 1.3.3
**Needs from:** Agent A
**Description:** Parser doesn't expose function parameter names, need `FuncInfo.Params` field
**Proposed solution:** Add `Params []string` to ConstraintSet

**Status:** [ ] Pending / [x] Resolved
```

### `DECISIONS.md` (create when needed)
```markdown
## Decision: [Topic]

**Date:** YYYY-MM-DD
**Agent:** A
**Context:** [Why this came up]
**Decision:** [What was decided]
**Alternatives considered:** [What else was considered]
```

---

## Quality Gates

Before marking ANY task `[x]` complete:

1. **Code compiles:** `go build ./...` succeeds
2. **Tests pass:** `go test ./...` passes (for tasks with tests)
3. **Acceptance criteria:** ALL checkboxes in the task are checked
4. **No regressions:** Didn't break other agents' work

**After completing all your tasks:**
1. Run full test suite: `go test ./... -v`
2. Update your agent section in this file to show all `[x]`
3. Note any issues discovered in `BLOCKERS.md`

---

## Initial Prompts for Each Agent

### Agent A Prompt
```
You are Agent A working on gobound, a constraint annotation system for Go.

## Your Assignment
You own the parser component and initial project setup.

## Required Reading
1. AGENTS.md (this coordination guide)
2. docs/plans/2026-01-13-gobound-design.md (full design)
3. TODO.md (task details)

## Your Tasks (in order)
1.1.1, 1.1.2, 1.2.1, 1.2.2, 1.2.3, 1.2.4, 1.2.5

## Your Files
- pkg/parser/*
- pkg/types/*
- docs/research/go-ast-comments.md
- go.mod, go.sum (initial setup only)

## Rules
- Mark tasks [→] before starting, [x] when done
- Do not modify pkg/solver/* or pkg/report/* or cmd/*
- Commit after each completed task
- Run `go build ./...` and `go test ./...` before marking complete
```

### Agent B Prompt
```
You are Agent B working on gobound, a constraint annotation system for Go.

## Your Assignment
You own the constraint solver component.

## Required Reading
1. AGENTS.md (this coordination guide)
2. docs/plans/2026-01-13-gobound-design.md (full design)
3. TODO.md (task details)

## Blocking Dependency
Wait for Agent A to complete task 1.1.2 before starting.
You can start 1.3.1 (research) after 1.1.2 is done.
You need 1.2.4 done before full integration testing.

## Your Tasks (in order)
1.3.1, 1.3.2, 1.3.3, 1.3.4, 1.3.5, 1.3.6

## Your Files
- pkg/solver/*
- docs/research/solver-facts.md

## Rules
- Mark tasks [→] before starting, [x] when done
- Do not modify pkg/parser/* or pkg/report/* or cmd/*
- Commit after each completed task
- Run `go build ./...` and `go test ./...` before marking complete
```

### Agent C Prompt
```
You are Agent C working on gobound, a constraint annotation system for Go.

## Your Assignment
You own the reporter, CLI, and configuration components.

## Required Reading
1. AGENTS.md (this coordination guide)
2. docs/plans/2026-01-13-gobound-design.md (full design)
3. TODO.md (task details)

## Blocking Dependency
Wait for Agent B to complete task 1.3.6 before starting implementation.
You can review design and plan while waiting.

## Your Tasks (in order)
1.4.1, 1.4.2, 1.4.3, 1.5.1, 1.5.2, 1.5.3, 1.6.1, 1.6.2, 1.6.3, 1.7.1, 1.7.2, 1.7.3

## Your Files
- pkg/report/*
- pkg/config/*
- cmd/gobound/*
- README.md
- examples/*

## Rules
- Mark tasks [→] before starting, [x] when done
- Do not modify pkg/parser/* or pkg/solver/*
- Commit after each completed task
- Run `go build ./...` and `go test ./...` before marking complete
```

---

## Anti-Patterns (DO NOT)

| Bad Pattern | Why It's Bad | Do This Instead |
|-------------|--------------|-----------------|
| Start coding without marking `[→]` | Another agent might duplicate work | Always mark first |
| Modify another agent's files | Merge conflicts, inconsistent design | Document in BLOCKERS.md |
| Skip acceptance criteria | Task isn't actually done | Check every box |
| Commit broken code | Blocks other agents | Test before commit |
| Add features not in TODO.md | Scope creep | Stick to the spec |
| Ignore DO NOT blocks | Over-engineering | Read and respect them |
| Mark `[x]` without testing | False completion | Always test |
| Work on blocked tasks | Wasted effort | Check dependencies first |

---

## Recovery Procedures

### If you break the build
1. `git stash` your changes
2. `git pull` to get latest
3. `go build ./...` to verify clean state
4. `git stash pop` and fix the issue
5. Only commit when build passes

### If you're blocked
1. Mark your task as `[!]`
2. Add entry to `BLOCKERS.md`
3. Move to next non-blocked task OR
4. Wait for blocking agent

### If you find a design issue
1. Document in `DECISIONS.md`
2. Make minimal fix to unblock yourself
3. Note the issue for later discussion
4. Don't redesign without coordination

---

## Completion Checklist

When ALL agents finish Phase 1:

- [x] All tasks in TODO.md marked `[x]`
- [x] `go build ./...` succeeds
- [x] `go test ./...` passes with >80% coverage
- [x] `gobound check ./examples/basic/` works
- [x] README.md is complete
- [x] No open items in BLOCKERS.md

---

## Package Structure

```
gobound/
├── cmd/gobound/           # CLI entry point
│   ├── main.go            # Main entry, command dispatch
│   ├── check.go           # `gobound check` command implementation
│   ├── files.go           # File pattern expansion (./...)
│   └── main_test.go       # CLI integration tests
│
├── pkg/
│   ├── types/             # Shared types (Constraint, Diagnostic, ConstraintSet)
│   │   └── types.go
│   │
│   ├── parser/            # Extracts constraints from Go source
│   │   ├── parser.go      # Main entry: Parse(filename, src)
│   │   ├── extract.go     # AST traversal, comment extraction
│   │   ├── expr.go        # Constraint expression parsing
│   │   ├── directives.go  # gobound: directive parsing
│   │   └── parser_test.go
│   │
│   ├── solver/            # Verifies constraints at call sites
│   │   ├── solver.go      # Main entry: Check(sets), CheckFile(set, src)
│   │   ├── calls.go       # Call site extraction and checking
│   │   ├── assumes.go     # Assumes handling, context building
│   │   ├── literal.go     # Literal value checking (numbers, nil, strings)
│   │   ├── fact.go        # Fact/Context representation
│   │   ├── returns.go     # Return statement checking
│   │   └── solver_test.go
│   │
│   ├── report/            # Output formatting
│   │   ├── text.go        # Human-readable output with source context
│   │   ├── json.go        # JSON output
│   │   └── report_test.go
│   │
│   └── config/            # Configuration loading
│       ├── config.go      # Config struct, defaults
│       └── load.go        # .gobound.yaml loading
│
├── examples/              # Example constrained code
│   ├── basic/             # Simple single-file example
│   └── crossfile/         # Cross-file constraint example
│
└── docs/
    ├── plans/             # Design documents
    └── ROADMAP.md         # Future improvements roadmap
```

### Key Data Flow

```
Source Files → Parser → ConstraintSets → Solver → Diagnostics → Reporter → Output
                 ↓                         ↓
            types.Constraint         types.Diagnostic
```

---

## Testing Infrastructure

### Test File Locations

| Package | Test File | What It Tests |
|---------|-----------|---------------|
| `pkg/parser` | `parser_test.go` | Constraint extraction, expression parsing |
| `pkg/solver` | `solver_test.go` | Constraint verification, literal checking |
| `pkg/report` | `report_test.go` | Output formatting |
| `cmd/gobound` | `main_test.go` | CLI integration, end-to-end |

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test ./... -v

# Run specific package tests
go test ./pkg/solver/... -v

# Run specific test by name
go test ./pkg/solver/... -run TestCheckCallSite -v

# Run tests with coverage
go test ./... -cover

# Generate coverage report
go test ./... -coverprofile=coverage.out
go tool cover -html=coverage.out
```

### Test Helpers

**Solver tests** use inline source code:
```go
func TestSomething(t *testing.T) {
    src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
    needsPositive(-1)  // should error
}
`
    cs, _ := parser.Parse("test.go", []byte(src))
    diags := solver.CheckFile(cs, []byte(src))

    if len(diags) == 0 {
        t.Error("expected diagnostic")
    }
}
```

**CLI tests** build and run the actual binary:
```go
func TestCLI_Check(t *testing.T) {
    binPath := buildGobound(t)  // builds to temp dir
    stdout, stderr, exitCode := runGobound(t, binPath, "check", "testdata/violations.go")

    if exitCode != 2 {
        t.Errorf("expected exit code 2, got %d", exitCode)
    }
}
```

---

## How to Add Tests

### 1. Adding Parser Tests

Location: `pkg/parser/parser_test.go`

```go
func TestParse_YourNewFeature(t *testing.T) {
    src := `package test

// requires: your_constraint_here
func example(param Type) {}
`
    cs, err := Parse("test.go", []byte(src))
    if err != nil {
        t.Fatalf("parse error: %v", err)
    }

    // Check constraints were extracted
    if len(cs.Constraints) != 1 {
        t.Errorf("expected 1 constraint, got %d", len(cs.Constraints))
    }

    // Check constraint properties
    c := cs.Constraints[0]
    if c.Variable != "expected" {
        t.Errorf("expected variable 'expected', got %q", c.Variable)
    }
}
```

### 2. Adding Solver Tests

Location: `pkg/solver/solver_test.go`

```go
func TestYourFeature_Description(t *testing.T) {
    src := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
    needsPositive(5)   // should pass
    needsPositive(-1)  // should fail
}
`
    cs, _ := parser.Parse("test.go", []byte(src))
    diags := CheckFile(cs, []byte(src))

    // Count errors vs warnings
    errors := 0
    for _, d := range diags {
        if d.Level == "error" {
            errors++
        }
    }

    if errors != 1 {
        t.Errorf("expected 1 error, got %d", errors)
    }
}
```

### 3. Adding CLI Integration Tests

Location: `cmd/gobound/main_test.go`

```go
func TestCLI_YourFeature(t *testing.T) {
    binPath := buildGobound(t)

    // Create test file
    tmpDir := t.TempDir()
    testFile := filepath.Join(tmpDir, "test.go")
    code := `package test
// your test code here
`
    if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
        t.Fatal(err)
    }

    stdout, stderr, exitCode := runGobound(t, binPath, "check", testFile)

    // Assert expected behavior
    if exitCode != 0 {
        t.Errorf("expected exit 0, got %d\nstdout: %s\nstderr: %s",
            exitCode, stdout, stderr)
    }
}
```

### 4. Test Data Files

For reusable test fixtures, add files to `testdata/` directories:
- `pkg/solver/testdata/` - Solver test fixtures
- `cmd/gobound/testdata/` - CLI test fixtures

---

## Gobound Constraint Comments

**IMPORTANT:** Every function you create MUST have appropriate gobound constraint comments.

### Comment Syntax

```go
// requires: param != nil           - Precondition on parameter
// requires: x > 0                  - Numeric constraint
// requires: len(s) > 0             - Length constraint
// returns: result != nil           - Postcondition on return value
// returns: err == nil              - Error guarantee
// assumes: x > 0                   - Local assumption (inside function body)
```

### When to Add Constraints

| Situation | Constraint Type | Example |
|-----------|-----------------|---------|
| Pointer parameter | `requires: p != nil` | `func Process(p *Config)` |
| Slice/map parameter | `requires: items != nil` | `func Handle(items []Item)` |
| Numeric bounds | `requires: x > 0` | `func Sqrt(x float64)` |
| Non-empty string | `requires: s != ""` | `func Parse(s string)` |
| Factory function | `returns: result != nil` | `func NewFoo() *Foo` |
| Builder pattern | `returns: b != nil` | `func (b *Builder) Add() *Builder` |

### Examples

**Pointer parameters:**
```go
// Process handles configuration.
//
// requires: cfg != nil
func Process(cfg *Config) error {
    // ...
}
```

**Slice parameters:**
```go
// Sum calculates the sum of values.
//
// requires: values != nil
// requires: len(values) > 0
func Sum(values []int) int {
    // ...
}
```

**Factory functions:**
```go
// NewContext creates an empty context.
//
// returns: ctx != nil
func NewContext() *Context {
    return &Context{Facts: make([]Fact, 0)}
}
```

**Multiple constraints:**
```go
// BuildMap creates a constraint map from source.
//
// requires: src != nil
// requires: filename != ""
// returns: result != nil (when err == nil)
func BuildMap(filename string, src []byte) (map[string]Constraint, error) {
    // ...
}
```

**Using assumes inside functions:**
```go
func ProcessData(data []byte) {
    if len(data) == 0 {
        return
    }
    // assumes: len(data) > 0
    process(data)  // now the solver knows data is non-empty
}
```

### Verifying Your Constraints

After adding constraints, verify them:

```bash
# Check your package
go run ./cmd/gobound check ./pkg/yourpackage/...

# Check all packages
go run ./cmd/gobound check ./pkg/... ./cmd/...
```

---

## Definition of Done

**A task is NOT complete until ALL of the following are true:**

### Code Quality
- [ ] Code compiles: `go build ./...` succeeds
- [ ] All tests pass: `go test ./...` passes
- [ ] No regressions: Existing tests still pass

### Gobound Constraints
- [ ] **Every new function has appropriate gobound comments**
- [ ] Self-check passes: `go run ./cmd/gobound check ./pkg/... ./cmd/...` shows no errors
- [ ] Warnings are acceptable (document any intentional ones with `// gobound:ignore`)

### Documentation
- [ ] Public functions have doc comments
- [ ] Complex logic has inline comments
- [ ] New features documented in README if user-facing

### Git
- [ ] Changes are committed with descriptive message
- [ ] Commit message follows format: `type: description`
- [ ] No untracked files that should be committed

### Task Tracking
- [ ] Task marked `[x]` in TODO.md or AGENTS.md
- [ ] Any blockers documented in BLOCKERS.md

### Checklist Template

Copy this for each task:

```markdown
## Task: [Name]

### Pre-Implementation
- [ ] Read task requirements
- [ ] Understand acceptance criteria
- [ ] Mark task `[→]` in progress

### Implementation
- [ ] Write failing tests first (TDD)
- [ ] Implement the feature
- [ ] Add gobound constraints to new functions
- [ ] Make tests pass

### Verification
- [ ] `go build ./...` succeeds
- [ ] `go test ./...` passes
- [ ] `go run ./cmd/gobound check ./pkg/... ./cmd/...` shows no new errors
- [ ] Manual testing (if applicable)

### Completion
- [ ] Commit changes
- [ ] Mark task `[x]` complete
```

---

## Future Work

See `docs/ROADMAP.md` for the complete list of v2+ improvements including:
- Non-nil expression tracking (`[]byte()`, `make()`, `&{}`)
- Return constraint propagation
- Conditional returns (`returns: x != nil (when err == nil)`)
- Assignment tracking
- Method receiver constraints
- And 20+ more improvements

Each roadmap task includes context, requirements, acceptance criteria, and anti-patterns to avoid.
