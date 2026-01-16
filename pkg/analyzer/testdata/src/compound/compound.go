package compound

// Test compound condition fact tracking.
// For `if x != nil && y != nil { }`, both x and y should be known non-nil inside.
// For `if x == nil || y == nil { return }`, both should be known non-nil after.

// requires: x != nil
func useNonNil(x *int) {}

// requires: n > 0
func needsPositive(n int) {}

// ===========================================================================
// AND (&&) CONDITIONS - Facts for both sides in the if-body
// ===========================================================================

// Test basic AND with two nil checks
func testAndBothNonNil(x, y *int) {
	if x != nil && y != nil {
		useNonNil(x) // OK - x != nil inside && block
		useNonNil(y) // OK - y != nil inside && block
	}
	useNonNil(x) // want "cannot prove constraint: x != nil"
	useNonNil(y) // want "cannot prove constraint: x != nil"
}

// Test AND with mixed types
func testAndMixed(x *int, n int) {
	if x != nil && n > 0 {
		useNonNil(x)    // OK - x != nil inside && block
		needsPositive(n) // OK - n > 0 inside && block
	}
}

// Test AND with three conditions
func testTripleAnd(a, b, c *int) {
	if a != nil && b != nil && c != nil {
		useNonNil(a) // OK - all three are non-nil
		useNonNil(b) // OK
		useNonNil(c) // OK
	}
}

// Test AND with numeric comparisons
func testAndNumeric(x, y int) {
	if x > 0 && y > 0 {
		needsPositive(x) // OK - x > 0
		needsPositive(y) // OK - y > 0
	}
}

// ===========================================================================
// OR (||) CONDITIONS - Cannot assert either side in if-body
// ===========================================================================

// Test OR cannot prove either side
func testOrCannotProve(x, y *int) {
	if x != nil || y != nil {
		// At least one is non-nil, but we don't know which
		useNonNil(x) // want "cannot prove constraint: x != nil"
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

// Test OR with numeric
func testOrNumericCannotProve(a, b int) {
	if a > 0 || b > 0 {
		// At least one is positive, but we don't know which
		needsPositive(a) // want "cannot prove constraint: n > 0"
		needsPositive(b) // want "cannot prove constraint: n > 0"
	}
}

// ===========================================================================
// EARLY RETURN WITH OR - De Morgan's law applies
// ===========================================================================

// Test OR early return (De Morgan: !(A || B) = !A && !B)
func testOrEarlyReturn(x, y *int) {
	if x == nil || y == nil {
		return
	}
	// After: !(x == nil || y == nil) = x != nil && y != nil
	useNonNil(x) // OK - De Morgan's law
	useNonNil(y) // OK - De Morgan's law
}

// Test OR early return with three conditions
func testTripleOrEarlyReturn(a, b, c *int) {
	if a == nil || b == nil || c == nil {
		return
	}
	// All three must be non-nil
	useNonNil(a) // OK
	useNonNil(b) // OK
	useNonNil(c) // OK
}

// Test OR early return with panic
func testOrEarlyReturnPanic(x, y *int) {
	if x == nil || y == nil {
		panic("nil pointer")
	}
	useNonNil(x) // OK
	useNonNil(y) // OK
}

// Test OR early return with continue in loop
func testOrEarlyReturnContinue(items [][2]*int) {
	for _, pair := range items {
		x, y := pair[0], pair[1]
		if x == nil || y == nil {
			continue
		}
		useNonNil(x) // OK
		useNonNil(y) // OK
	}
}

// ===========================================================================
// EARLY RETURN WITH AND - Cannot assert anything after
// ===========================================================================

// Test AND early return (can't assert anything - one could be false)
func testAndEarlyReturnCannotProve(x, y *int) {
	if x != nil && y != nil {
		return
	}
	// After: !(x != nil && y != nil) = x == nil || y == nil
	// We can't assert either is non-nil
	useNonNil(x) // want "cannot prove constraint: x != nil"
	useNonNil(y) // want "cannot prove constraint: x != nil"
}

// ===========================================================================
// ELSE BRANCH WITH OR - Both negated facts hold
// ===========================================================================

// Test OR else branch (De Morgan applies to else)
func testOrElseBranch(x, y *int) {
	if x != nil || y != nil {
		// Can't assert either
	} else {
		// Neither is non-nil, both are nil
		// This is less useful but correct - can't use useNonNil here
	}
}

// ===========================================================================
// ELSE BRANCH WITH AND - Cannot assert anything
// ===========================================================================

// Test AND else branch (can't assert negation of either)
func testAndElseBranch(x, y *int) {
	if x != nil && y != nil {
		useNonNil(x) // OK
		useNonNil(y) // OK
	} else {
		// At least one is nil, but we don't know which
		useNonNil(x) // want "cannot prove constraint: x != nil"
		useNonNil(y) // want "cannot prove constraint: x != nil"
	}
}

// ===========================================================================
// MIXED PATTERNS
// ===========================================================================

// Test condition that's neither simple AND nor simple OR
func testMixedConditions(x, y *int) {
	// This is (A && B) - a simple AND
	if x != nil && y != nil {
		useNonNil(x) // OK
		useNonNil(y) // OK
	}
}

// Test sequential ORs vs sequential ANDs
func testSequentialChecks(a, b, c *int) {
	if a == nil || b == nil {
		return
	}
	// a and b are non-nil
	useNonNil(a) // OK
	useNonNil(b) // OK
	useNonNil(c) // want "cannot prove constraint: x != nil"

	if c == nil {
		return
	}
	useNonNil(c) // OK
}

// ===========================================================================
// EDGE CASES
// ===========================================================================

// Test parenthesized conditions
func testParenthesized(x, y *int) {
	if (x != nil) && (y != nil) {
		useNonNil(x) // OK
		useNonNil(y) // OK
	}
}

// Test deeply nested AND
func testDeeplyNestedAnd(a, b, c, d *int) {
	if a != nil && b != nil && c != nil && d != nil {
		useNonNil(a) // OK
		useNonNil(b) // OK
		useNonNil(c) // OK
		useNonNil(d) // OK
	}
}

// Test deeply nested OR early return
func testDeeplyNestedOrEarlyReturn(a, b, c, d *int) {
	if a == nil || b == nil || c == nil || d == nil {
		return
	}
	useNonNil(a) // OK
	useNonNil(b) // OK
	useNonNil(c) // OK
	useNonNil(d) // OK
}
