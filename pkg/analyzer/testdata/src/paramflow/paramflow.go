package paramflow

// Test parameter constraint propagation.
// When a function has a requires constraint on a parameter,
// that fact should propagate to calls within the function body.

// requires: x != nil
func inner(x *int) {}

// requires: p != nil
func outer(p *int) {
	inner(p) // OK - p is constrained by outer's requires
}

func unconstrained(p *int) {
	inner(p) // want "cannot prove constraint: x != nil"
}

// requires: a > 0
func needsPositive(a int) {}

// requires: x > 0
func numericOuter(x int) {
	needsPositive(x) // OK - x > 0 from requires
}

func numericUnconstrained(x int) {
	needsPositive(x) // want "cannot prove constraint: a > 0"
}

// requires: s != ""
func needsNonEmpty(s string) {}

// requires: name != ""
func stringOuter(name string) {
	needsNonEmpty(name) // OK - name != "" from requires
}

func stringUnconstrained(name string) {
	needsNonEmpty(name) // want `cannot prove constraint: s != ""`
}

// Test receiver constraint propagation
type Config struct{}

// requires: c != nil
func (c *Config) Validate() {}

// requires: c != nil
func (c *Config) Process() {
	c.Validate() // OK - c is constrained by Process's requires
}

// Test multiple parameters
// requires: a != nil
// requires: b != nil
func takesTwo(a, b *int) {}

// requires: x != nil
// requires: y != nil
func passesBoth(x, y *int) {
	takesTwo(x, y) // OK - both constrained
}

// requires: x != nil
func passesOnlyFirst(x *int, y *int) {
	takesTwo(x, y) // want "cannot prove constraint: b != nil"
}

// Test that weaker constraints don't satisfy stronger ones
// requires: x >= 0
func needsNonNegative(x int) {}

// requires: n >= 0
func hasNonNegative(n int) {
	needsNonNegative(n) // OK - same constraint
	needsPositive(n)    // want "cannot prove constraint: a > 0"
}
