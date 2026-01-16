package advanced

// === VARIADIC FUNCTIONS ===

// requires: len(items) > 0
func NeedsNonEmptyVariadic(items ...int) {}

// requires: first > 0
func NeedsPositiveFirst(first int, rest ...int) {}

func TestVariadicFunctions() {
	NeedsNonEmptyVariadic(1, 2, 3) // OK - has items
	NeedsNonEmptyVariadic(1)       // OK - one item
	// Note: NeedsNonEmptyVariadic() with zero args would need special variadic handling

	NeedsPositiveFirst(5)        // OK - first is positive
	NeedsPositiveFirst(5, 1, 2)  // OK
	NeedsPositiveFirst(-1)       // want "constraint violated: first > 0"
	NeedsPositiveFirst(-1, 1, 2) // want "constraint violated: first > 0"
}

// === DEFER STATEMENTS ===

// requires: cfg != nil
func UseConfig(cfg *Config) {}

type Config struct{}

func TestDeferStatements() {
	cfg := &Config{}
	defer UseConfig(cfg) // OK - cfg is non-nil at defer

	defer UseConfig(nil) // want "constraint violated: cfg != nil"

	var nilCfg *Config
	defer UseConfig(nilCfg) // want "cannot prove constraint: cfg != nil"
}

// === GOROUTINES ===

// requires: x > 0
func NeedsPositive(x int) {}

func TestGoroutines() {
	go NeedsPositive(5)  // OK
	go NeedsPositive(-1) // want "constraint violated: x > 0"

	x := getUnknown()
	go NeedsPositive(x) // want "cannot prove constraint: x > 0"

	go func() {
		NeedsPositive(5) // OK - inside goroutine
	}()

	go func() {
		NeedsPositive(-1) // want "constraint violated: x > 0"
	}()
}

// === METHOD VALUES AND EXPRESSIONS ===

type Calculator struct{}

// requires: c != nil
func (c *Calculator) Add(a, b int) int {
	return a + b
}

func TestMethodValues() {
	calc := &Calculator{}
	_ = calc.Add(1, 2) // OK - calc is non-nil

	var nilCalc *Calculator
	_ = nilCalc.Add(1, 2) // want "cannot prove constraint: c != nil"
}

// === INTERFACE SATISFACTION ===

type Processor interface {
	Process()
}

// requires: p != nil
func RunProcessor(p Processor) {}

type MyProcessor struct{}

func (m *MyProcessor) Process() {}

func TestInterfaceSatisfaction() {
	// Direct non-nil interface value - passing &MyProcessor{} directly works
	RunProcessor(&MyProcessor{}) // OK - direct non-nil expression

	var nilP Processor
	RunProcessor(nilP) // want "cannot prove constraint: p != nil"

	RunProcessor(nil) // want "constraint violated: p != nil"

	// Variable assigned from non-nil - analyzer doesn't track through interface assignment
	var p Processor = &MyProcessor{}
	RunProcessor(p) // want "cannot prove constraint: p != nil"
}

// === COMPOSITE LITERAL VARIATIONS ===

// requires: items != nil
func NeedsSlice(items []int) {}

func TestCompositeLiterals() {
	// Slice literals
	NeedsSlice([]int{1, 2, 3}) // OK
	NeedsSlice([]int{})        // OK - empty but non-nil

	// With expressions
	x := 5
	NeedsSlice([]int{x, x + 1}) // OK - slice literal is non-nil

	// Nested composite literals
	type Pair struct{ A, B int }
	pairs := []Pair{{1, 2}, {3, 4}}
	_ = pairs
}

func getUnknown() int { return 1 }
