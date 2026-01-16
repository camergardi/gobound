package testdata

// requires: x > 0
func needsPositive(x int) {}

// requires: s != ""
func needsNonEmpty(s string) {}

func testIgnoreNext() {
	// gobound:ignore-next 3
	needsPositive(-1) // line 1 - ignored
	needsPositive(-2) // line 2 - ignored
	needsPositive(-3) // line 3 - ignored
	needsPositive(-4) // line 4 - NOT ignored (should produce diagnostic)
}

func testIgnoreNextMultiple() {
	// gobound:ignore-next 2
	needsNonEmpty("")    // line 1 - ignored
	needsPositive(-100)  // line 2 - ignored
	needsNonEmpty("")    // line 3 - NOT ignored (should produce diagnostic)
}
