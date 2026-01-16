package crossfile

// Test that constraints from api.go are checked in caller.go

func TestCrossFileRequires() {
	NeedsPositive(5)  // OK
	NeedsPositive(-1) // want "constraint violated: x > 0"

	x := getUnknown()
	NeedsPositive(x) // want "cannot prove constraint: x > 0"
}

func TestCrossFileReturnPropagation() {
	cfg := NewConfig()
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
	// NOTE: Cross-file return propagation is a known limitation.
	// The analyzer doesn't propagate return constraints across files.
}

func TestCrossFileConditionalReturn() {
	cfg, err := LoadConfig()
	if err != nil {
		return
	}
	UseConfig(cfg) // OK - error-path awareness works cross-file
}

func TestCrossFileNoErrorCheck() {
	cfg, _ := LoadConfig()
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

func getUnknown() int { return 1 }
