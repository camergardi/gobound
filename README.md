# Gobound

**Static constraint verification for Go** — catch nil dereferences, division by zero, and invalid states at compile time.

[![Go Reference](https://pkg.go.dev/badge/github.com/gobound/gobound.svg)](https://pkg.go.dev/github.com/gobound/gobound)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Gobound lets you express preconditions, postconditions, and invariants that Go's type system cannot capture, then verifies them statically.

```go
// requires: divisor != 0
func safeDivide(dividend, divisor int) int {
    return dividend / divisor
}

safeDivide(10, 0)  // ERROR: constraint violated: divisor != 0
safeDivide(10, 5)  // PASS: 5 != 0
```

---

## Why Gobound?

Go's type system catches many bugs, but some common runtime panics slip through:

| Problem | Go catches it? | Gobound catches it? |
|---------|:--------------:|:-------------------:|
| Division by zero | No | **Yes** |
| Nil pointer dereference | No | **Yes** |
| Empty string where non-empty required | No | **Yes** |
| Index out of bounds | No | **Yes** (for literals) |
| Invalid enum values | No | **Yes** |

**Gobound is ideal for:**
- API boundaries where invalid input causes panics
- Library authors who want to document and enforce contracts
- Teams adopting defensive programming practices
- Catching bugs before they reach production

**Gobound is NOT:**
- A runtime assertion library (constraints are checked at compile time)
- A complete formal verification system (it tracks facts locally, not globally)
- A replacement for testing (it complements tests by catching provable bugs)

---

## Quick Start

### Install

```bash
go install github.com/gobound/gobound/cmd/gobound@latest
```

### Annotate Your Code

```go
// requires: name != ""
// requires: age >= 0
func NewUser(name string, age int) *User {
    return &User{Name: name, Age: age}
}
```

### Run

```bash
gobound ./...
```

That's it. Gobound reports constraint violations as errors and unprovable cases as warnings.

---

## Core Concepts

### Keywords

| Keyword | Location | Purpose |
|---------|----------|---------|
| `requires` | Function doc comment | Precondition — what callers must provide |
| `returns` | Function doc comment | Postcondition — what the function guarantees |
| `assumes` | Inside function body | Tells the analyzer to trust a fact at this point |

### Example

```go
// requires: data != nil
// requires: len(data) > 0
// returns: result >= 0
func process(data []byte) int {
    // assumes: some external validation happened
    return len(data)
}
```

### Verification Levels

| Level | Meaning | Example |
|-------|---------|---------|
| **Error** | Constraint provably violated | `safeDivide(10, 0)` |
| **Warning** | Cannot prove constraint holds | `safeDivide(10, unknownVar)` |
| **Pass** | Constraint provably satisfied | `safeDivide(10, 5)` |

---

## Features

### Constraint Types

```go
// Nil checks
// requires: ptr != nil
// requires: cfg == nil

// Numeric comparisons
// requires: x > 0
// requires: count >= 1
// requires: idx < 100

// String checks
// requires: name != ""

// Length constraints
// requires: len(items) > 0

// Compound constraints
// requires: x > 0 && x < 100
// requires: status == "active" || status == "pending"
```

### Non-Nil Expression Recognition

Gobound automatically recognizes expressions that are always non-nil:

```go
// requires: data != nil
func process(data []byte) {}

process([]byte("hello"))  // PASS: []byte() always non-nil
process(make([]byte, 10)) // PASS: make() always non-nil
process(&buffer)          // PASS: address-of always non-nil
process(new(Config))      // PASS: new() always non-nil
process([]int{1, 2, 3})   // PASS: slice literal always non-nil
```

### Return Constraint Propagation

Return constraints flow to callers:

```go
// returns: cfg != nil
func newConfig() *Config {
    return &Config{}
}

// requires: cfg != nil
func useConfig(cfg *Config) {}

func main() {
    cfg := newConfig()
    useConfig(cfg)  // PASS: newConfig guarantees cfg != nil
}
```

### Error-Path Awareness

Gobound understands Go's error handling idioms:

```go
// returns: data != nil (when err == nil)
func loadData() ([]byte, error) { ... }

data, err := loadData()
if err != nil {
    return  // Exit on error
}
useData(data)  // PASS: after error check, data != nil
```

### Assignment Tracking

Values are tracked through assignments:

```go
x := 5
needsPositive(x)  // PASS: x == 5, and 5 > 0

x = -1
needsPositive(x)  // ERROR: x == -1, violates x > 0
```

### If-Branch Fact Propagation

Conditions become facts within their branches:

```go
func process(x *int) {
    if x != nil {
        useNonNil(x)  // PASS: inside if x != nil block
    }
    useNonNil(x)      // WARNING: cannot prove
}
```

### Method Receiver Constraints

```go
// requires: b != nil
func (b *Buffer) Write(data []byte) {
    b.data = append(b.data, data...)
}
```

### Standard Library Knowledge

Gobound knows about common stdlib behaviors:

```go
parts := strings.Split(s, ",")
process(parts)  // PASS: strings.Split always returns non-nil

data, err := os.ReadFile(path)
if err == nil {
    process(data)  // PASS: os.ReadFile returns non-nil data on success
}
```

---

## CLI Usage

```bash
# Check all packages
gobound ./...

# Check specific package
gobound ./pkg/...

# JSON output (for CI/tooling)
gobound -json ./...

# Show context lines
gobound -c 2 ./...

# Apply suggested fixes
gobound -fix ./...

# Use with go vet
go vet -vettool=$(which gobound) ./...
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | No violations |
| 1 | Violations found |

---

## IDE Integration

Gobound works with any editor that supports `go vet`:

```bash
go vet -vettool=$(which gobound) ./...
```

**Supported Editors:**
- VS Code (with gopls)
- GoLand / JetBrains IDEs
- Neovim (with nvim-lspconfig)
- Emacs (with lsp-mode)

See [docs/ide-integration.md](docs/ide-integration.md) for detailed setup.

---

## Playground

Try gobound in your browser: **[Playground](http://localhost:3000)** *(temporary link)*

Or run locally:

```bash
cd playground/web && python3 -m http.server 3000
```

---

## Ignore Directives

### Ignore Single Warning

```go
// gobound:ignore
processUnknown(value)
```

### Ignore with Reason

```go
// gobound:ignore reason: validated by middleware
processUnknown(value)
```

### Ignore All Constraints on a Call

```go
// gobound:ignore all
riskyFunction(a, b, c)
```

### Bulk Ignore

```go
// gobound:ignore-file           // Ignore entire file
// gobound:ignore-next 3         // Ignore next 3 lines
// gobound:ignore-block start    // Start ignoring
// gobound:ignore-block end      // Stop ignoring
```

---

## Limitations

Gobound performs **local, flow-insensitive analysis**. It does not:

| Limitation | Example |
|------------|---------|
| Track through loops | `for i := 0; i < n; i++ { x = getPtr() }` — x's final value unknown |
| Track through channels | `x := <-ch` — cannot know value |
| Track through closures | `go func() { x = nil }()` — concurrent modification |
| Analyze across packages | Constraints in `pkg/a` don't affect `pkg/b` (planned) |
| Prove complex invariants | `x*x >= 0` — no arithmetic reasoning |
| Track heap aliasing | `y := x; y.field = nil` — doesn't invalidate x.field |

**Workaround:** Use `// assumes: constraint` to tell gobound facts it cannot prove.

---

## Roadmap

### Current (v1.x) — Stable

| Feature | Status |
|---------|--------|
| Basic constraints (requires, returns, assumes) | Done |
| Literal value verification | Done |
| Assignment tracking | Done |
| Non-nil expression recognition | Done |
| Return constraint propagation | Done |
| Error-path awareness | Done |
| Compound constraints (&&, \|\|) | Done |
| Method receiver constraints | Done |
| len() constraint verification | Done |
| If-branch fact propagation | Done |
| Field/selector constraints | Done |
| Parameter passthrough | Done |
| Standard library knowledge | Done |
| Map existence checks (`v, ok := m[k]`) | Done |
| Type assertion tracking | Done |
| Auto-fix suggestions | Done |
| IDE integration via go/analysis | Done |
| Bulk ignore directives | Done |

**Progress: 19/24 tasks complete (79%)**

### Planned (v2.x)

| Feature | Description |
|---------|-------------|
| Boolean variable tracking | `ok := x != nil; if ok { use(x) }` |
| Ensures (post-conditions) | `// ensures: len(c.items) > old(len(c.items))` |
| Cross-package constraints | Constraints propagate across package boundaries |

### Future (v3.x)

| Feature | Description |
|---------|-------------|
| Control Flow Graph (CFG) | Accurate tracking through complex control flow |
| SSA-based analysis | Precise dataflow via Static Single Assignment |
| Inter-procedural analysis | Function summaries across call graphs |
| Loop invariant detection | Reason about values inside loops |

---

## Examples

See the [examples/](examples/) directory:

```bash
# Basic examples
gobound ./examples/basic/...

# Advanced patterns
gobound ./examples/advanced/...

# Complex scenarios
gobound ./examples/complex/...
```

Comprehensive examples with expected outputs: [docs/EXAMPLES.md](docs/EXAMPLES.md)

---

## Contributing

```bash
# Clone
git clone https://github.com/gobound/gobound
cd gobound

# Build
go build ./cmd/gobound

# Test
go test ./...

# Self-check (dogfooding)
./gobound ./pkg/... ./cmd/...
```

See [docs/ROADMAP.md](docs/ROADMAP.md) for detailed task breakdowns.

---

## License

MIT
