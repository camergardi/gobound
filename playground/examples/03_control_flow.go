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

// EARLY RETURNS - gobound should track these but currently doesn't fully
func HandleWithEarlyReturn(req *Request) *Response {
	if req == nil {
		return &Response{Status: 400}
	}
	// After early return, req != nil (tracking not yet implemented)

	if len(req.Body) == 0 {
		return &Response{Status: 400}
	}
	// After early return, len(req.Body) > 0 (tracking not yet implemented)

	return ProcessRequest(req) // want "cannot prove" (early return tracking limited)
}

// MISSING EARLY RETURN
func HandleWithoutCheck(req *Request) *Response {
	return ProcessRequest(req) // want "cannot prove: req != nil"
}

// IF-ELSE BRANCHES - implication tracking not yet supported
func BranchExample(x int) {
	if x > 10 {
		NeedsPositive(x) // want "cannot prove" (x>10 implies x>0, but not tracked)
	} else if x > 0 {
		NeedsPositive(x) // want "cannot prove" (branch conditions not tracked)
	} else {
		NeedsPositive(x) // want "cannot prove: x > 0"
	}
}

// NESTED CONDITIONS - branch conditions not tracked
func NestedConditions(a, b int) {
	if a > 0 {
		if b > 0 {
			NeedsPositive(a) // want "cannot prove" (branch tracking not implemented)
			NeedsPositive(b) // want "cannot prove" (branch tracking not implemented)
		} else {
			NeedsPositive(a) // want "cannot prove"
			NeedsPositive(b) // want "cannot prove: b > 0"
		}
	}
}

// SWITCH STATEMENTS - case conditions not tracked
func SwitchExample(code int) {
	switch {
	case code > 100:
		NeedsPositive(code) // want "cannot prove" (switch case tracking not implemented)
	case code > 0:
		NeedsPositive(code) // want "cannot prove" (switch case tracking not implemented)
	case code == 0:
		NeedsPositive(code) // want "cannot prove: x > 0"
	default:
		NeedsPositive(code) // want "cannot prove: x > 0"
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
	// len(items) > 0 (early return tracking not implemented)

	for i, item := range items {
		_ = item
		// i can be 0 on first iteration
		if i > 0 {
			NeedsPositive(i) // want "cannot prove" (branch condition tracking not implemented)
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

// PANIC PATHS - panic guard tracking not implemented
func PanicPath(x int) {
	if x <= 0 {
		panic("x must be positive")
	}
	// After panic guard, x > 0 (but tracking not implemented)
	NeedsPositive(x) // want "cannot prove" (panic guard tracking not implemented)
}
