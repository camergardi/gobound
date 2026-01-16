package builtinreturn

// Test builtin function return facts.
// len() and cap() always return >= 0.
// make() and new() always return non-nil.

type Buffer struct {
	data []byte
}

// ===========================================================================
// len() RETURNS >= 0
// ===========================================================================

// returns: result >= 0
func (b *Buffer) Len() int {
	return len(b.data) // OK - len() always >= 0
}

// returns: result >= 0
func SliceLen(s []int) int {
	return len(s) // OK - len() always >= 0
}

// returns: result >= 0
func StringLen(s string) int {
	return len(s) // OK - len() always >= 0
}

// returns: result >= 0
func MapLen(m map[string]int) int {
	return len(m) // OK - len() always >= 0
}

// ===========================================================================
// cap() RETURNS >= 0
// ===========================================================================

// returns: result >= 0
func Capacity(s []int) int {
	return cap(s) // OK - cap() always >= 0
}

// ===========================================================================
// make() RETURNS != nil
// ===========================================================================

// returns: result != nil
func MakeSlice(n int) []int {
	return make([]int, n) // OK - make() always != nil
}

// returns: result != nil
func MakeMap() map[string]int {
	return make(map[string]int) // OK - make() always != nil
}

// returns: result != nil
func MakeChan() chan int {
	return make(chan int) // OK - make() always != nil
}

// ===========================================================================
// new() RETURNS != nil
// ===========================================================================

// returns: result != nil
func NewInt() *int {
	return new(int) // OK - new() always != nil
}

// returns: result != nil
func NewBuffer() *Buffer {
	return new(Buffer) // OK - new() always != nil
}

// ===========================================================================
// BUILTIN AS ARGUMENTS
// ===========================================================================

// requires: n >= 0
func ProcessPositive(n int) {}

// requires: s != nil
func ProcessSlice(s []int) {}

func TestBuiltinArgs() {
	s := []int{1, 2, 3}

	// len() satisfies requires: n >= 0
	ProcessPositive(len(s)) // OK - len() >= 0

	// cap() satisfies requires: n >= 0
	ProcessPositive(cap(s)) // OK - cap() >= 0

	// make() satisfies requires: s != nil
	ProcessSlice(make([]int, 5)) // OK - make() != nil
}
