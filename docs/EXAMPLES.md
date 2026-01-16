# gobound Examples

This document provides comprehensive examples of gobound's constraint annotation system.

## Quick Start

```go
// requires: divisor != 0
func safeDivide(dividend, divisor int) int {
    return dividend / divisor
}

func main() {
    safeDivide(10, 2)  // PASS: 2 != 0
    safeDivide(10, 0)  // ERROR: constraint violated: divisor != 0
}
```

Run gobound:
```bash
gobound ./...
# or
go vet -vettool=$(which gobound) ./...
```

---

## Constraint Keywords

### `requires` - Preconditions

Defines what must be true when calling a function (caller's responsibility).

```go
// requires: x > 0
// requires: name != ""
func process(x int, name string) {
    // function can assume x > 0 and name != ""
}
```

### `returns` - Postconditions

Defines what the function guarantees about its return values.

```go
// returns: result >= 0
func absolute(x int) int {
    if x < 0 {
        return -x
    }
    return x
}

// returns: cfg != nil
func newConfig() *Config {
    return &Config{}
}
```

### `assumes` - Inline Assertions

Tells gobound to trust a fact at a specific point in code.

```go
func process(data interface{}) {
    // External validation happened
    // assumes: data != nil
    useData(data)  // PASS: assumed valid
}
```

---

## Example Results

Running gobound on `examples/basic/main.go`:

```
$ gobound ./examples/basic/...

/examples/basic/main.go:114:2: constraint violated: divisor != 0 in call safeDivide(10, 0)
/examples/basic/main.go:115:2: constraint violated: name != "" in call greet("")
/examples/basic/main.go:116:2: constraint violated: data != nil in call processData(nil)
/examples/basic/main.go:120:2: constraint violated: divisor != 0 in call safeDivide(10, x)
/examples/basic/main.go:128:2: cannot prove constraint: divisor != 0 in call safeDivide(10, unknownValue)
/examples/basic/main.go:129:2: cannot prove constraint: data != nil in call processData(maybeNil)
```

**Explanation:**
- Lines 114-116: Literal values that directly violate constraints → ERROR
- Line 120: Variable `x := 0` tracked, then used in call → ERROR
- Lines 128-129: Unknown parameters, gobound cannot prove → WARNING

---

## Feature Examples

### 1. Non-Nil Expression Recognition

gobound recognizes expressions that are always non-nil:

```go
// requires: data != nil
func processData(data []byte) {}

func examples() {
    processData([]byte("hello"))  // PASS: []byte() always non-nil
    processData(make([]byte, 10)) // PASS: make() always non-nil
    processData(&buffer)          // PASS: address-of always non-nil
    processData(new([]byte))      // PASS: new() always non-nil
    processData([]byte{1, 2, 3})  // PASS: slice literal always non-nil
}
```

### 2. Return Constraint Propagation

When a function has return constraints, callers benefit:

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

### 3. Conditional Returns with Error Handling

The common Go error handling pattern is supported:

```go
// returns: result != nil (when err == nil)
func loadData(id int) (*Data, error) {
    if id <= 0 {
        return nil, errors.New("invalid id")
    }
    return &Data{}, nil
}

// requires: d != nil
func process(d *Data) {}

func main() {
    data, err := loadData(1)
    if err != nil {
        return  // Exit on error
    }
    process(data)  // PASS: after error check, data != nil
}
```

### 4. Assignment Tracking

gobound tracks variable assignments:

```go
// requires: x > 0
func needsPositive(x int) {}

func main() {
    x := 5
    needsPositive(x)  // PASS: x == 5, and 5 > 0

    x = -1
    needsPositive(x)  // ERROR: x == -1, and -1 < 0
}
```

### 5. Compound Constraints

Use `&&` and `||` for complex constraints:

```go
// requires: x > 0 && x < 100
func inRange(x int) {}

// requires: status == "active" || status == "pending"
func processStatus(status string) {}

func main() {
    inRange(50)              // PASS: 50 > 0 && 50 < 100
    processStatus("active")  // PASS: "active" == "active"
}
```

### 6. Method Receiver Constraints

Constrain method receivers like parameters:

```go
type Buffer struct {
    data []byte
}

// requires: b != nil
func (b *Buffer) Write(data []byte) {
    b.data = append(b.data, data...)
}

func main() {
    buf := &Buffer{}
    buf.Write([]byte("x"))  // PASS: buf is &Buffer{}, non-nil

    var nilBuf *Buffer
    nilBuf.Write([]byte("x"))  // WARNING: cannot prove nilBuf != nil
}
```

### 7. len() Constraints

Verify length constraints on literals:

```go
// requires: len(items) > 0
func first(items []int) int {
    return items[0]
}

func main() {
    first([]int{1, 2, 3})  // PASS: len is 3, 3 > 0
    first([]int{})         // ERROR: len is 0, 0 > 0 is false
}
```

---

## Ignore Directives

### Ignore Single Warning

```go
// gobound:ignore
processUnknown(value)  // No warning
```

### Ignore with Reason

```go
// gobound:ignore reason: validated by middleware
processUnknown(value)
```

### Ignore All Constraints on a Call

```go
// gobound:ignore all
riskyFunction(a, b, c)  // All constraints ignored
```

---

## Verification Levels

| Level | Meaning | Example |
|-------|---------|---------|
| **Error** | Constraint provably violated | `safeDivide(10, 0)` when `requires: divisor != 0` |
| **Warning** | Cannot prove constraint holds | `safeDivide(10, unknownVar)` |
| **Pass** | Constraint provably satisfied | `safeDivide(10, 5)` when `requires: divisor != 0` |

---

## CLI Usage

```bash
# Check all Go files
gobound ./...

# Check specific package
gobound ./pkg/...

# JSON output for tooling
gobound -json ./...

# Show context lines
gobound -c 2 ./...

# Apply auto-fixes
gobound -fix ./...

# Use with go vet
go vet -vettool=$(which gobound) ./...
```

### Exit Codes

| Code | Meaning |
|------|---------|
| 0 | No constraint violations |
| 1 | Constraint violations found |

---

## Running the Examples

```bash
# Clone the repository
git clone https://github.com/gobound/gobound
cd gobound

# Build gobound
go build ./cmd/gobound

# Run basic examples
./gobound ./examples/basic/...

# Run advanced examples
./gobound ./examples/advanced/...

# Run all examples
./gobound ./examples/...
```

---

## Best Practices

1. **Start with Critical Functions**: Add constraints to functions where violations cause panics or security issues
2. **Use `returns` for Constructors**: Document non-nil guarantees on factory functions
3. **Leverage Error Patterns**: Use conditional returns for functions that return `(T, error)`
4. **Prefer `requires` over `assumes`**: `requires` catches bugs at call sites; `assumes` just silences warnings
5. **Keep Constraints Simple**: Complex constraints are harder to verify and understand
