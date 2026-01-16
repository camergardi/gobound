package examples

// Parameter Passthrough Inference
//
// gobound automatically infers constraints when parameters are passed
// directly to functions with constraints. If g(p) calls h(p) and h
// requires p != nil, then g implicitly requires p != nil too.
// This propagates transitively through call chains.

// ==== Base Function with Explicit Constraint ====

// requires: x != nil
func process(x *int) {}

// ==== Basic Inference ====
// wrapper passes p directly to process, so wrapper inherits the constraint

func wrapper(p *int) {
	process(p) // want "cannot prove constraint: x != nil in call process\\(p\\)"
}

func TestBasicInference() {
	wrapper(nil) // want "constraint violated: p != nil \\(inferred from wrapper -> process\\)"
}

func TestBasicInferenceOK() {
	var i int
	wrapper(&i) // OK - passing non-nil satisfies the inferred constraint
}

// ==== Transitive Inference ====
// Constraints propagate through multiple call levels

func level3(x *int) { process(x) } // want "cannot prove constraint: x != nil in call process\\(x\\)"
func level2(x *int) { level3(x) }  // want "cannot prove constraint: x != nil \\(inferred from level3 -> process\\)"
func level1(x *int) { level2(x) }  // want "cannot prove constraint: x != nil \\(inferred from level2 -> level3 -> process\\)"

func TestTransitive() {
	level1(nil) // want "constraint violated: x != nil \\(inferred from level1 -> level2 -> level3 -> process\\)"
}

// ==== Alias Handling ====
// Inference works through variable aliases

func withAlias(a *int) {
	b := a      // b is an alias for a
	process(b) // want "cannot prove constraint: x != nil in call process\\(b\\)"
}

func TestAliasInference() {
	withAlias(nil) // want "constraint violated: a != nil \\(inferred from withAlias -> process\\)"
}

// ==== Reassignment Blocks Inference ====
// When a parameter is reassigned before use, inference does NOT happen

func withReassignment(p *int) {
	p = nil    // Reassigns the parameter
	process(p) // want "constraint violated: x != nil in call process\\(p\\)"
}

func TestReassignmentBlocksInference() {
	// No inferred constraint error here because p was reassigned before the call.
	// The process(p) call inside withReassignment reports its own violation.
	withReassignment(nil)
}

// ==== Explicit Takes Precedence ====
// Functions with explicit requires show explicit message, not inferred

// requires: n != nil
func hasExplicit(n *int) {
	process(n) // OK - n has explicit requires, known non-nil
}

func TestExplicitPrecedence() {
	hasExplicit(nil) // want "constraint violated: n != nil"
}

// ==== Multiple Parameters ====
// Each parameter is tracked independently

// requires: first != nil
func needsFirst(first, second *int) {}

func passesBoth(a, b *int) {
	needsFirst(a, b) // want "cannot prove constraint: first != nil in call needsFirst\\(a, b\\)"
}

func TestMultipleParams() {
	var i int
	// a flows to constrained position (first), b does not
	passesBoth(nil, &i) // want "constraint violated: a != nil \\(inferred from passesBoth -> needsFirst\\)"
}

func TestMultipleParamsOK() {
	var i, j int
	// Both positions satisfied - no error
	passesBoth(&i, &j)
}

// ==== No Inference for Non-Passthroughs ====
// If parameter is not passed through, no constraint is inferred

func noPassthrough(p *int) {
	x := new(int) // Creates new pointer, doesn't use p
	process(x)    // OK - x is non-nil (from new)
}

func TestNoPassthrough() {
	// No inferred constraint on p because it's not passed to process
	noPassthrough(nil)
}
