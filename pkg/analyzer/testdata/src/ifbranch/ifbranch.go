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
