package examples

// Collections: Slices and Maps
//
// This example shows constraints involving length checks,
// capacity, map lookups, and collection operations.

type Item struct {
	ID   int
	Name string
}

// LENGTH CONSTRAINTS

// requires: len(items) > 0
func First(items []Item) Item {
	return items[0]
}

// requires: len(items) > 0
// returns: result != nil
func FirstPtr(items []*Item) *Item {
	return items[0]
}

// requires: len(items) >= n
// requires: n > 0
func Take(items []Item, n int) []Item {
	return items[:n]
}

// requires: idx >= 0
// requires: idx < len(items)
func GetAt(items []Item, idx int) Item {
	return items[idx]
}

func TestLengthConstraints() {
	var empty []Item
	First(empty) // want "cannot prove: len(items) > 0"

	items := []Item{{ID: 1}, {ID: 2}}
	First(items) // OK: len(items) == 2 > 0

	// Length check establishes constraint
	if len(items) > 0 {
		First(items) // OK
	}

	// After append, length increased
	items = append(items, Item{ID: 3})
	First(items) // OK: append guarantees len > 0

	// Index bounds
	GetAt(items, 0)  // OK: 0 >= 0 and 0 < 3
	GetAt(items, -1) // want "constraint violated: idx >= 0"
	GetAt(items, 10) // want "cannot prove: idx < len(items)"
}

// SLICE OF POINTERS - double nil concern
func TestSliceOfPointers() {
	items := []*Item{nil, &Item{ID: 1}, nil}

	if len(items) > 0 {
		first := FirstPtr(items) // OK: len > 0
		// But first could be nil!
		_ = first.ID // want "cannot prove: first != nil"
	}
}

// requires: item != nil
func ProcessItem(item *Item) {}

func SafeProcessFirst(items []*Item) {
	if len(items) == 0 {
		return
	}
	first := items[0]
	if first == nil {
		return
	}
	ProcessItem(first) // OK: both checks passed
}

// MAP OPERATIONS

// requires: m != nil
// requires: key != ""
func MapGet(m map[string]int, key string) (int, bool) {
	v, ok := m[key]
	return v, ok
}

// requires: m != nil
func MapSet(m map[string]int, key string, val int) {
	m[key] = val
}

func TestMapOperations() {
	var nilMap map[string]int
	MapGet(nilMap, "key") // want "cannot prove: m != nil"
	MapSet(nilMap, "key", 1) // want "cannot prove: m != nil"

	m := make(map[string]int)
	MapGet(m, "")    // want "constraint violated: key != \"\""
	MapGet(m, "key") // OK
}

// MAP EXISTENCE PATTERN
type Cache struct {
	items map[string]*Item
}

// requires: c != nil
// requires: c.items != nil
// returns: result != nil (when ok == true)
func (c *Cache) Get(key string) (*Item, bool) {
	item, ok := c.items[key]
	return item, ok
}

func TestMapExistence(c *Cache) {
	if c == nil || c.items == nil {
		return
	}

	item, ok := c.Get("key") // OK: both constraints satisfied
	if ok {
		// item != nil because of (when ok == true)
		ProcessItem(item) // OK
	} else {
		ProcessItem(item) // want "cannot prove: item != nil"
	}
}

// RANGE ITERATION
func ProcessAll(items []*Item) {
	for _, item := range items {
		// item could be nil even in valid slice
		ProcessItem(item) // want "cannot prove: item != nil"
	}
}

func ProcessAllSafe(items []*Item) {
	for _, item := range items {
		if item != nil {
			ProcessItem(item) // OK: nil check inside loop
		}
	}
}

// CAPACITY vs LENGTH
func TestCapacity() {
	items := make([]Item, 0, 10)
	// len(items) == 0, cap(items) == 10
	First(items) // want "cannot prove: len(items) > 0"

	items = append(items, Item{ID: 1})
	// Now len(items) == 1
	First(items) // OK
}
