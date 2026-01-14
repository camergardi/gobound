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
| 1.2.3 Expression Parser | [→] | |
| 1.2.4 Compound Expressions | [ ] | Unblocks Agent B |
| 1.2.5 Parser Tests | [ ] | |

### Agent B: Solver
**Owns:** `pkg/solver/*`, `docs/research/solver-facts.md`
**Blocked until:** 1.2.4 complete (needs parser output types)

| Task | Status | Notes |
|------|--------|-------|
| 1.3.1 [R] Research Facts | [ ] | Can start after 1.1.2 |
| 1.3.2 Literal Checking | [ ] | |
| 1.3.3 Call Checking | [ ] | |
| 1.3.4 Return Checking | [ ] | |
| 1.3.5 Assumes Handling | [ ] | |
| 1.3.6 Solver Tests | [ ] | Unblocks Agent C |

### Agent C: Reporter + CLI + Config
**Owns:** `pkg/report/*`, `pkg/config/*`, `cmd/gobound/*`
**Blocked until:** 1.3.6 complete (needs solver output)

| Task | Status | Notes |
|------|--------|-------|
| 1.4.1 Text Output | [ ] | |
| 1.4.2 JSON Output | [ ] | |
| 1.4.3 Reporter Tests | [ ] | |
| 1.5.1 CLI Structure | [ ] | |
| 1.5.2 File Patterns | [ ] | |
| 1.5.3 CLI Tests | [ ] | |
| 1.6.1 Config Loading | [ ] | |
| 1.6.2 Per-file Override | [ ] | |
| 1.6.3 Ignore Directive | [ ] | |
| 1.7.1 README | [ ] | |
| 1.7.2 Examples | [ ] | |
| 1.7.3 Validation | [ ] | |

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

- [ ] All tasks in TODO.md marked `[x]`
- [ ] `go build ./...` succeeds
- [ ] `go test ./...` passes with >80% coverage
- [ ] `gobound check ./examples/basic/` works
- [ ] README.md is complete
- [ ] No open items in BLOCKERS.md
