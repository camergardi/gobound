// Package complex demonstrates advanced gobound constraint patterns.
//
// This file focuses on length constraints, assignment tracking,
// non-nil expression recognition, and slice/map literal constraints.
package complex

// =============================================================================
// LENGTH CONSTRAINTS
// =============================================================================

// first returns the first element of a non-empty slice.
// requires: len(items) > 0
func first[T any](items []T) T {
	return items[0]
}

// last returns the last element of a non-empty slice.
// requires: len(items) > 0
func last[T any](items []T) T {
	return items[len(items)-1]
}

// getAt returns the element at index i.
// requires: len(items) > 0
// requires: i >= 0 && i < len(items)
func getAt[T any](items []T, i int) T {
	return items[i]
}

// requiresMinLength needs a slice with at least n elements.
// requires: len(items) >= n
func requiresMinLength(items []int, n int) {}

// requiresMaxLength needs a slice with at most n elements.
// requires: len(items) <= n
func requiresMaxLength(items []int, n int) {}

// requiresExactLength needs a slice with exactly n elements.
// requires: len(items) == n
func requiresExactLength(items []int, n int) {}

func testLengthConstraints() {
	// PASSING: Slice literals with known lengths
	first([]int{1, 2, 3})        // PASS: len == 3 > 0
	first([]int{42})             // PASS: len == 1 > 0
	last([]string{"a", "b"})     // PASS: len == 2 > 0
	getAt([]int{10, 20, 30}, 1)  // PASS: len == 3, 1 >= 0 && 1 < 3

	requiresMinLength([]int{1, 2, 3, 4, 5}, 3) // PASS: len == 5 >= 3
	requiresMaxLength([]int{1, 2}, 5)          // PASS: len == 2 <= 5
	requiresExactLength([]int{1, 2, 3}, 3)     // PASS: len == 3 == 3

	// VIOLATIONS: Length constraints not met
	first([]int{})         // ERROR: len == 0, violates len > 0
	last([]string{})       // ERROR: len == 0, violates len > 0
	getAt([]int{1, 2}, 5)  // ERROR: 5 >= len (5 >= 2)

	requiresMinLength([]int{1}, 5)       // ERROR: len == 1 < 5
	requiresMaxLength([]int{1, 2, 3}, 2) // ERROR: len == 3 > 2
	requiresExactLength([]int{1, 2}, 3)  // ERROR: len == 2 != 3

	// WARNING: Unknown length
	unknownSlice := getUnknownSlice()
	first(unknownSlice) // WARNING: cannot prove len(items) > 0
}

// =============================================================================
// STRING LENGTH CONSTRAINTS
// =============================================================================

// requiresNonEmpty needs a non-empty string.
// requires: len(s) > 0
func requiresNonEmpty(s string) {}

// requiresMinChars needs at least n characters.
// requires: len(s) >= n
func requiresMinChars(s string, n int) {}

// requiresBoundedLength needs string within length bounds.
// requires: len(s) >= min && len(s) <= max
func requiresBoundedLength(s string, min, max int) {}

// validatePassword checks password length requirements.
// requires: len(password) >= 8 && len(password) <= 128
func validatePassword(password string) bool {
	return true
}

// validateUsername checks username length requirements.
// requires: len(username) >= 3 && len(username) <= 32
func validateUsername(username string) bool {
	return true
}

func testStringLengthConstraints() {
	// PASSING: String literals with known lengths
	requiresNonEmpty("hello")            // PASS: len == 5 > 0
	requiresNonEmpty("x")                // PASS: len == 1 > 0
	requiresMinChars("hello", 3)         // PASS: len == 5 >= 3
	requiresBoundedLength("test", 1, 10) // PASS: len == 4, 4 >= 1 && 4 <= 10

	validatePassword("securepassword123") // PASS: len == 17, 17 >= 8 && 17 <= 128
	validateUsername("alice")              // PASS: len == 5, 5 >= 3 && 5 <= 32

	// VIOLATIONS: String length constraints not met
	requiresNonEmpty("")             // ERROR: len == 0
	requiresMinChars("hi", 5)        // ERROR: len == 2 < 5
	requiresBoundedLength("x", 3, 5) // ERROR: len == 1 < 3

	validatePassword("short")  // ERROR: len == 5 < 8
	validateUsername("ab")     // ERROR: len == 2 < 3
}

// =============================================================================
// ASSIGNMENT TRACKING THROUGH REASSIGNMENTS
// =============================================================================

// requiresPositive needs a positive value.
// requires: x > 0
func requiresPositive(x int) {}

// requiresNonNegative needs a non-negative value.
// requires: x >= 0
func requiresNonNegative(x int) {}

// requiresNegative needs a negative value.
// requires: x < 0
func requiresNegative(x int) {}

// requiresInRange needs a value in [min, max].
// requires: x >= min && x <= max
func requiresInRange(x, min, max int) {}

func testAssignmentTracking() {
	// Initial assignment
	x := 5
	requiresPositive(x)    // PASS: x == 5 > 0
	requiresNonNegative(x) // PASS: x == 5 >= 0

	// Reassignment updates the tracked value
	x = 10
	requiresPositive(x)    // PASS: x == 10 > 0

	x = 0
	requiresNonNegative(x) // PASS: x == 0 >= 0
	requiresPositive(x)    // ERROR: x == 0, violates x > 0

	x = -5
	requiresNegative(x)    // PASS: x == -5 < 0
	requiresPositive(x)    // ERROR: x == -5, violates x > 0

	// Compound constraint with reassignments
	y := 50
	requiresInRange(y, 0, 100) // PASS: 50 >= 0 && 50 <= 100

	y = 150
	requiresInRange(y, 0, 100) // ERROR: 150 > 100
}

func testMultipleVariables() {
	a := 1
	b := 2
	c := 3

	requiresPositive(a) // PASS: a == 1
	requiresPositive(b) // PASS: b == 2
	requiresPositive(c) // PASS: c == 3

	a = -1
	requiresPositive(a) // ERROR: a == -1
	requiresPositive(b) // PASS: b still == 2
	requiresPositive(c) // PASS: c still == 3
}

// =============================================================================
// NON-NIL EXPRESSION RECOGNITION
// =============================================================================

// requiresNonNilSlice needs a non-nil slice.
// requires: items != nil
func requiresNonNilSlice(items []int) {}

// requiresNonNilBytes needs a non-nil byte slice.
// requires: data != nil
func requiresNonNilBytes(data []byte) {}

// requiresNonNilMap needs a non-nil map.
// requires: m != nil
func requiresNonNilMap(m map[string]int) {}

// requiresNonNilChan needs a non-nil channel.
// requires: ch != nil
func requiresNonNilChan(ch chan int) {}

// requiresNonNilPtr needs a non-nil pointer.
// requires: ptr != nil
func requiresNonNilPtr(ptr *int) {}

// requiresNonNilFunc needs a non-nil function.
// requires: fn != nil
func requiresNonNilFunc(fn func()) {}

// Struct for address-of tests
type DataStruct struct {
	Value int
}

// requiresNonNilStruct needs a non-nil struct pointer.
// requires: ds != nil
func requiresNonNilStruct(ds *DataStruct) {}

func testAddressOfExpressions() {
	// PASSING: Address-of local variable (&x)
	x := 5
	requiresNonNilPtr(&x) // PASS: &x is always non-nil

	data := DataStruct{Value: 42}
	requiresNonNilStruct(&data) // PASS: &data is always non-nil

	// PASSING: Address-of composite literal (&T{})
	requiresNonNilStruct(&DataStruct{})          // PASS: &DataStruct{} is non-nil
	requiresNonNilStruct(&DataStruct{Value: 10}) // PASS: &DataStruct{...} is non-nil
}

func testNewExpressions() {
	// PASSING: new() always returns non-nil
	requiresNonNilPtr(new(int))        // PASS: new(int) is non-nil
	requiresNonNilStruct(new(DataStruct)) // PASS: new(DataStruct) is non-nil
}

func testMakeExpressions() {
	// PASSING: make() always returns non-nil for slices, maps, channels
	requiresNonNilSlice(make([]int, 0))       // PASS: make([]int, 0) is non-nil
	requiresNonNilSlice(make([]int, 10))      // PASS: make([]int, 10) is non-nil
	requiresNonNilSlice(make([]int, 0, 100))  // PASS: make([]int, 0, 100) is non-nil

	requiresNonNilMap(make(map[string]int))    // PASS: make(map) is non-nil
	requiresNonNilMap(make(map[string]int, 10)) // PASS: make(map, cap) is non-nil

	requiresNonNilChan(make(chan int))    // PASS: make(chan) is non-nil
	requiresNonNilChan(make(chan int, 5)) // PASS: make(chan, cap) is non-nil
}

func testTypeConversions() {
	// PASSING: Type conversions from string to []byte are non-nil
	requiresNonNilSlice([]int{})            // PASS: empty slice literal is non-nil
	requiresNonNilSlice([]int{1, 2, 3})     // PASS: slice literal is non-nil

	// Note: []byte("string") is technically a conversion, not a literal
	// but gobound recognizes it as non-nil
}

func testFunctionLiterals() {
	// PASSING: Function literals are non-nil
	requiresNonNilFunc(func() {})                   // PASS: func literal is non-nil
	requiresNonNilFunc(func() { x := 1; _ = x })    // PASS: func literal is non-nil
}

func testNilArguments() {
	// VIOLATIONS: Explicit nil arguments
	requiresNonNilSlice(nil)  // ERROR: nil violates items != nil
	requiresNonNilMap(nil)    // ERROR: nil violates m != nil
	requiresNonNilChan(nil)   // ERROR: nil violates ch != nil
	requiresNonNilPtr(nil)    // ERROR: nil violates ptr != nil
	requiresNonNilFunc(nil)   // ERROR: nil violates fn != nil
	requiresNonNilStruct(nil) // ERROR: nil violates ds != nil
}

func testUnknownValues() {
	// WARNINGS: Cannot prove constraints for unknown values
	unknownPtr := getUnknownPtr()
	requiresNonNilPtr(unknownPtr) // WARNING: cannot prove ptr != nil

	unknownMap := getUnknownMap()
	requiresNonNilMap(unknownMap) // WARNING: cannot prove m != nil

	unknownFunc := getUnknownFunc()
	requiresNonNilFunc(unknownFunc) // WARNING: cannot prove fn != nil
}

// =============================================================================
// SLICE AND MAP LITERAL CONSTRAINTS
// =============================================================================

// processItems processes items, needs at least 2.
// requires: len(items) >= 2
func processItems(items []int) int {
	return items[0] + items[1]
}

// processPairs processes key-value pairs, needs non-empty map.
// requires: len(pairs) > 0
func processPairs(pairs map[string]int) {}

// processMatrix processes a 2D slice.
// requires: len(matrix) > 0
// requires: len(matrix[0]) > 0
func processMatrix(matrix [][]int) {}

func testSliceLiteralConstraints() {
	// PASSING: Slice literals with sufficient length
	processItems([]int{1, 2})       // PASS: len == 2 >= 2
	processItems([]int{1, 2, 3, 4}) // PASS: len == 4 >= 2

	processMatrix([][]int{{1, 2}, {3, 4}}) // PASS: outer len > 0, inner len > 0

	// VIOLATIONS: Insufficient length
	processItems([]int{1})    // ERROR: len == 1 < 2
	processItems([]int{})     // ERROR: len == 0 < 2
}

func testMapLiteralConstraints() {
	// PASSING: Map literals with entries
	processPairs(map[string]int{"a": 1})           // PASS: len == 1 > 0
	processPairs(map[string]int{"a": 1, "b": 2})   // PASS: len == 2 > 0

	// VIOLATION: Empty map literal
	processPairs(map[string]int{}) // ERROR: len == 0, violates len > 0
}

// =============================================================================
// COMBINED PATTERNS
// =============================================================================

// initializeBuffer creates and initializes a buffer.
// requires: size > 0
// returns: result != nil && len(result) == size
func initializeBuffer(size int) []byte {
	return make([]byte, size)
}

// requiresInitializedBuffer needs an initialized buffer.
// requires: buf != nil
// requires: len(buf) > 0
func requiresInitializedBuffer(buf []byte) {}

func testCombinedPatterns() {
	// Assignment tracking + non-nil recognition
	buf := make([]byte, 10)
	requiresNonNilBytes(buf) // PASS: make() is non-nil

	// Length constraints with tracked assignments
	items := []int{1, 2, 3, 4, 5}
	processItems(items)      // PASS: tracked len == 5 >= 2
	requiresMinLength(items, 3) // PASS: tracked len == 5 >= 3

	// Reassignment changes tracked length
	items = []int{1}
	processItems(items) // ERROR: tracked len == 1 < 2

	// Return value + non-nil
	initBuf := initializeBuffer(100)
	requiresInitializedBuffer(initBuf) // PASS: return guarantees != nil && len > 0
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func getUnknownSlice() []int        { return nil }
func getUnknownPtr() *int           { return nil }
func getUnknownMap() map[string]int { return nil }
func getUnknownFunc() func()        { return nil }
