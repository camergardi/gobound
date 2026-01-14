package testdata

// requires: x > 0
func needsPositive(x int) {}

// requires: ptr != nil
func needsNonNil(ptr *int) {}

// requires: s != ""
func needsNonEmpty(s string) {}

// returns: result >= 0
func absolute(x int) int {
	if x < 0 {
		return -1 // This violates result >= 0
	}
	return x
}

// returns: result > 0
func alwaysPositive() int {
	return 5 // This satisfies result > 0
}

// returns: result > 0
func violatesReturn() int {
	return -1 // This violates result > 0
}

func testViolations() {
	needsPositive(5)  // PASS
	needsPositive(-1) // ERROR: -1 does not satisfy x > 0
	needsPositive(0)  // ERROR: 0 does not satisfy x > 0

	// unknown := getInt()
	// needsPositive(unknown)  // WARNING: cannot prove unknown > 0

	needsNonNil(nil) // ERROR

	needsNonEmpty("") // ERROR
}

func testAssumes() {
	var val int
	val = 10
	// assumes: val > 0
	needsPositive(val) // PASS because of assumes
}
