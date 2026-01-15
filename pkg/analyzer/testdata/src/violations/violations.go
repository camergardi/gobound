package violations

// requires: x > 0
func NeedsPositive(x int) {}

// requires: x >= 0
func NeedsNonNegative(x int) {}

// requires: x < 100
func NeedsUnder100(x int) {}

// requires: x <= 100
func NeedsAtMost100(x int) {}

// requires: x == 5
func NeedsExactly5(x int) {}

// requires: x != 0
func NeedsNonZero(x int) {}

// requires: s != ""
func NeedsNonEmpty(s string) {}

// requires: ptr != nil
func NeedsNonNil(ptr *int) {}

func TestPositiveViolations() {
	NeedsPositive(5)  // OK
	NeedsPositive(1)  // OK
	NeedsPositive(0)  // want "constraint violated: x > 0"
	NeedsPositive(-1) // want "constraint violated: x > 0"
	NeedsPositive(-5) // want "constraint violated: x > 0"
}

func TestNonNegativeViolations() {
	NeedsNonNegative(5)  // OK
	NeedsNonNegative(0)  // OK
	NeedsNonNegative(-1) // want "constraint violated: x >= 0"
}

func TestUnder100Violations() {
	NeedsUnder100(50)  // OK
	NeedsUnder100(99)  // OK
	NeedsUnder100(100) // want "constraint violated: x < 100"
	NeedsUnder100(101) // want "constraint violated: x < 100"
}

func TestAtMost100Violations() {
	NeedsAtMost100(50)  // OK
	NeedsAtMost100(100) // OK
	NeedsAtMost100(101) // want "constraint violated: x <= 100"
}

func TestExactly5Violations() {
	NeedsExactly5(5) // OK
	NeedsExactly5(4) // want "constraint violated: x == 5"
	NeedsExactly5(6) // want "constraint violated: x == 5"
}

func TestNonZeroViolations() {
	NeedsNonZero(5)  // OK
	NeedsNonZero(-1) // OK
	NeedsNonZero(0)  // want "constraint violated: x != 0"
}

func TestStringViolations() {
	NeedsNonEmpty("hello") // OK
	NeedsNonEmpty("x")     // OK
	NeedsNonEmpty("")      // want `constraint violated: s != ""`
}

func TestNilViolations() {
	x := 5
	NeedsNonNil(&x)  // OK
	NeedsNonNil(nil) // want "constraint violated: ptr != nil"
}

func TestUnknownVariables() {
	a := getUnknownInt()
	s := getUnknownString()
	p := getUnknownPtr()

	NeedsPositive(a)  // want "cannot prove constraint: x > 0"
	NeedsNonEmpty(s)  // want `cannot prove constraint: s != ""`
	NeedsNonNil(p)    // want "cannot prove constraint: ptr != nil"
}

func getUnknownInt() int       { return 1 }
func getUnknownString() string { return "x" }
func getUnknownPtr() *int      { return nil }
