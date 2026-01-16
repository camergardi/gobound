package returnprop

// Test return constraint propagation: when a function has return constraints,
// variables assigned from that function should have those constraints as facts.

type Config struct {
	Name string
}

// requires: cfg != nil
func UseConfig(cfg *Config) {}

// requires: ptr != nil
func UsePtr(ptr *int) {}

// returns: result != nil
func NewConfig() *Config {
	return &Config{} // OK - returns non-nil
}

// returns: result != nil
func NewInt() *int {
	x := 5
	return &x // OK - returns non-nil
}

// returns: result > 0
func GetPositive() int {
	return 5 // OK
}

// requires: x > 0
func NeedsPositive(x int) {}

// Test that return constraints propagate to assigned variables
func TestReturnPropagation() {
	cfg := NewConfig()
	UseConfig(cfg) // OK - NewConfig guarantees result != nil

	ptr := NewInt()
	UsePtr(ptr) // OK - NewInt guarantees result != nil
}

// Test that numeric return constraints propagate
func TestNumericReturnPropagation() {
	x := GetPositive()
	NeedsPositive(x) // OK - GetPositive guarantees result > 0
}

// Test that return constraints DON'T propagate from functions without constraints
func TestNoConstraintsNoFacts() {
	cfg := getUnknownConfig()
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

func getUnknownConfig() *Config { return nil }

// Test that blank identifier assignments don't cause issues
func TestBlankIdentifier() {
	_ = NewConfig()
	// No crash, no issues
}

// Test chained calls (the result of one function passed to another)
func TestChainedCall() {
	UseConfig(NewConfig()) // OK - NewConfig result is non-nil
}
