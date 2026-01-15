package testdata

// requires: x > 0
func requiresPositive(x int) {}

func testWarnings() {
	val := getUnknown()
	requiresPositive(val) // WARNING: cannot prove val > 0
}

func getUnknown() int {
	return 42
}
