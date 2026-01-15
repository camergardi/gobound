# go/analysis Framework Integration Plan

> **Goal:** Integrate gobound with the standard `golang.org/x/tools/go/analysis` framework to enable `go vet` compatibility, automatic IDE integration, and composition with other analyzers.

---

## Overview

### Current Architecture
```
cmd/gobound/main.go (custom CLI)
    ↓
cmd/gobound/check.go (file expansion, orchestration)
    ↓
pkg/parser/parser.go (reads files, parses AST, extracts constraints)
    ↓
pkg/solver/solver.go (re-reads files, re-parses AST, checks constraints)
    ↓
pkg/report/ (formats output)
```

### Target Architecture
```
cmd/gobound/main.go (uses singlechecker.Main or multichecker.Main)
    ↓
pkg/analyzer/analyzer.go (analysis.Analyzer definition)
    ↓
pkg/parser/ (accepts pre-parsed *ast.File, no file I/O)
    ↓
pkg/solver/ (uses pass.TypesInfo, no file I/O)
    ↓
(framework handles output formatting)
```

### Key Benefits
- Works with `go vet -vettool=$(which gobound)`
- Automatic gopls/IDE integration (VS Code, GoLand, etc.)
- Composable with staticcheck and other analyzers
- Free type information via `pass.TypesInfo`
- Proper cross-package analysis support

---

## Phase 1: Add Framework Dependency

### 1.1 Add golang.org/x/tools dependency
**Status:** [ ]

**Tasks:**
- [ ] Run `go get golang.org/x/tools/go/analysis`
- [ ] Run `go get golang.org/x/tools/go/analysis/passes/inspect`
- [ ] Verify `go mod tidy` succeeds

**Commands:**
```bash
go get golang.org/x/tools/go/analysis@latest
go get golang.org/x/tools/go/analysis/passes/inspect@latest
go mod tidy
```

---

## Phase 2: Create Analyzer Package

### 2.1 Create pkg/analyzer/analyzer.go
**Status:** [ ]

**File:** `pkg/analyzer/analyzer.go`

**Tasks:**
- [ ] Define `var Analyzer = &analysis.Analyzer{...}`
- [ ] Set Name: "gobound"
- [ ] Set Doc: constraint verification documentation
- [ ] Set Requires: `[]*analysis.Analyzer{inspect.Analyzer}`
- [ ] Implement `run(pass *analysis.Pass) (interface{}, error)`

**Skeleton:**
```go
package analyzer

import (
    "golang.org/x/tools/go/analysis"
    "golang.org/x/tools/go/analysis/passes/inspect"
    "golang.org/x/tools/go/ast/inspector"
)

var Analyzer = &analysis.Analyzer{
    Name:     "gobound",
    Doc:      "verifies constraint annotations (requires/returns/assumes) on function boundaries",
    Run:      run,
    Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {
    // TODO: Bridge to parser and solver
    return nil, nil
}
```

### 2.2 Create pkg/analyzer/analyzer_test.go
**Status:** [ ]

**Tasks:**
- [ ] Use `analysistest.Run()` for testing
- [ ] Create testdata directory with test cases
- [ ] Migrate existing test cases to analysistest format

---

## Phase 3: Refactor Parser

### 3.1 Add AST-based parsing function
**Status:** [ ]

**File:** `pkg/parser/parser.go`

**Tasks:**
- [ ] Create `ParseFiles(fset *token.FileSet, files []*ast.File) (*types.ConstraintSet, error)`
- [ ] This function accepts pre-parsed AST (no file I/O)
- [ ] Keep existing `Parse()` function for backwards compatibility
- [ ] Have `Parse()` call `ParseFiles()` internally

**New function signature:**
```go
// ParseFiles extracts constraints from pre-parsed AST files.
// Use this when integrating with go/analysis framework.
func ParseFiles(fset *token.FileSet, files []*ast.File, filename string) (*types.ConstraintSet, error)
```

### 3.2 Refactor extractFunctionConstraints
**Status:** [ ]

**Tasks:**
- [ ] Remove file path dependency
- [ ] Accept `*token.FileSet` for position info
- [ ] Use `fset.Position(node.Pos())` for line/column

### 3.3 Refactor extractBodyConstraints
**Status:** [ ]

**Tasks:**
- [ ] Same changes as 3.2
- [ ] Ensure all position lookups use provided FileSet

---

## Phase 4: Refactor Solver

### 4.1 Add types.Info-based checking function
**Status:** [ ]

**File:** `pkg/solver/solver.go`

**Tasks:**
- [ ] Create `CheckWithTypeInfo(pass *analysis.Pass, constraints *types.ConstraintSet) []types.Diagnostic`
- [ ] Use `pass.TypesInfo` for type resolution
- [ ] Use `pass.TypesInfo.Types[expr].Type` to get expression types
- [ ] Use `pass.TypesInfo.Uses` and `pass.TypesInfo.Defs` for identifiers

**Key insight:** The framework provides full type information, eliminating need to re-parse files.

### 4.2 Remove file I/O from solver
**Status:** [ ]

**File:** `pkg/solver/solver.go`

**Tasks:**
- [ ] Remove `os.ReadFile()` calls
- [ ] Accept AST nodes directly instead of re-parsing
- [ ] Update `ExtractCallSites()` to work with provided AST
- [ ] Update `ExtractReturnStmts()` to work with provided AST
- [ ] Update `ExtractFuncBodyInfo()` to work with provided AST

### 4.3 Leverage pass.TypesInfo for literal checking
**Status:** [ ]

**File:** `pkg/solver/literal.go`

**Tasks:**
- [ ] Use `pass.TypesInfo.Types[expr].Value` for constant values
- [ ] This gives us constant folding for free (e.g., `1 + 2` → `3`)
- [ ] Use `types.Identical()` for type comparisons

### 4.4 Update cross-file analysis
**Status:** [ ]

**Tasks:**
- [ ] Use analysis.Fact for cross-package constraint propagation
- [ ] Define `type FunctionConstraints struct {...}` as a Fact
- [ ] Export facts for functions with constraints
- [ ] Import facts when checking calls to external packages

**Example:**
```go
// Export constraint facts
type constraintFact struct {
    Requires []types.Constraint
    Returns  []types.Constraint
}

func (*constraintFact) AFact() {} // Marker method

// In analyzer:
Analyzer.FactTypes = []analysis.Fact{(*constraintFact)(nil)}
```

---

## Phase 5: Update CLI

### 5.1 Create singlechecker main
**Status:** [ ]

**File:** `cmd/gobound/main.go`

**Tasks:**
- [ ] Replace custom CLI with `singlechecker.Main(analyzer.Analyzer)`
- [ ] This provides standard flags: `-json`, `-c`, `-fix`, etc.

**New main.go:**
```go
package main

import (
    "github.com/gobound/gobound/pkg/analyzer"
    "golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
    singlechecker.Main(analyzer.Analyzer)
}
```

### 5.2 Preserve custom CLI (optional)
**Status:** [ ]

**Tasks:**
- [ ] Create `cmd/gobound-check/main.go` with old CLI if needed
- [ ] Or add custom flags to the analyzer
- [ ] Preserve `--warn-level` behavior via analyzer flags

### 5.3 Support multichecker mode
**Status:** [ ]

**File:** `cmd/gobound-multi/main.go` (optional)

**Tasks:**
- [ ] Create multichecker variant that includes other analyzers
- [ ] Example: gobound + nilness + printf

---

## Phase 6: Update Tests

### 6.1 Convert to analysistest format
**Status:** [ ]

**Tasks:**
- [ ] Create `pkg/analyzer/testdata/src/` directory structure
- [ ] Use `// want "pattern"` comments for expected diagnostics
- [ ] Run tests with `analysistest.Run(t, testdata, analyzer.Analyzer)`

**Example test file:**
```go
// pkg/analyzer/testdata/src/violations/violations.go
package violations

// requires: x > 0
func needsPositive(x int) {}

func test() {
    needsPositive(5)   // OK
    needsPositive(-1)  // want "constraint violated: x > 0"
    needsPositive(0)   // want "constraint violated: x > 0"
}
```

### 6.2 Migrate existing test cases
**Status:** [ ]

**Tasks:**
- [ ] Convert `pkg/parser/testdata/` to analysistest format
- [ ] Convert `pkg/solver/testdata/` to analysistest format
- [ ] Convert `cmd/gobound/testdata/` to analysistest format
- [ ] Ensure all edge cases are covered

### 6.3 Add integration tests
**Status:** [ ]

**Tasks:**
- [ ] Test `go vet -vettool` integration
- [ ] Test with real-world Go packages
- [ ] Test cross-package analysis

---

## Phase 7: Documentation

### 7.1 Update README.md
**Status:** [ ]

**Tasks:**
- [ ] Document new installation method
- [ ] Document `go vet` integration
- [ ] Document IDE setup (VS Code, GoLand)
- [ ] Update CLI usage examples

### 7.2 Add IDE integration guide
**Status:** [ ]

**File:** `docs/ide-integration.md`

**Tasks:**
- [ ] VS Code setup with gopls
- [ ] GoLand setup
- [ ] Neovim/vim-go setup
- [ ] Emacs setup

### 7.3 Document migration from old CLI
**Status:** [ ]

**Tasks:**
- [ ] Document flag changes
- [ ] Document output format changes
- [ ] Provide migration examples

---

## Phase 8: Advanced Features

### 8.1 Add SuggestedFixes
**Status:** [ ]

**Tasks:**
- [ ] For "cannot prove" warnings, suggest adding `// assumes:`
- [ ] For violations, suggest adding validation code
- [ ] Use `analysis.SuggestedFix` with `TextEdits`

### 8.2 Add Related diagnostics
**Status:** [ ]

**Tasks:**
- [ ] Link violations to constraint definitions
- [ ] Show "constraint defined here" as related info
- [ ] Use `analysis.RelatedInformation`

### 8.3 Optimize with inspector.Preorder
**Status:** [ ]

**Tasks:**
- [ ] Use `inspector.Preorder()` for efficient AST traversal
- [ ] Filter to only relevant node types
- [ ] Benchmark against current implementation

---

## Appendix: Key Type Mappings

### Current → Framework

| Current | Framework Equivalent |
|---------|---------------------|
| `parser.Parse(filename, src)` | `pass.Files` (pre-parsed) |
| `os.ReadFile(filename)` | Not needed |
| `token.NewFileSet()` | `pass.Fset` |
| `types.Diagnostic` | `analysis.Diagnostic` |
| Custom exit codes | Framework handles |
| Manual cross-file map | `analysis.Fact` |

### Diagnostic Level Mapping

| gobound | analysis.Diagnostic |
|---------|---------------------|
| `"error"` | `pass.Reportf()` |
| `"warning"` | `pass.Reportf()` (same, severity via message) |

Note: The framework doesn't have built-in severity levels. Use message prefixes or categories.

---

## Estimated Effort

| Phase | Complexity | Notes |
|-------|------------|-------|
| 1. Dependency | Low | Just `go get` |
| 2. Analyzer pkg | Medium | Core integration |
| 3. Parser refactor | Medium | Remove I/O |
| 4. Solver refactor | High | Major changes, Facts |
| 5. CLI update | Low | Replace with singlechecker |
| 6. Tests | Medium | Format conversion |
| 7. Docs | Low | Updates only |
| 8. Advanced | Optional | Nice to have |

---

## References

- [go/analysis package](https://pkg.go.dev/golang.org/x/tools/go/analysis)
- [Writing an Analyzer](https://pkg.go.dev/golang.org/x/tools/go/analysis#hdr-Analyzer)
- [analysistest package](https://pkg.go.dev/golang.org/x/tools/go/analysis/analysistest)
- [inspect.Analyzer](https://pkg.go.dev/golang.org/x/tools/go/analysis/passes/inspect)
