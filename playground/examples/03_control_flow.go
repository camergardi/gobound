package examples

// Complex Control Flow
//
// This example shows how gobound tracks constraints through
// various control flow structures: if/else, switch, loops,
// and early returns.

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

// EARLY RETURNS establish constraints
func HandleWithEarlyReturn(req *Request) *Response {
	if req == nil {
		return &Response{Status: 400}
	}
	// After early return, req != nil

	if len(req.Body) == 0 {
		return &Response{Status: 400}
	}
	// After early return, len(req.Body) > 0

	return ProcessRequest(req) // OK: both constraints proven
}

// MISSING EARLY RETURN
func HandleWithoutCheck(req *Request) *Response {
	return ProcessRequest(req) // want "cannot prove: req != nil"
}

// IF-ELSE BRANCHES
func BranchExample(x int) {
	if x > 10 {
		NeedsPositive(x) // OK: x > 10 implies x > 0
	} else if x > 0 {
		NeedsPositive(x) // OK: x > 0
	} else {
		NeedsPositive(x) // want "constraint violated: x > 0"
	}
}

// NESTED CONDITIONS
func NestedConditions(a, b int) {
	if a > 0 {
		if b > 0 {
			NeedsPositive(a) // OK
			NeedsPositive(b) // OK
		} else {
			NeedsPositive(a) // OK
			NeedsPositive(b) // want "constraint violated: b > 0"
		}
	}
}

// SWITCH STATEMENTS
func SwitchExample(code int) {
	switch {
	case code > 100:
		NeedsPositive(code) // OK: code > 100 implies code > 0
	case code > 0:
		NeedsPositive(code) // OK: code > 0
	case code == 0:
		NeedsPositive(code) // want "constraint violated: x > 0"
	default:
		NeedsPositive(code) // want "constraint violated: x > 0"
	}
}

// LOOP VARIANTS - values change unpredictably
func LoopExample(items []int) {
	for i := 0; i < len(items); i++ {
		// i starts at 0, but changes each iteration
		NeedsPositive(i) // want "cannot prove: x > 0"
	}

	for i := 1; i <= 10; i++ {
		// Loop starts with i = 1, always positive
		NeedsPositive(i) // This depends on loop analysis
	}
}

// RANGE with known bounds
func RangeExample(items []string) {
	if len(items) == 0 {
		return
	}
	// len(items) > 0

	for i, item := range items {
		_ = item
		// i can be 0 on first iteration
		if i > 0 {
			NeedsPositive(i) // OK: inside i > 0 check
		}
	}
}

// DEFERRED CHECKS don't help
func DeferredCheck(x int) {
	defer func() {
		if x <= 0 {
			panic("x must be positive")
		}
	}()

	// Defer runs AFTER this call, doesn't establish constraint
	NeedsPositive(x) // want "cannot prove: x > 0"
}

// PANIC PATHS
func PanicPath(x int) {
	if x <= 0 {
		panic("x must be positive")
	}
	// After panic guard, x > 0
	NeedsPositive(x) // OK: x > 0 proven by panic guard
}
