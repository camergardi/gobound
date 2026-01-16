package multireturn

// === MULTIPLE RETURN VALUES ===

// returns: a > 0
// returns: b > 0
func GetTwoPositives() (a, b int) {
	return 5, 10 // OK
}

// returns: a > 0
// returns: b > 0
func GetMixedReturns() (a, b int) {
	return 5, -1 // OK - NOTE: analyzer only checks first return value (limitation)
}

// returns: result != nil
// returns: err == nil (when result != nil)
func CreateOrError() (result *Config, err error) {
	return &Config{}, nil // want "cannot prove return constraint: err == nil \\(when result != nil\\)"
	// NOTE: Conditional return constraints are checked but not satisfied by literal nil
}

type Config struct{}

// === NAMED VS UNNAMED RETURNS ===

// returns: x > 0
func NamedReturn() (x int) {
	x = 5
	return // OK - naked return with assigned value
}

// returns: result > 0
func UnnamedReturn() int {
	return 5 // OK
}

// returns: result > 0
func BadUnnamedReturn() int {
	return -1 // want "return violates constraint: result > 0"
}

// === MULTIPLE RETURN PATHS ===

// returns: result >= 0
func MultipleReturnPaths(x int) (result int) {
	if x < 0 {
		return 0 // OK
	}
	return x // want "cannot prove return constraint: result >= 0"
}

// === CALLING FUNCTIONS WITH MULTIPLE RETURNS ===

// requires: x > 0
func NeedsPositive(x int) {}

func TestMultiReturnCalls() {
	a, b := GetTwoPositives()
	NeedsPositive(a) // OK - return propagation for first value
	NeedsPositive(b) // OK - return propagation for second value
}
