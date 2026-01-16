package paramflow

// Test parameter constraint propagation.
// When a function has a requires constraint on a parameter,
// that fact should propagate to calls within the function body.

// requires: x != nil
func inner(x *int) {}

// requires: p != nil
func outer(p *int) {
	inner(p) // OK - p is constrained by outer's requires
}

func unconstrained(p *int) {
	inner(p) // want "cannot prove constraint: x != nil"
}

// requires: a > 0
func needsPositive(a int) {}

// requires: x > 0
func numericOuter(x int) {
	needsPositive(x) // OK - x > 0 from requires
}

func numericUnconstrained(x int) {
	needsPositive(x) // want "cannot prove constraint: a > 0"
}

// requires: s != ""
func needsNonEmpty(s string) {}

// requires: name != ""
func stringOuter(name string) {
	needsNonEmpty(name) // OK - name != "" from requires
}

func stringUnconstrained(name string) {
	needsNonEmpty(name) // want `cannot prove constraint: s != ""`
}

// Test receiver constraint propagation
type Config struct{}

// requires: c != nil
func (c *Config) Validate() {}

// requires: c != nil
func (c *Config) Process() {
	c.Validate() // OK - c is constrained by Process's requires
}

// Test multiple parameters
// requires: a != nil
// requires: b != nil
func takesTwo(a, b *int) {}

// requires: x != nil
// requires: y != nil
func passesBoth(x, y *int) {
	takesTwo(x, y) // OK - both constrained
}

// requires: x != nil
func passesOnlyFirst(x *int, y *int) {
	takesTwo(x, y) // want "cannot prove constraint: b != nil"
}

// Test that weaker constraints don't satisfy stronger ones
// requires: x >= 0
func needsNonNegative(x int) {}

// requires: n >= 0
func hasNonNegative(n int) {
	needsNonNegative(n) // OK - same constraint
	needsPositive(n)    // want "cannot prove constraint: a > 0"
}

// ===========================================================================
// EDGE CASES: Variadic parameters
// ===========================================================================

// requires: items != nil
func useVariadic(items ...int) {}

// requires: vals != nil
func passVariadic(vals ...int) {
	useVariadic(vals...) // OK - vals is constrained
}

// ===========================================================================
// EDGE CASES: Parameter passed multiple times
// ===========================================================================

// requires: a != nil
// requires: b != nil
func takeTwoPtrs(a, b *int) {}

// requires: x != nil
func passParamTwice(x *int) {
	takeTwoPtrs(x, x) // OK - x satisfies both constraints
}

// ===========================================================================
// EDGE CASES: Different operators
// ===========================================================================

// requires: x > 0
func wantsPositive(x int) {}

// requires: x >= 1
func hasAtLeastOne(x int) {
	// x >= 1 should satisfy x > 0 in theory, but we use exact matching
	wantsPositive(x) // want "cannot prove constraint: x > 0"
}

// requires: x > 0
func hasPositive(x int) {
	wantsPositive(x) // OK - same constraint
}

// ===========================================================================
// EDGE CASES: Interface parameters
// ===========================================================================

type Reader interface {
	Read() []byte
}

// requires: r != nil
func readFrom(r Reader) {}

// requires: reader != nil
func wrapReader(reader Reader) {
	readFrom(reader) // OK - reader is constrained
}

// ===========================================================================
// EDGE CASES: Slice parameter
// ===========================================================================

// requires: data != nil
func processSlice(data []byte) {}

// requires: input != nil
func handleSlice(input []byte) {
	processSlice(input) // OK - input is constrained
}

// ===========================================================================
// EDGE CASES: Map parameter
// ===========================================================================

// requires: m != nil
func processMap(m map[string]int) {}

// requires: dict != nil
func handleMap(dict map[string]int) {
	processMap(dict) // OK - dict is constrained
}

// ===========================================================================
// EDGE CASES: Channel parameter
// ===========================================================================

// requires: ch != nil
func processChan(ch chan int) {}

// requires: c != nil
func handleChan(c chan int) {
	processChan(c) // OK - c is constrained
}

// ===========================================================================
// EDGE CASES: Pointer to struct parameter
// ===========================================================================

type Data struct {
	Value int
}

// requires: d != nil
func processData(d *Data) {}

// requires: data != nil
func handleData(data *Data) {
	processData(data) // OK - data is constrained
}

// ===========================================================================
// EDGE CASES: Function parameter
// ===========================================================================

// requires: fn != nil
func callFunc(fn func()) {}

// requires: callback != nil
func withCallback(callback func()) {
	callFunc(callback) // OK - callback is constrained
}

// ===========================================================================
// EDGE CASES: Error parameter (special case for Go)
// ===========================================================================

// requires: err != nil
func handleError(err error) {}

// requires: e != nil
func processError(e error) {
	handleError(e) // OK - e is constrained
}

// ===========================================================================
// EDGE CASES: Mixed constrained and unconstrained parameters
// ===========================================================================

// requires: a != nil
// requires: c != nil
func needsAC(a, b, c *int) {}

// requires: x != nil
// requires: z != nil
func hasXZ(x, y, z *int) {
	needsAC(x, y, z) // OK - x and z satisfy a and c, b is unconstrained
}

// requires: x != nil
func hasOnlyX(x, y, z *int) {
	needsAC(x, y, z) // want "cannot prove constraint: c != nil"
}

// ===========================================================================
// EDGE CASES: Nested function calls with parameter propagation
// ===========================================================================

// requires: inner != nil
func deepInner(inner *int) {}

// requires: middle != nil
func deepMiddle(middle *int) {
	deepInner(middle) // OK - middle is constrained
}

// requires: outer != nil
func deepOuter(outer *int) {
	deepMiddle(outer) // OK - outer is constrained
}

// ===========================================================================
// EDGE CASES: Parameter with different constraint types
// ===========================================================================

// requires: val == 42
func needsExact42(val int) {}

// requires: x == 42
func hasExact42(x int) {
	needsExact42(x) // OK - same constraint
}

// requires: x == 0
func hasExact0(x int) {
	needsExact42(x) // want "cannot prove constraint: val == 42"
}

// ===========================================================================
// EDGE CASES: String constraints on parameters
// ===========================================================================

// requires: s == "test"
func needsTestString(s string) {}

// requires: str == "test"
func hasTestString(str string) {
	needsTestString(str) // OK - same constraint
}

// requires: str != ""
func hasNonEmptyString(str string) {
	needsTestString(str) // want `cannot prove constraint: s == "test"`
}

// ===========================================================================
// EDGE CASES: Method receiver constraint propagation
// ===========================================================================

type Service struct{}

// requires: s != nil
func (s *Service) Handle() {}

// requires: svc != nil
func callService(svc *Service) {
	svc.Handle() // OK - svc is constrained, satisfies receiver constraint
}

func uncallService(svc *Service) {
	svc.Handle() // want "cannot prove constraint: s != nil"
}

// ===========================================================================
// EDGE CASES: Constraint shadowing (local var with same name)
// ===========================================================================

// requires: x != nil
func shadowedParam(x *int) {
	inner(x) // OK - x is the parameter
	{
		x := new(int) // Shadows parameter
		inner(x)      // OK - local x is new(int), which is non-nil
	}
	inner(x) // OK - back to parameter x
}

// ===========================================================================
// EDGE CASES: Multiple wrapper levels
// ===========================================================================

// requires: ptr != nil
func level3(ptr *int) {}

// requires: p != nil
func level2(p *int) {
	level3(p) // OK - p is constrained
}

// requires: x != nil
func level1(x *int) {
	level2(x) // OK - x is constrained
}

// ===========================================================================
// EDGE CASES: Assignment from constrained parameter
// ===========================================================================

// requires: original != nil
func assignFromConstrainedParam(original *int) {
	modified := original // Assignment from constrained param
	// Note: Currently assignment tracking doesn't propagate parameter constraints
	// to local variables - this is a known limitation
	inner(modified) // want "cannot prove constraint: x != nil"
}

// requires: p != nil
func paramReassignment(p *int, other *int) {
	inner(p) // OK - p is constrained
	p = other
	// Note: After reassignment, p no longer has the parameter constraint
	// But currently we don't track reassignment breaking constraints
	inner(p) // OK - current implementation still sees p as constrained (known limitation)
}
