package edgecases

// === BOUNDARY VALUE TESTS ===

// requires: x > 0
func NeedsPositive(x int) {}

// requires: x >= 0
func NeedsNonNegative(x int) {}

// requires: x < 0
func NeedsNegative(x int) {}

func TestBoundaryValues() {
	// Zero boundary
	NeedsPositive(0)     // want "constraint violated: x > 0"
	NeedsPositive(1)     // OK - just above
	NeedsNonNegative(0)  // OK - exactly at boundary
	NeedsNonNegative(-1) // want "constraint violated: x >= 0"

	// Large numbers
	NeedsPositive(9223372036854775807)  // OK - max int64
	NeedsNegative(-9223372036854775808) // OK - min int64 (if supported)
}

// === SPECIAL LITERAL FORMATS ===

func TestHexOctalBinary() {
	NeedsPositive(0xFF)      // OK or warning - hex 255
	NeedsPositive(0o755)     // OK or warning - octal 493
	NeedsPositive(0b1010)    // OK or warning - binary 10
	NeedsPositive(1_000_000) // OK - underscore separator
}

// === NIL LITERAL EDGE CASES ===

// requires: ptr != nil
func NeedsNonNil(ptr *int) {}

// requires: ptr == nil
func NeedsNil(ptr *int) {}

func TestNilEdgeCases() {
	NeedsNonNil(nil) // want "constraint violated: ptr != nil"
	NeedsNil(nil)    // OK - nil satisfies == nil

	x := 5
	NeedsNonNil(&x) // OK
	// &x is provably non-nil, but constraint requires ptr == nil
	// Analyzer cannot prove it's nil, so reports "cannot prove"
	NeedsNil(&x) // want "cannot prove constraint: ptr == nil"
}

// === STRING LITERAL EDGE CASES ===

// requires: s != ""
func NeedsNonEmpty(s string) {}

// requires: s == ""
func NeedsEmpty(s string) {}

func TestStringEdgeCases() {
	NeedsNonEmpty("")      // want `constraint violated: s != ""`
	NeedsNonEmpty(" ")     // OK - single space is not empty
	NeedsNonEmpty("\n")    // OK - newline is not empty
	NeedsNonEmpty("\t")    // OK - tab is not empty
	NeedsNonEmpty("hello") // OK

	NeedsEmpty("")  // OK
	NeedsEmpty("x") // want `constraint violated: s == ""`
}

// === PARAMETER MISMATCH ===

// requires: a > 0
// requires: b > 0
func NeedsBothPositive(a, b int) {}

func TestParameterMismatch() {
	NeedsBothPositive(5, 5)   // OK - both positive
	NeedsBothPositive(5, -1)  // want "constraint violated: b > 0"
	NeedsBothPositive(-1, 5)  // want "constraint violated: a > 0"
	NeedsBothPositive(-1, -1) // want "constraint violated: a > 0" "constraint violated: b > 0"
}

// === RETURN VALUE TESTS ===

// returns: result > 0
func MustReturnPositive() (result int) {
	return 5 // OK
}

// returns: result > 0
func BadReturnPositive() (result int) {
	return 0 // want "return violates constraint: result > 0"
}

// returns: result != nil
func MustReturnNonNil() (result *int) {
	x := 5
	return &x // OK - &x is non-nil
}

// returns: result != nil
func BadReturnNonNil() (result *int) {
	return nil // want "return violates constraint: result != nil"
}

// Note: Empty returns with named results (like "return" in a func with named results)
// are not currently checked by the analyzer because it would require zero-value analysis.
