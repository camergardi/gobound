package examples

// Basic Constraints - Introduction to gobound
//
// This example shows the fundamental constraint types:
// - requires: preconditions the caller must satisfy
// - returns: postconditions the function guarantees
// - assumes: inline assertions for the analyzer

// requires: x > 0
// requires: y > 0
// returns: result > 0
func Multiply(x, y int) int {
	return x * y
}

// requires: divisor != 0
func SafeDivide(dividend, divisor int) int {
	return dividend / divisor
}

// requires: name != ""
func Greet(name string) string {
	return "Hello, " + name
}

func TestBasicConstraints() {
	// These satisfy the constraints
	Multiply(5, 3)      // OK: 5 > 0 && 3 > 0
	SafeDivide(10, 2)   // OK: 2 != 0
	Greet("World")      // OK: "World" != ""

	// These violate the constraints
	Multiply(-1, 5)     // want "constraint violated: x > 0"
	Multiply(5, 0)      // want "constraint violated: y > 0"
	SafeDivide(10, 0)   // want "constraint violated: divisor != 0"
	Greet("")           // want "constraint violated: name != \"\""
}
