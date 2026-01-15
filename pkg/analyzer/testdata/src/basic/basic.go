package basic

// requires: x > 0
func NeedsPositive(x int) {}

// requires: s != ""
func NeedsNonEmpty(s string) {}

// requires: ptr != nil
func NeedsNonNil(ptr *int) {}

// returns: result >= 0
func ReturnsNonNegative() (result int) {
	return 5 // OK
}

// returns: result > 0
func BadReturn() (result int) {
	return -1 // want "return violates constraint: result > 0"
}

func TestLiteralViolations() {
	NeedsPositive(5)  // OK
	NeedsPositive(-1) // want "constraint violated: x > 0"
	NeedsPositive(0)  // want "constraint violated: x > 0"

	NeedsNonEmpty("hello") // OK
	NeedsNonEmpty("")      // want `constraint violated: s != ""`
}

func TestNilViolations() {
	var p *int
	NeedsNonNil(p)   // want "cannot prove constraint: ptr != nil"
	NeedsNonNil(nil) // want "constraint violated: ptr != nil"

	x := 5
	NeedsNonNil(&x) // OK - &x is non-nil
}

func TestUnknownVariable() {
	x := getUnknown()
	NeedsPositive(x) // want "cannot prove constraint: x > 0"
}

// requires: x > 0
func TestAssumes() {
	val := getUnknown()
	// assumes: val > 0
	NeedsPositive(val) // OK - assumes provides proof
}

func getUnknown() int { return 1 }
