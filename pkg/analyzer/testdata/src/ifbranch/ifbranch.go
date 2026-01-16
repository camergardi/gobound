package ifbranch

// Test if-branch fact propagation.
// Inside `if x != nil { ... }`, x should be known to satisfy != nil.
// After `if x == nil { return }`, x should be known to satisfy != nil.

// requires: x != nil
func useNonNil(x *int) {}

// requires: x > 0
func needsPositive(x int) {}

// Test basic if x != nil branch
func testIfNil(x *int) {
	if x != nil {
		useNonNil(x) // OK - inside if x != nil
	}
	useNonNil(x) // want "cannot prove constraint: x != nil"
}

// Test early return pattern: if x == nil { return }
func testEarlyReturn(x *int) {
	if x == nil {
		return
	}
	useNonNil(x) // OK - after early return on nil
}

// Test numeric constraint with if x > 0
func testIfNumeric(x int) {
	if x > 0 {
		needsPositive(x) // OK - inside if x > 0
	}
	needsPositive(x) // want "cannot prove constraint: x > 0"
}

// Test early exit with panic
func testIfNilWithPanic(x *int) {
	if x == nil {
		panic("nil pointer")
	}
	useNonNil(x) // OK - after panic on nil
}

// Test nested if statements
func testNestedIf(x *int, y *int) {
	if x != nil {
		if y != nil {
			useNonNil(x) // OK - x is non-nil in outer if
			useNonNil(y) // OK - y is non-nil in inner if
		}
		useNonNil(x) // OK - x is still non-nil
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

// Test that fact doesn't leak outside if-body
func testFactDoesNotLeak(x *int) {
	if x != nil {
		useNonNil(x) // OK
	}
	useNonNil(x) // want "cannot prove constraint: x != nil"
}

// Test early return with continue in loop
func testEarlyReturnContinue(items []*int) {
	for _, x := range items {
		if x == nil {
			continue
		}
		useNonNil(x) // OK - after continue on nil
	}
}

// Test early return with break in loop
func testEarlyReturnBreak(items []*int) {
	for _, x := range items {
		if x == nil {
			break
		}
		useNonNil(x) // OK - after break on nil
	}
}

// Test that checking a different variable doesn't help
func testDifferentVariable(x *int, y *int) {
	if y != nil {
		useNonNil(y) // OK - y is non-nil
		useNonNil(x) // want "cannot prove constraint: x != nil"
	}
}

// Test multiple early returns
func testMultipleEarlyReturns(x *int, y *int) {
	if x == nil {
		return
	}
	if y == nil {
		return
	}
	useNonNil(x) // OK - after both checks
	useNonNil(y) // OK - after both checks
}

// Test that the inverted early return pattern works (if x != nil { return })
func testInvertedEarlyReturn(x *int) {
	if x != nil {
		return // Early return when non-nil
	}
	// After this, x is known to be nil, which doesn't help for non-nil constraints
	// but shouldn't cause false positives
}

// Test numeric comparison with zero
func testNumericZero(x int) {
	if x > 0 {
		needsPositive(x) // OK
	}
}

// ===========================================================================
// EDGE CASES: Reversed comparisons
// ===========================================================================

// Test reversed comparison: nil != x
func testReversedNilCheck(x *int) {
	if nil != x {
		useNonNil(x) // OK - same as x != nil
	}
	useNonNil(x) // want "cannot prove constraint: x != nil"
}

// Test reversed comparison for early return: nil == x
func testReversedNilEarlyReturn(x *int) {
	if nil == x {
		return
	}
	useNonNil(x) // OK - same as if x == nil { return }
}

// ===========================================================================
// EDGE CASES: Else branches
// ===========================================================================

// Test else branch gets negated fact
func testElseBranch(x *int) {
	if x == nil {
		// In this branch, x is nil - can't use useNonNil
	} else {
		useNonNil(x) // OK - in else branch of x == nil, so x != nil
	}
}

// Test if-else with != nil
func testIfElseNotNil(x *int) {
	if x != nil {
		useNonNil(x) // OK - x != nil in if body
	} else {
		// In else, x == nil
	}
	useNonNil(x) // want "cannot prove constraint: x != nil"
}

// ===========================================================================
// EDGE CASES: Numeric comparisons (various operators)
// ===========================================================================

// requires: x >= 0
func needsNonNegative(x int) {}

// requires: x < 100
func needsLessThan100(x int) {}

// requires: x <= 50
func needsAtMost50(x int) {}

// requires: x == 42
func needsExactly42(x int) {}

func testNumericLessThan(x int) {
	if x < 100 {
		needsLessThan100(x) // OK - inside if x < 100
	}
	needsLessThan100(x) // want "cannot prove constraint: x < 100"
}

func testNumericGreaterEqual(x int) {
	if x >= 0 {
		needsNonNegative(x) // OK - inside if x >= 0
	}
	needsNonNegative(x) // want "cannot prove constraint: x >= 0"
}

func testNumericLessEqual(x int) {
	if x <= 50 {
		needsAtMost50(x) // OK - inside if x <= 50
	}
	needsAtMost50(x) // want "cannot prove constraint: x <= 50"
}

func testNumericEquals(x int) {
	if x == 42 {
		needsExactly42(x) // OK - inside if x == 42
	}
	needsExactly42(x) // want "cannot prove constraint: x == 42"
}

// ===========================================================================
// EDGE CASES: Slice, map, channel nil checks
// ===========================================================================

// requires: s != nil
func useSlice(s []int) {}

// requires: m != nil
func useMap(m map[string]int) {}

// requires: ch != nil
func useChan(ch chan int) {}

func testSliceNilCheck(s []int) {
	if s != nil {
		useSlice(s) // OK - inside if s != nil
	}
	useSlice(s) // want "cannot prove constraint: s != nil"
}

func testMapNilCheck(m map[string]int) {
	if m != nil {
		useMap(m) // OK - inside if m != nil
	}
	useMap(m) // want "cannot prove constraint: m != nil"
}

func testChanNilCheck(ch chan int) {
	if ch != nil {
		useChan(ch) // OK - inside if ch != nil
	}
	useChan(ch) // want "cannot prove constraint: ch != nil"
}

// ===========================================================================
// EDGE CASES: Interface nil checks
// ===========================================================================

type Doer interface {
	Do()
}

// requires: d != nil
func useDoer(d Doer) {}

func testInterfaceNilCheck(d Doer) {
	if d != nil {
		useDoer(d) // OK - inside if d != nil
	}
	useDoer(d) // want "cannot prove constraint: d != nil"
}

// ===========================================================================
// EDGE CASES: Function pointer nil checks
// ===========================================================================

// requires: fn != nil
func useFuncPtr(fn func()) {}

func testFuncPtrNilCheck(fn func()) {
	if fn != nil {
		useFuncPtr(fn) // OK - inside if fn != nil
	}
	useFuncPtr(fn) // want "cannot prove constraint: fn != nil"
}

// ===========================================================================
// EDGE CASES: Chained if-else-if
// ===========================================================================

func testChainedIfElseIf(x *int, y *int) {
	if x != nil {
		useNonNil(x) // OK
	} else if y != nil {
		useNonNil(y) // OK - in else-if y != nil
		useNonNil(x) // want "cannot prove constraint: x != nil"
	} else {
		useNonNil(x) // want "cannot prove constraint: x != nil"
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

// ===========================================================================
// EDGE CASES: Multiple sequential if checks
// ===========================================================================

func testSequentialIfChecks(a, b, c *int) {
	if a == nil {
		return
	}
	// a is now known non-nil
	useNonNil(a) // OK
	useNonNil(b) // want "cannot prove constraint: x != nil"

	if b == nil {
		return
	}
	// a and b are now known non-nil
	useNonNil(a) // OK
	useNonNil(b) // OK
	useNonNil(c) // want "cannot prove constraint: x != nil"

	if c == nil {
		return
	}
	// all three are known non-nil
	useNonNil(a) // OK
	useNonNil(b) // OK
	useNonNil(c) // OK
}

// ===========================================================================
// EDGE CASES: If with initialization
// ===========================================================================

func getPtr() *int { return nil }

func testIfWithInit() {
	if x := getPtr(); x != nil {
		useNonNil(x) // OK - x != nil in this branch
	}
}

func testIfWithInitEarlyReturn() {
	x := getPtr()
	if x == nil {
		return
	}
	useNonNil(x) // OK - after early return
}

// ===========================================================================
// EDGE CASES: Pointer to pointer
// ===========================================================================

// requires: pp != nil
func usePtrPtr(pp **int) {}

func testPtrToPtrNilCheck(pp **int) {
	if pp != nil {
		usePtrPtr(pp) // OK - pp != nil
	}
	usePtrPtr(pp) // want "cannot prove constraint: pp != nil"
}

// ===========================================================================
// EDGE CASES: String comparisons
// ===========================================================================

// requires: s != ""
func useNonEmptyString(s string) {}

// requires: s == "hello"
func useHelloString(s string) {}

func testStringNotEmpty(s string) {
	if s != "" {
		useNonEmptyString(s) // OK - inside if s != ""
	}
	useNonEmptyString(s) // want `cannot prove constraint: s != ""`
}

func testStringEquals(s string) {
	if s == "hello" {
		useHelloString(s) // OK - inside if s == "hello"
	}
	useHelloString(s) // want `cannot prove constraint: s == "hello"`
}

// ===========================================================================
// EDGE CASES: Early exits with different statements
// ===========================================================================

func testEarlyExitWithLog(x *int) {
	if x == nil {
		panic("x is nil") // panic is early exit
	}
	useNonNil(x) // OK - after panic
}

// ===========================================================================
// EDGE CASES: Deeply nested conditions
// ===========================================================================

func testDeeplyNested(a, b, c, d *int) {
	if a != nil {
		if b != nil {
			if c != nil {
				if d != nil {
					useNonNil(a) // OK
					useNonNil(b) // OK
					useNonNil(c) // OK
					useNonNil(d) // OK
				}
				useNonNil(a) // OK
				useNonNil(b) // OK
				useNonNil(c) // OK
				useNonNil(d) // want "cannot prove constraint: x != nil"
			}
		}
	}
}

// ===========================================================================
// EDGE CASES: Fact scope boundary - immediately after closing brace
// ===========================================================================

func testFactScopeBoundary(x *int) {
	if x != nil {
		useNonNil(x) // OK
	} // <- fact ends here
	useNonNil(x) // want "cannot prove constraint: x != nil"
}

// ===========================================================================
// EDGE CASES: Boolean variable (can't track through assignments yet)
// ===========================================================================

func testBooleanCheck(x *int) {
	isNonNil := x != nil
	if isNonNil {
		// This is harder to track - requires assignment tracking of booleans
		// For now, this should still warn
		useNonNil(x) // want "cannot prove constraint: x != nil"
	}
}

// ===========================================================================
// EDGE CASES: And conditions (&&)
// ===========================================================================

func testAndConditionBothNonNil(x, y *int) {
	if x != nil && y != nil {
		// Both x and y are known non-nil (would require && handling)
		// Currently we don't parse compound conditions, so this warns
		useNonNil(x) // want "cannot prove constraint: x != nil"
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

func testAndConditionMixed(x *int, n int) {
	if x != nil && n > 0 {
		// x is non-nil and n > 0 (would require && handling)
		useNonNil(x)    // want "cannot prove constraint: x != nil"
		needsPositive(n) // want "cannot prove constraint: x > 0"
	}
}

// ===========================================================================
// EDGE CASES: Or conditions in if (should NOT satisfy constraint)
// ===========================================================================

func testOrCondition(x, y *int) {
	if x != nil || y != nil {
		// Neither x nor y is guaranteed non-nil
		// At least one is non-nil, but we don't know which
		useNonNil(x) // want "cannot prove constraint: x != nil"
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

func testOrConditionNumeric(a, b int) {
	if a > 0 || b > 0 {
		// Neither is guaranteed positive
		needsPositive(a) // want "cannot prove constraint: x > 0"
		needsPositive(b) // want "cannot prove constraint: x > 0"
	}
}

// ===========================================================================
// EDGE CASES: Negative numeric check
// ===========================================================================

// requires: x < 0
func needsNegative(x int) {}

func testNegativeCheck(x int) {
	if x < 0 {
		needsNegative(x) // OK - inside if x < 0
	}
	needsNegative(x) // want "cannot prove constraint: x < 0"
}
