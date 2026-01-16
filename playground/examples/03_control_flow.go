package examples

// Complex Control Flow
//
// This example shows control flow analysis limitations.
// Currently gobound has limited support for tracking constraints
// through branches - many cases that seem obvious are not yet handled.
// Full control flow tracking is on the roadmap.

type Request struct {
	Body []byte
}

type Response struct {
	Status int
}

// requires: x > 0
func NeedsPositive(x int) {}

// requires: req != nil
// requires: len(req.Body) > 0
func ProcessRequest(req *Request) *Response {
	return &Response{Status: 200}
}

// EARLY RETURNS - gobound tracks nil checks before return
func HandleWithEarlyReturn(req *Request) *Response {
	if req == nil {
		return &Response{Status: 400}
	}
	// After early return, req != nil is established

	if len(req.Body) == 0 {
		return &Response{Status: 400}
	}
	// After early return, len(req.Body) > 0 is established

	return ProcessRequest(req) // OK: both constraints satisfied
}

// MISSING EARLY RETURN
func HandleWithoutCheck(req *Request) *Response {
	return ProcessRequest(req) // want "cannot prove constraint: req != nil"
}

// IF-ELSE BRANCHES - direct conditions are tracked, implications are not
func BranchExample(x int) {
	if x > 10 {
		// x > 10 doesn't automatically prove x > 0 (no implication tracking)
		NeedsPositive(x) // want "cannot prove constraint: x > 0"
	} else if x > 0 {
		// x > 0 directly matches the constraint - OK!
		NeedsPositive(x)
	} else {
		NeedsPositive(x) // want "cannot prove constraint: x > 0"
	}
}

// NESTED CONDITIONS - branch conditions ARE tracked
func NestedConditions(a, b int) {
	if a > 0 {
		if b > 0 {
			NeedsPositive(a) // OK: a > 0 from outer if
			NeedsPositive(b) // OK: b > 0 from inner if
		} else {
			NeedsPositive(a) // OK: a > 0 still applies
			NeedsPositive(b) // want "cannot prove constraint: x > 0"
		}
	}
}

// SWITCH STATEMENTS - case conditions not tracked
func SwitchExample(code int) {
	switch {
	case code > 100:
		NeedsPositive(code) // want "cannot prove constraint: x > 0"
	case code > 0:
		NeedsPositive(code) // want "cannot prove constraint: x > 0"
	case code == 0:
		NeedsPositive(code) // want "cannot prove constraint: x > 0"
	default:
		NeedsPositive(code) // want "cannot prove constraint: x > 0"
	}
}

// LOOP VARIANTS - values change unpredictably
func LoopExample(items []int) {
	for i := 0; i < len(items); i++ {
		// i starts at 0, but changes each iteration
		NeedsPositive(i) // want "constraint violated: x > 0"
	}
}

// DEFERRED CHECKS don't help establish facts
func DeferredCheck(x int) {
	defer func() {
		if x <= 0 {
			panic("x must be positive")
		}
	}()

	// The defer check runs AFTER this call, so x > 0 isn't established here
	// However, parameter passthrough inference knows this call requires x > 0
	NeedsPositive(x)
}

func TestDeferredCheck() {
	// Inferred constraint from DeferredCheck's passthrough to NeedsPositive
	DeferredCheck(0) // want "constraint violated: x > 0 \\(inferred from DeferredCheck -> NeedsPositive\\)"
}

// PANIC PATHS - panic tracking IS implemented
func PanicPath(x int) {
	if x <= 0 {
		panic("x must be positive")
	}
	// After panic guard, gobound establishes x > 0
	// Combined with parameter passthrough inference
	NeedsPositive(x)
}

func TestPanicPath() {
	// Inferred constraint from PanicPath's passthrough to NeedsPositive
	PanicPath(0) // want "constraint violated: x > 0 \\(inferred from PanicPath -> NeedsPositive\\)"
}
