package suggestedfix

// requires: x > 0
func NeedsPositive(x int) {}

// requires: ptr != nil
func NeedsNonNil(ptr *int) {}

// returns: result > 0
func ReturnsPositive() (result int) {
	val := getUnknown()
	return val // want "cannot prove return constraint: result > 0"
}

func TestCannotProve() {
	x := getUnknown()
	NeedsPositive(x) // want "cannot prove constraint: x > 0"

	p := getUnknownPtr()
	NeedsNonNil(p) // want "cannot prove constraint: ptr != nil"
}

func getUnknown() int    { return 1 }
func getUnknownPtr() *int { return nil }
