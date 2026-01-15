package returns

// returns: result > 0
func MustReturnPositive() (result int) {
	return 5 // OK
}

// returns: result > 0
func BadReturn() (result int) {
	return -1 // want "return violates constraint: result > 0"
}

// returns: result >= 0
func ZeroOK() (result int) {
	return 0 // OK
}

// returns: result != nil
func MustReturnNonNil() (result *int) {
	x := 5
	return &x // OK - &x is non-nil
}

// returns: result != nil
func BadNilReturn() (result *int) {
	return nil // want "return violates constraint: result != nil"
}

// returns: result >= 0
func UnknownReturn() (result int) {
	x := compute()
	return x // want "cannot prove return constraint: result >= 0"
}

func compute() int { return 1 }
