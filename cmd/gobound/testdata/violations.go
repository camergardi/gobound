package testdata

// requires: x > 0
func needsPositive(x int) {}

func testViolations() {
	needsPositive(-1) // ERROR: -1 does not satisfy x > 0
}
