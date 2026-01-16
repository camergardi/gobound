package examples

// Collections and Slices
//
// This example shows how gobound handles slice and map constraints.

// ==== SLICE LENGTH CONSTRAINTS ====

// requires: len(items) > 0
// returns: result != nil
func First(items []*int) *int {
	return items[0] // want "cannot prove return constraint: result != nil"
}

// requires: len(items) > 0
func FirstPtr(items []*int) *int {
	return items[0]
}

func TestSliceLength() {
	items := []*int{new(int), new(int)}
	First(items) // want "constraint violated: len\\(items\\) > 0"

	var empty []*int
	First(empty) // want "cannot prove constraint: len\\(items\\) > 0"

	// Compile-time empty slice
	First([]*int{}) // want "constraint violated: len\\(items\\) > 0"

	// After append
	items = append(items, new(int))
	First(items) // want "constraint violated: len\\(items\\) > 0"

	// nil slice after append
	empty = append(empty, new(int))
	First(empty) // want "cannot prove constraint: len\\(items\\) > 0"
}

// ==== INDEX CONSTRAINTS ====

// requires: idx >= 0
// requires: idx < len(items)
func GetAt(items []*int, idx int) *int {
	return items[idx]
}

func TestIndex() {
	items := []*int{new(int)}
	GetAt(items, 0) // OK

	GetAt(items, -1) // want "constraint violated: idx >= 0"
}

// ==== NIL SLICE VS EMPTY SLICE ====

func TestNilVsEmpty() {
	var nilSlice []*int    // nil slice
	emptySlice := []*int{} // empty but non-nil slice

	// nil slice: cannot prove, empty literal: constraint violated
	FirstPtr(nilSlice)   // want "cannot prove constraint: len\\(items\\) > 0"
	FirstPtr(emptySlice) // want "constraint violated: len\\(items\\) > 0"
}

// ==== MAP CONSTRAINTS ====

// requires: m != nil
// requires: key != ""
func MapGet(m map[string]int, key string) int {
	return m[key]
}

// requires: m != nil
// requires: key != ""
func MapSet(m map[string]int, key string, value int) {
	m[key] = value
}

func TestMap() {
	m := make(map[string]int)
	MapGet(m, "key") // OK
	MapSet(m, "key", 1) // OK

	var nilMap map[string]int
	MapGet(nilMap, "key") // want "cannot prove constraint: m != nil"
	MapSet(nilMap, "key", 1) // want "cannot prove constraint: m != nil"

	MapGet(m, "") // want "constraint violated: key !="
}

// ==== MAP EXISTENCE CHECK ====

// returns: result != nil (when ok == true)
func SafeMapGet(m map[string]*int, key string) (*int, bool) {
	v, ok := m[key]
	if !ok {
		return nil, false // want "return violates constraint: result != nil"
	}
	return v, true
}

// ==== ITERATION CONSTRAINTS ====

// requires: item != nil
func ProcessItem(item *int) {}

func TestIteration() {
	items := []*int{new(int), nil, new(int)}
	for _, item := range items {
		// item may be nil from the slice
		ProcessItem(item) // want "cannot prove constraint: item != nil"
	}
}

// ==== SLICE AFTER LENGTH CHECK ====

func TestLengthCheck() {
	items := []*int{}
	if len(items) > 0 {
		// Note: if-branch tracking for len conditions is limited
		First(items) // want "constraint violated: len\\(items\\) > 0"
	}
	// Outside the check
	First(items) // want "constraint violated: len\\(items\\) > 0"

	items = append(items, new(int))
	First(items) // want "constraint violated: len\\(items\\) > 0"
}
