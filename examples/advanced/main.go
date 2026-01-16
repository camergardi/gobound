// Package main demonstrates advanced gobound constraint features.
//
// Run: go vet -vettool=$(which gobound) ./examples/advanced/...
// Or:  gobound ./examples/advanced/...
package main

// =============================================================================
// FEATURE 1: Method Receiver Constraints
// =============================================================================

// Buffer represents a data buffer with constraints on the receiver.
type Buffer struct {
	data []byte
}

// Write writes data to the buffer. Receiver must not be nil.
// requires: b != nil
// requires: data != nil
func (b *Buffer) Write(data []byte) int {
	b.data = append(b.data, data...)
	return len(data)
}

// Read reads from the buffer. Receiver must not be nil.
// requires: b != nil
// returns: result != nil
func (b *Buffer) Read() []byte {
	return b.data
}

func methodReceiverExample() {
	buf := &Buffer{}
	buf.Write([]byte("hello")) // PASS: buf is &Buffer{}, non-nil
	_ = buf.Read()             // PASS: buf is non-nil

	var nilBuf *Buffer
	nilBuf.Write([]byte("x")) // WARNING: cannot prove nilBuf != nil
}

// =============================================================================
// FEATURE 2: Compound Constraints (&&, ||)
// =============================================================================

// clamp restricts a value to a range.
// requires: min <= max
// requires: val >= min && val <= max
func clamp(val, min, max int) int {
	if val < min {
		return min
	}
	if val > max {
		return max
	}
	return val
}

// validatePort checks if a port is in valid range.
// requires: port > 0 && port <= 65535
func validatePort(port int) bool {
	return port > 0 && port <= 65535
}

func compoundExample() {
	clamp(5, 0, 10)   // PASS: 0 <= 10 and 5 >= 0 && 5 <= 10
	validatePort(80)  // PASS: 80 > 0 && 80 <= 65535
	validatePort(443) // PASS: 443 > 0 && 443 <= 65535

	clamp(5, 10, 0)   // ERROR: 10 > 0, violates min <= max
	validatePort(0)   // ERROR: 0 == 0, violates port > 0
}

// =============================================================================
// FEATURE 3: len() Constraint Verification
// =============================================================================

// first returns the first element of a non-empty slice.
// requires: len(items) > 0
func first(items []int) int {
	return items[0]
}

// last returns the last element of a non-empty slice.
// requires: len(items) > 0
func last(items []int) int {
	return items[len(items)-1]
}

// join concatenates strings with non-empty separator.
// requires: len(sep) > 0
func join(parts []string, sep string) string {
	if len(parts) == 0 {
		return ""
	}
	result := parts[0]
	for _, p := range parts[1:] {
		result += sep + p
	}
	return result
}

func lenConstraintExample() {
	first([]int{1, 2, 3}) // PASS: slice has 3 elements
	last([]int{1})        // PASS: slice has 1 element
	join(nil, ",")        // PASS: len(",") == 1 > 0

	first([]int{}) // ERROR: empty slice, len == 0
}

// =============================================================================
// FEATURE 4: Assignment Tracking
// =============================================================================

// requires: x > 0
func needsPositive(x int) {}

// requires: s != ""
func needsNonEmpty(s string) {}

func assignmentTrackingExample() {
	// Direct assignments are tracked
	x := 5
	needsPositive(x) // PASS: x == 5, 5 > 0

	// Reassignments update the fact
	x = 10
	needsPositive(x) // PASS: x == 10, 10 > 0

	x = -1
	needsPositive(x) // ERROR: x == -1, -1 < 0

	// String assignments
	name := "Alice"
	needsNonEmpty(name) // PASS: name == "Alice"
}

// =============================================================================
// FEATURE 5: Return Propagation with Error Handling
// =============================================================================

// loadUser loads a user from storage.
// returns: user != nil (when err == nil)
func loadUser(id int) (*User, error) {
	if id <= 0 {
		return nil, &UserError{"invalid id"}
	}
	return &User{ID: id, Name: "User"}, nil
}

// User represents a user.
type User struct {
	ID   int
	Name string
}

// UserError represents a user operation error.
type UserError struct{ msg string }

func (e *UserError) Error() string { return e.msg }

// requires: u != nil
func sendEmail(u *User) {}

func errorHandlingExample() {
	// Pattern 1: Error check then use
	user, err := loadUser(1)
	if err != nil {
		return
	}
	sendEmail(user) // PASS: after error check, user != nil

	// Pattern 2: Early return on error
	user2, err2 := loadUser(2)
	if err2 != nil {
		panic(err2)
	}
	sendEmail(user2) // PASS: panic exits, so user2 != nil here
}

// =============================================================================
// FEATURE 6: Ignore Directives
// =============================================================================

func ignoreDirectiveExample(unknown int) {
	needsPositive(unknown) // WARNING: cannot prove

	// gobound:ignore
	needsPositive(unknown) // Ignored - no warning

	// gobound:ignore reason: validated externally
	needsPositive(unknown) // Ignored with reason
}

func main() {
	methodReceiverExample()
	compoundExample()
	lenConstraintExample()
	assignmentTrackingExample()
	errorHandlingExample()
	ignoreDirectiveExample(0)
}
