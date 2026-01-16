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
gobound ./...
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

gobound uses the `golang.org/x/tools/go/analysis` framework, making it compatible with `go vet` and standard Go tooling.

```bash
# Check all Go files recursively
gobound ./...

# Check a specific package
gobound ./pkg/...

# Check specific files
gobound file1.go file2.go

# Output as JSON (for CI/tooling)
gobound -json ./...

# Show context lines around errors
gobound -c 2 ./...

# Use with go vet
go vet -vettool=$(which gobound) ./...
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | No constraint violations |
| 1 | Constraint violations found |

### Flags

| Flag | Description |
|------|-------------|
| `-json` | Output diagnostics in JSON format |
| `-c N` | Display offending line with N context lines |
| `-fix` | Apply suggested fixes (if any) |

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

## IDE Integration

gobound integrates with IDEs through `go vet`:

```bash
go vet -vettool=$(which gobound) ./...
```

See [docs/ide-integration.md](docs/ide-integration.md) for detailed setup instructions for:
- VS Code with gopls
- GoLand / JetBrains IDEs
- Neovim with nvim-lspconfig
- Emacs with lsp-mode
- CI/CD pipelines (GitHub Actions, GitLab CI)

## More Examples

See [docs/EXAMPLES.md](docs/EXAMPLES.md) for comprehensive examples including:
- Non-nil expression recognition
- Return constraint propagation
- Error handling patterns
- Assignment tracking
- Compound constraints
- Method receiver constraints
- len() constraints

Run the example files:
```bash
gobound ./examples/basic/...
gobound ./examples/advanced/...
```

## Roadmap

See [docs/ROADMAP.md](docs/ROADMAP.md) for detailed implementation status.

**Current Status (v1.0):**
- ✅ Basic constraint checking (requires, returns, assumes)
- ✅ Literal value verification
- ✅ Assignment tracking
- ✅ Non-nil expression recognition
- ✅ Return constraint propagation
- ✅ Error-path awareness
- ✅ Compound constraints (&&, ||)
- ✅ Method receiver constraints
- ✅ len() constraint verification
- ✅ Auto-fix suggestions
- ✅ IDE integration via go/analysis

**Planned for v2.0:**
- Map existence checks (`v, ok := m[k]`)
- Type assertion tracking
- Standard library knowledge
- Cross-package constraints

## License

MIT
