package parampassthrough

// Test parameter passthrough constraint inference.
// When func g(a) { h(a) } and h requires a != nil,
// gobound should infer that g implicitly requires a != nil.

// ===========================================================================
// BASE FUNCTION: Inner function with explicit constraint
// ===========================================================================

// requires: x != nil
func inner(x *int) {}

// ===========================================================================
// TEST CASE 1: Basic Inference
// outer passes p directly to inner, so outer should infer p != nil
// ===========================================================================

// No explicit requires - should infer p != nil from inner(p)
func outer(p *int) {
	inner(p) // want "cannot prove constraint: x != nil in call inner\\(p\\)"
}

func testBasic() {
	// Passing nil violates the inferred constraint
	outer(nil) // want "constraint violated: p != nil \\(inferred from outer -> inner\\)"
}

func testBasicOK() {
	var i int
	outer(&i) // OK - passing non-nil value
}

// ===========================================================================
// TEST CASE 2: Alias Handling
// When parameter is aliased before being passed, inference should still work
// ===========================================================================

func withAlias(a *int) {
	b := a   // b is an alias of parameter a
	inner(b) // want "cannot prove constraint: x != nil in call inner\\(b\\)"
}

func testAlias() {
	// Passing nil violates the inferred constraint through alias
	withAlias(nil) // want "constraint violated: a != nil \\(inferred from withAlias -> inner\\)"
}

// ===========================================================================
// TEST CASE 3: Reassignment Blocks Inference
// When parameter is reassigned before being passed, inference should NOT happen
// ===========================================================================

func withReassignment(p *int) {
	p = nil  // Reassignment breaks the passthrough!
	inner(p) // want "constraint violated: x != nil in call inner\\(p\\)"
}

func testReassignment() {
	// No inferred constraint error here because p was reassigned before the call.
	// The inner(p) call inside withReassignment reports its own violation.
	withReassignment(nil)
}

// ===========================================================================
// TEST CASE 4: Transitive Inference (3+ levels)
// Constraints should propagate through multiple levels of calls
// ===========================================================================

func level3(x *int) { inner(x) }  // want "cannot prove constraint: x != nil in call inner\\(x\\)"
func level2(x *int) { level3(x) } // want "cannot prove constraint: x != nil \\(inferred from level3 -> inner\\)"
func level1(x *int) { level2(x) } // want "cannot prove constraint: x != nil \\(inferred from level2 -> level3 -> inner\\)"

func testTransitive() {
	// The chain goes: level1 -> level2 -> level3 -> inner
	level1(nil) // want "constraint violated: x != nil \\(inferred from level1 -> level2 -> level3 -> inner\\)"
}

// ===========================================================================
// TEST CASE 5: Explicit Takes Precedence
// Functions with explicit requires should show explicit message for that constraint
// ===========================================================================

// requires: n != nil
func hasExplicit(n *int) {
	inner(n) // OK - n has explicit requires, so it's known to be non-nil inside
}

func testExplicit() {
	// Should show explicit constraint message for the explicit requires
	hasExplicit(nil) // want "constraint violated: n != nil"
}

// ===========================================================================
// TEST CASE 6: Multiple Parameters
// Both parameters flow to constrained positions
// ===========================================================================

// requires: a != nil
// requires: b != nil
func needsBoth(a, b *int) {}

func passesFirstOnly(x *int, y *int) {
	// Both x and y flow to constrained positions
	needsBoth(x, y) // want "cannot prove constraint: a != nil in call needsBoth\\(x, y\\)" "cannot prove constraint: b != nil in call needsBoth\\(x, y\\)"
}

func testMultipleParams() {
	var i int
	// x is nil, should trigger inferred constraint violation
	passesFirstOnly(nil, &i) // want "constraint violated: x != nil \\(inferred from passesFirstOnly -> needsBoth\\)"
}

func testMultipleParamsSecond() {
	var i int
	// y is nil, should trigger inferred constraint violation
	passesFirstOnly(&i, nil) // want "constraint violated: y != nil \\(inferred from passesFirstOnly -> needsBoth\\)"
}

// ===========================================================================
// TEST CASE 7: Mixed - Some Parameters Passed Through, Some Not
// ===========================================================================

// Only first parameter has constraint
// requires: first != nil
func needsFirst(first, second *int) {}

func passesDifferentParams(a, b *int) {
	// a goes to first (constrained), b goes to second (unconstrained)
	needsFirst(a, b) // want "cannot prove constraint: first != nil in call needsFirst\\(a, b\\)"
}

func testMixedParams() {
	var i int
	// a is nil - should infer constraint since first position requires != nil
	passesDifferentParams(nil, &i) // want "constraint violated: a != nil \\(inferred from passesDifferentParams -> needsFirst\\)"
}

func testMixedParamsUnconstrained() {
	var i int
	// b is nil - but second position has no constraint, so no error for that
	// a is non-nil so its inferred constraint is satisfied
	passesDifferentParams(&i, nil)
}

// ===========================================================================
// TEST CASE 8: Chain With Alias in Middle
// ===========================================================================

func chainWithAlias(p *int) {
	q := p
	level3(q) // want "cannot prove constraint: x != nil \\(inferred from level3 -> inner\\)"
}

func testChainWithAlias() {
	chainWithAlias(nil) // want "constraint violated: p != nil \\(inferred from chainWithAlias -> level3 -> inner\\)"
}

// ===========================================================================
// TEST CASE 9: No Inference When Not a Direct Passthrough
// ===========================================================================

func noPassthrough(p *int) {
	// Creates a new pointer, not passing p
	x := new(int)
	inner(x) // OK - x is non-nil (from new)
}

func testNoPassthrough() {
	// No constraint inferred on p because it's not passed through
	noPassthrough(nil)
}

// ===========================================================================
// TEST CASE 10: Partial Reassignment (Reassign After Use)
// ===========================================================================

func partialReassignment(p *int) {
	inner(p)  // want "cannot prove constraint: x != nil in call inner\\(p\\)"
	p = nil   // Reassignment happens AFTER the call
	inner(p)  // want "constraint violated: x != nil in call inner\\(p\\)"
}

func testPartialReassignment() {
	// The first call is a valid passthrough, so constraint is inferred
	partialReassignment(nil) // want "constraint violated: p != nil \\(inferred from partialReassignment -> inner\\)"
}

// ===========================================================================
// TEST CASE 11: Numeric Constraint Inference
// ===========================================================================

// requires: n > 0
func needsPositive(n int) {}

func passesNumeric(x int) {
	needsPositive(x) // want "cannot prove constraint: n > 0 in call needsPositive\\(x\\)"
}

func testNumericInference() {
	passesNumeric(0) // want "constraint violated: x > 0 \\(inferred from passesNumeric -> needsPositive\\)"
}

// ===========================================================================
// TEST CASE 12: String Constraint Inference
// ===========================================================================

// requires: s != ""
func needsNonEmpty(s string) {}

func passesString(str string) {
	needsNonEmpty(str) // want "cannot prove constraint: s != \"\" in call needsNonEmpty\\(str\\)"
}

func testStringInference() {
	passesString("") // want "constraint violated: str != \"\" \\(inferred from passesString -> needsNonEmpty\\)"
}

// ===========================================================================
// TEST CASE 13: Receiver Passthrough - receivers are not tracked as passthroughs
// When h.Process() is called, h is the receiver not a regular parameter
// So inference doesn't work the same way for receivers.
// ===========================================================================

type Handler struct{}

// requires: h != nil
func (h *Handler) Process() {}

func callHandler(h *Handler) {
	h.Process() // want "cannot prove constraint: h != nil in call h.Process\\(\\)"
}

func testReceiverPassthrough() {
	// No inferred constraint on callHandler's h parameter since receiver passthroughs
	// are not currently tracked. The inner call already reports its own diagnostic.
	callHandler(nil)
}

// ===========================================================================
// TEST CASE 14: Depth Limit Test (maxDepth=3)
// Inference chains are limited to maxDepth hops. With maxDepth=3:
// - depth5 -> inner = 1 hop (inferred)
// - depth4 -> depth5 = 2 hops (inferred)
// - depth3 -> depth4 = 3 hops (inferred)
// - depth2 -> depth3 = 4 hops (EXCEEDS limit, NOT inferred)
// - depth1 -> depth2 = won't propagate since depth2 has nothing to propagate
// ===========================================================================

func depth5(x *int) { inner(x) }  // want "cannot prove constraint: x != nil in call inner\\(x\\)"
func depth4(x *int) { depth5(x) } // want "cannot prove constraint: x != nil \\(inferred from depth5 -> inner\\)"
func depth3(x *int) { depth4(x) } // want "cannot prove constraint: x != nil \\(inferred from depth4 -> depth5 -> inner\\)"

// depth2 would be 4 hops from inner, exceeding maxDepth=3
// So depth2 does NOT get an inferred constraint
func depth2(x *int) { depth3(x) } // want "cannot prove constraint: x != nil \\(inferred from depth3 -> depth4 -> depth5 -> inner\\)"

// depth1 cannot infer anything because depth2 has no inferred constraint to propagate
func depth1(x *int) { depth2(x) }

func testDepthLimit() {
	// No inferred constraint error at depth1 level because depth limit is reached
	depth1(nil)
}

// ===========================================================================
// TEST CASE 15: Verify OK cases (no false positives)
// ===========================================================================

// requires: p != nil
func alreadyConstrained(p *int) {
	inner(p) // OK - p already has explicit constraint, inner call is satisfied
}

func testAlreadyConstrained() {
	var i int
	alreadyConstrained(&i) // OK - passing non-nil
}
