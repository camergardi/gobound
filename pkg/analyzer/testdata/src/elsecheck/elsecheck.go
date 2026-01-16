package elsecheck

// Test else branch fact propagation with conditional returns.
// When `if err != nil { return } else { ... }`, the else branch knows err == nil.

// returns: f != nil (when err == nil)
func OpenFile(path string) (f *File, err error) {
	return &File{}, nil
}

// requires: f != nil
func ReadFile(f *File) ([]byte, error) {
	return nil, nil
}

type File struct{}

// ===========================================================================
// ELSE BRANCH AFTER ERROR CHECK
// ===========================================================================

// Test else branch - should know err == nil and therefore f != nil
func ErrorCheckWithElse(path string) ([]byte, error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	} else {
		// In else branch, err == nil, so f != nil (from conditional return)
		return ReadFile(f) // OK - f != nil from conditional return + err == nil in else
	}
}

// Test early return pattern (for comparison)
func ErrorCheckEarlyReturn(path string) ([]byte, error) {
	f, err := OpenFile(path)
	if err != nil {
		return nil, err
	}
	// After early return, err == nil, so f != nil
	return ReadFile(f) // OK - f != nil from conditional return + err == nil after early return
}

// ===========================================================================
// NON-ERROR ELSE BRANCHES
// ===========================================================================

// requires: x != nil
func useNonNil(x *int) {}

// Test simple else branch with nil check
func SimpleElseBranch(x *int) {
	if x == nil {
		return
	} else {
		useNonNil(x) // OK - in else branch of x == nil
	}
}

// Test inverted condition with else
func InvertedElseBranch(x *int) {
	if x != nil {
		useNonNil(x) // OK - in if body where x != nil
	} else {
		// x is nil here, can't use useNonNil
	}
}
