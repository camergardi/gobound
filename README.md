# gobound

A static analysis tool that adds constraint annotations to Go code via comments.

gobound allows you to express preconditions, postconditions, and invariants that Go's type system cannot capture, then verifies them at compile time.

## Installation

```bash
go install github.com/gobound/gobound/cmd/gobound@latest
```

Or build from source:

```bash
git clone https://github.com/gobound/gobound
cd gobound
go build ./cmd/gobound
```

## Quick Start

Add constraint annotations to your Go code:

```go
// requires: x > 0
// requires: name != ""
// returns: result >= 0
func process(x int, name string) int {
    // assumes: x > 0  (inline assertion)
    return x * len(name)
}
```

Run gobound to check constraints:

```bash
gobound check ./...
```

## Constraint Syntax

### Keywords

| Keyword | Location | Meaning |
|---------|----------|---------|
| `requires` | Function doc comment | Precondition on parameters (caller's responsibility) |
| `returns` | Function doc comment | Postcondition on return values (function's guarantee) |
| `assumes` | Inside function body | Inline assertion (tells solver to trust this fact) |

### Operators

All comparison operators are supported:
- `>`, `<`, `>=`, `<=`, `==`, `!=`

### Values

- **Integers**: `x > 0`, `count >= 1`, `idx < len(arr)`
- **Nil checks**: `ptr != nil`, `cfg == nil`
- **String checks**: `name != ""`
- **Length**: `len(s) > 0`, `len(arr) < 100`

### Compound Constraints

```go
// requires: x > 0 && x < 100
// requires: a == 1 || a == 2
```

## Verification Levels

gobound reports three levels of verification:

| Level | Meaning | Example |
|-------|---------|---------|
| **Error** | Constraint provably violated | `process(-1)` when `requires: x > 0` |
| **Warning** | Cannot prove constraint holds | `process(unknownVar)` |
| **Pass** | Constraint provably satisfied | `process(5)` when `requires: x > 0` |

## CLI Usage

```bash
# Check all Go files recursively
gobound check ./...

# Check a specific package
gobound check ./pkg/...

# Check a single file
gobound check file.go

# Treat warnings as errors
gobound check --warn-level=error ./...

# Only show errors (suppress warnings)
gobound check --warn-level=off ./...

# Output as JSON (for CI/tooling)
gobound check --output=json ./...
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | No errors or warnings |
| 1 | Warnings only (no errors) |
| 2 | Errors found |

## Configuration

Create a `.gobound.yaml` file in your project root:

```yaml
# Warning level: error, warn, off
warn-level: warn

# Files to exclude
exclude:
  - vendor/
  - "*_test.go"
```

CLI flags override config file settings.

### Per-File Overrides

Override project settings for specific files using directives at the top of the file:

```go
// gobound:warn-level error
package critical

// This file treats all warnings as errors
```

### Ignore Directives

Suppress diagnostics for specific constraints:

```go
// requires: cfg != nil
// gobound:ignore uncertain
func process(cfg *Config) {}  // Warnings for this constraint are suppressed

// requires: x > 0
// gobound:ignore all
func unchecked(x int) {}  // All diagnostics for this constraint are suppressed
```

Ignore kinds:
- `// gobound:ignore` - Suppresses warnings only (same as `uncertain`)
- `// gobound:ignore uncertain` - Suppresses warnings only
- `// gobound:ignore all` - Suppresses all diagnostics (errors and warnings)

## Examples

### Function with Preconditions

```go
// requires: divisor != 0
func safeDivide(dividend, divisor int) int {
    return dividend / divisor
}

func main() {
    safeDivide(10, 2)  // PASS: 2 != 0
    safeDivide(10, 0)  // ERROR: 0 violates divisor != 0
}
```

### Function with Postconditions

```go
// returns: result >= 0
func absolute(x int) int {
    if x < 0 {
        return -x
    }
    return x
}
```

### Using assumes

```go
func processConfig() {
    cfg := loadExternalConfig()
    // assumes: cfg != nil
    // Now solver knows cfg != nil for subsequent code
    cfg.Validate()
}
```

## Roadmap

- **Phase 1** (Current): Basic constraint checking with literals and annotations
- **Phase 2**: LSP server for IDE integration
- **Phase 3**: Control flow analysis (if-statements, early returns)
- **Phase 4**: Expression tracking through assignments
- **Phase 5**: Full dataflow analysis

## License

MIT
