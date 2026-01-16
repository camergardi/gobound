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
	inner(p)
}

func testBasic() {
	outer(nil) // want "cannot prove constraint: p != nil \\(inferred from outer -> inner\\)"
}

// ===========================================================================
// TEST CASE 2: Alias Handling
// When parameter is aliased before being passed, inference should still work
// ===========================================================================

func withAlias(a *int) {
	b := a     // b is an alias of parameter a
	inner(b)   // Should infer a != nil through alias chain
}

func testAlias() {
	withAlias(nil) // want "cannot prove constraint: a != nil \\(inferred from withAlias -> inner\\)"
}

// ===========================================================================
// TEST CASE 3: Reassignment Blocks Inference
// When parameter is reassigned before being passed, inference should NOT happen
// ===========================================================================

func withReassignment(p *int) {
	p = nil    // Reassignment breaks the passthrough!
	inner(p)   // This call uses the reassigned value, not the original parameter
}

func testReassignment() {
	// No inferred constraint error here because p was reassigned before the call.
	// The inner(p) call will report its own constraint violation, but withReassignment
	// should NOT have an inferred p != nil constraint on its parameter.
	withReassignment(nil)
}

// ===========================================================================
// TEST CASE 4: Transitive Inference (3+ levels)
// Constraints should propagate through multiple levels of calls
// ===========================================================================

func level3(x *int) { inner(x) }   // level3 infers x != nil from inner
func level2(x *int) { level3(x) }  // level2 infers x != nil from level3
func level1(x *int) { level2(x) }  // level1 infers x != nil from level2

func testTransitive() {
	level1(nil) // want "cannot prove constraint: x != nil \\(inferred from level1 -> level2 -> level3 -> inner\\)"
}

// ===========================================================================
// TEST CASE 5: Explicit Takes Precedence
// Functions with explicit requires should NOT show inferred message
// ===========================================================================

// requires: n != nil
func hasExplicit(n *int) {
	inner(n)
}

func testExplicit() {
	// Should show explicit constraint message, NOT inferred
	hasExplicit(nil) // want "constraint violated: n != nil"
}

// ===========================================================================
// TEST CASE 6: Multiple Parameters - Only Passed-Through Params Get Inference
// ===========================================================================

// requires: a != nil
// requires: b != nil
func needsBoth(a, b *int) {}

// Only passes x to position 0, y to position 1
// x gets inferred constraint (maps to a != nil)
// y gets inferred constraint (maps to b != nil)
func passesFirstOnly(x *int, y *int) {
	needsBoth(x, y)
}

func testMultipleParams() {
	var i int
	// x is nil, should trigger inferred constraint
	passesFirstOnly(nil, &i) // want "cannot prove constraint: x != nil \\(inferred from passesFirstOnly -> needsBoth\\)"
}

func testMultipleParamsSecond() {
	var i int
	// y is nil, should trigger inferred constraint for second param
	passesFirstOnly(&i, nil) // want "cannot prove constraint: y != nil \\(inferred from passesFirstOnly -> needsBoth\\)"
}

// ===========================================================================
// TEST CASE 7: Mixed - Some Parameters Passed Through, Some Not
// ===========================================================================

// Only first parameter has constraint
// requires: first != nil
func needsFirst(first, second *int) {}

func passesDifferentParams(a, b *int) {
	// a goes to first (constrained), b goes to second (unconstrained)
	needsFirst(a, b)
}

func testMixedParams() {
	var i int
	// a is nil - should infer constraint since first position requires != nil
	passesDifferentParams(nil, &i) // want "cannot prove constraint: a != nil \\(inferred from passesDifferentParams -> needsFirst\\)"
}

func testMixedParamsUnconstrained() {
	var i int
	// b is nil - but second position has no constraint, so no error
	passesDifferentParams(&i, nil)
}

// ===========================================================================
// TEST CASE 8: Chain With Alias in Middle
// ===========================================================================

func chainWithAlias(p *int) {
	q := p
	level3(q)  // level3 -> inner, constraint should propagate back to p
}

func testChainWithAlias() {
	chainWithAlias(nil) // want "cannot prove constraint: p != nil \\(inferred from chainWithAlias -> level3 -> inner\\)"
}

// ===========================================================================
// TEST CASE 9: No Inference When Not a Direct Passthrough
// ===========================================================================

func noPassthrough(p *int) {
	// Creates a new pointer, not passing p
	x := new(int)
	inner(x)  // x is non-nil (from new), not a passthrough of p
}

func testNoPassthrough() {
	// No constraint inferred on p because it's not passed through
	noPassthrough(nil)
}

// ===========================================================================
// TEST CASE 10: Partial Reassignment (Reassign After Use)
// ===========================================================================

func partialReassignment(p *int) {
	inner(p)   // First call passes original parameter - SHOULD infer constraint
	p = nil    // Reassignment happens AFTER the call
	inner(p)   // Second call uses reassigned value
}

func testPartialReassignment() {
	// Should still have inferred constraint because first call is a valid passthrough
	partialReassignment(nil) // want "cannot prove constraint: p != nil \\(inferred from partialReassignment -> inner\\)"
}

// ===========================================================================
// TEST CASE 11: Numeric Constraint Inference
// ===========================================================================

// requires: n > 0
func needsPositive(n int) {}

func passesNumeric(x int) {
	needsPositive(x)
}

func testNumericInference() {
	passesNumeric(0) // want "cannot prove constraint: x > 0 \\(inferred from passesNumeric -> needsPositive\\)"
}

// ===========================================================================
// TEST CASE 12: String Constraint Inference
// ===========================================================================

// requires: s != ""
func needsNonEmpty(s string) {}

func passesString(str string) {
	needsNonEmpty(str)
}

func testStringInference() {
	passesString("") // want "cannot prove constraint: str != \"\" \\(inferred from passesString -> needsNonEmpty\\)"
}

// ===========================================================================
// TEST CASE 13: Receiver Passthrough
// ===========================================================================

type Handler struct{}

// requires: h != nil
func (h *Handler) Process() {}

func callHandler(h *Handler) {
	h.Process()  // h is passed as receiver - should infer h != nil
}

func testReceiverPassthrough() {
	callHandler(nil) // want "cannot prove constraint: h != nil \\(inferred from callHandler -> \\(\\*Handler\\).Process\\)"
}

// ===========================================================================
// TEST CASE 14: Depth Limit Test (if maxDepth is configured)
// Assuming default maxDepth of 3, chains longer than that won't infer
// ===========================================================================

func depth5(x *int) { inner(x) }
func depth4(x *int) { depth5(x) }
func depth3(x *int) { depth4(x) }
func depth2(x *int) { depth3(x) }
func depth1(x *int) { depth2(x) }  // 5 levels deep - may exceed depth limit

// Note: This test depends on the configured maxDepth. If maxDepth=3,
// depth1 should NOT have an inferred constraint because the chain is too long.
// We'll leave this without a // want comment to verify no false positive.
func testDepthLimit() {
	// If depth limit is 3, this should NOT produce an inferred constraint error
	// because the inference chain would be depth1 -> depth2 -> depth3 -> depth4 -> depth5 -> inner (5 hops)
	depth1(nil)
}

// ===========================================================================
// TEST CASE 15: Verify OK cases (no false positives)
// ===========================================================================

// requires: p != nil
func alreadyConstrained(p *int) {
	inner(p)  // OK - p already has explicit constraint
}

func testAlreadyConstrained() {
	var i int
	alreadyConstrained(&i)  // OK - passing non-nil
}

func testBasicOK() {
	var i int
	outer(&i)  // OK - passing non-nil value
}
