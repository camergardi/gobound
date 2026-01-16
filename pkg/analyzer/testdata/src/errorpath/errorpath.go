package errorpath

// Test error-path awareness: after `if err != nil { return }`,
// the code knows `err == nil` on the success path.
// This enables conditional return constraints like `returns: cfg != nil (when err == nil)`.

type Config struct {
	Name string
}

// requires: cfg != nil
func UseConfig(cfg *Config) {}

// requires: ptr != nil
func UsePtr(ptr *int) {}

// returns: cfg != nil (when err == nil)
func Parse() (*Config, error) {
	return &Config{}, nil
}

// returns: result != nil (when err == nil)
func NewInt() (*int, error) {
	x := 5
	return &x, nil
}

// Test error path awareness: after error check, cfg is known non-nil
func TestErrorPathAwareness() {
	cfg, err := Parse()
	if err != nil {
		return
	}
	UseConfig(cfg) // OK - after error check, cfg is known non-nil
}

// Test that without error check, we cannot prove constraint
func TestNoErrorCheck() {
	cfg, _ := Parse()
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// Test error path with different variable name
func TestErrorPathDifferentVar() {
	result, e := NewInt()
	if e != nil {
		return
	}
	UsePtr(result) // OK - after error check, result is known non-nil
}

// Test error path with continue in loop
func TestErrorPathContinue() {
	for i := 0; i < 10; i++ {
		cfg, err := Parse()
		if err != nil {
			continue
		}
		UseConfig(cfg) // OK - after error check with continue
	}
}

// Test error path with break in loop
func TestErrorPathBreak() {
	for i := 0; i < 10; i++ {
		cfg, err := Parse()
		if err != nil {
			break
		}
		UseConfig(cfg) // OK - after error check with break
	}
}

// Test that error check must be before the call
func TestErrorCheckAfterCall() {
	cfg, err := Parse()
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
	if err != nil {
		return
	}
}

// Test multiple assignments with error checks
func TestMultipleAssignmentsWithErrorChecks() {
	cfg1, err1 := Parse()
	if err1 != nil {
		return
	}
	cfg2, err2 := Parse()
	if err2 != nil {
		return
	}
	UseConfig(cfg1) // OK
	UseConfig(cfg2) // OK
}

// Test that unchecked error doesn't give us facts about the value
func TestUncheckedErrorNoFacts() {
	cfg, err := Parse()
	_ = err          // error is ignored but not checked
	UseConfig(cfg)   // want "cannot prove constraint: cfg != nil"
}

// Test error path with panic
func TestErrorPathPanic() {
	cfg, err := Parse()
	if err != nil {
		panic(err)
	}
	UseConfig(cfg) // OK - after error check with panic
}

// Test that checking a different variable doesn't help
func TestCheckDifferentVariable() {
	cfg, err := Parse()
	otherErr := getError()
	if otherErr != nil {
		return
	}
	_ = err
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

func getError() error { return nil }
