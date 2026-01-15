package assumes

// requires: x > 0
func NeedsPositive(x int) {}

func TestAssumesWorks() {
	val := getUnknown()
	// assumes: val > 0
	NeedsPositive(val) // OK - assumes provides proof
}

func TestNoAssumesWarns() {
	val := getUnknown()
	NeedsPositive(val) // want "cannot prove constraint: x > 0"
}

func TestAssumesOnlyBeforeLine() {
	val := getUnknown()
	NeedsPositive(val) // want "cannot prove constraint: x > 0"
	// assumes: val > 0 (too late, after the call)
}

func TestMultipleAssumes() {
	a := getUnknown()
	b := getUnknown()
	// assumes: a > 0
	// assumes: b > 0
	NeedsPositive(a) // OK
	NeedsPositive(b) // OK
}

func getUnknown() int { return 1 }
