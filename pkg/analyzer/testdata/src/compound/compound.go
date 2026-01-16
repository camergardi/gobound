package compound

// Test compound constraints with && and ||

// requires: x > 0 && x < 100
func NeedsRange(x int) {}

// requires: x == 1 || x == 2
func NeedsOneOrTwo(x int) {}

// requires: x >= 0 && x <= 10
func NeedsInclusive(x int) {}

// requires: x < 0 || x > 100
func NeedsOutsideRange(x int) {}

// requires: x != 0 && x != -1
func NeedsNotZeroOrNegOne(x int) {}

// Test AND constraints
func TestAndConstraints() {
	// Should pass - value is in range (0, 100)
	NeedsRange(50) // OK
	NeedsRange(1)  // OK
	NeedsRange(99) // OK

	// Should fail - violates x > 0
	NeedsRange(0)  // want "constraint violated: x > 0 && x < 100"
	NeedsRange(-1) // want "constraint violated: x > 0 && x < 100"

	// Should fail - violates x < 100
	NeedsRange(100) // want "constraint violated: x > 0 && x < 100"
	NeedsRange(150) // want "constraint violated: x > 0 && x < 100"
}

func TestOrConstraints() {
	// Should pass - one of the conditions is true
	NeedsOneOrTwo(1) // OK
	NeedsOneOrTwo(2) // OK

	// Should fail - neither condition is true
	NeedsOneOrTwo(0) // want "constraint violated: x == 1 || x == 2"
	NeedsOneOrTwo(3) // want "constraint violated: x == 1 || x == 2"
}

func TestInclusiveRange() {
	// Should pass - value is in range [0, 10]
	NeedsInclusive(0)  // OK
	NeedsInclusive(5)  // OK
	NeedsInclusive(10) // OK

	// Should fail - outside range
	NeedsInclusive(-1) // want "constraint violated: x >= 0 && x <= 10"
	NeedsInclusive(11) // want "constraint violated: x >= 0 && x <= 10"
}

func TestOutsideRange() {
	// Should pass - value is outside range [0, 100]
	NeedsOutsideRange(-1)  // OK
	NeedsOutsideRange(101) // OK

	// Should fail - value is inside range [0, 100]
	NeedsOutsideRange(0)  // want "constraint violated: x < 0 || x > 100"
	NeedsOutsideRange(50) // want "constraint violated: x < 0 || x > 100"
}

func TestMultipleNotEquals() {
	// Should pass - neither 0 nor -1
	NeedsNotZeroOrNegOne(1)  // OK
	NeedsNotZeroOrNegOne(5)  // OK
	NeedsNotZeroOrNegOne(-2) // OK

	// Should fail - is 0 or -1
	NeedsNotZeroOrNegOne(0)  // want "constraint violated: x != 0 && x != -1"
	NeedsNotZeroOrNegOne(-1) // want "constraint violated: x != 0 && x != -1"
}

func TestUnknownVariables() {
	x := getUnknown()
	NeedsRange(x)     // want "cannot prove constraint: x > 0 && x < 100"
	NeedsOneOrTwo(x)  // want "cannot prove constraint: x == 1 || x == 2"
}

func getUnknown() int { return 1 }
