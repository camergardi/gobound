package assignments

// Test assignment tracking: when a variable is assigned a literal value,
// that value should be used for constraint checking at later call sites.

// requires: x > 0
func NeedsPositive(x int) {}

// requires: x >= 0
func NeedsNonNegative(x int) {}

// requires: x < 0
func NeedsNegative(x int) {}

// Test that literal assignments are tracked and used for constraint checking
func TestLiteralAssignmentTracking() {
	x := 5
	NeedsPositive(x) // OK - x == 5, and 5 > 0

	y := -1
	NeedsPositive(y) // want "constraint violated: x > 0"

	z := 0
	NeedsPositive(z)     // want "constraint violated: x > 0"
	NeedsNonNegative(z) // OK - z == 0, and 0 >= 0
}

// Test that reassignments are tracked (latest value is used)
func TestReassignment() {
	x := -5
	NeedsPositive(x) // want "constraint violated: x > 0"

	x = 10
	NeedsPositive(x) // OK - x was reassigned to 10
}

// Test negative numbers
func TestNegativeAssignment() {
	x := -10
	NeedsNegative(x) // OK - x == -10, and -10 < 0

	y := 5
	NeedsNegative(y) // want "constraint violated: x < 0"
}

// Test zero edge cases
func TestZeroAssignment() {
	x := 0
	NeedsNonNegative(x) // OK - 0 >= 0
	NeedsPositive(x)    // want "constraint violated: x > 0"
}

// Test that function call assignments are NOT tracked as literal values
// (they should produce "cannot prove" not "violated")
func TestFunctionCallNotTracked() {
	x := getUnknown()
	NeedsPositive(x) // want "cannot prove constraint: x > 0"
}

func getUnknown() int { return 1 }
