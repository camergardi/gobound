# Basic Example

This example demonstrates gobound constraint annotations.

## Files

- `main.go` - Example Go code with various constraint annotations

## Constraints Used

### Preconditions (`requires`)

```go
// requires: b != 0
func divide(a, b int) int { ... }

// requires: x > 0
// requires: name != ""
func process(x int, name string) { ... }
```

### Postconditions (`returns`)

```go
// returns: result >= 0
func divide(a, b int) int { ... }

// returns: cfg != nil
func fetchConfig() *Config { ... }
```

### Inline Assertions (`assumes`)

```go
cfg := fetchConfig()
// assumes: cfg != nil
fmt.Println(cfg.Value)
```

## Running the Example

From the repository root:

```bash
gobound check ./examples/basic/
```

Expected output:

```
examples/basic/main.go:39:2: error: constraint violated: x > 0 (argument is literal -1)
examples/basic/main.go:42:21: error: constraint violated: b != 0 (argument is literal 0)
```

The tool correctly identifies:
1. Line 39: Calling `process(-1, "negative")` violates `x > 0`
2. Line 42: Calling `divide(10, 0)` violates `b != 0`

## Exit Code

The command will exit with code 2 (errors found).
