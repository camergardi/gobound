// Package complex demonstrates advanced gobound constraint patterns.
//
// Run: go vet -vettool=$(which gobound) ./examples/complex/...
// Or:  gobound ./examples/complex/...
package complex

// =============================================================================
// COMPOUND CONSTRAINTS WITH && (AND)
// =============================================================================

// validateRange ensures value is within a specified range.
// requires: min <= max
// requires: val >= min && val <= max
func validateRange(val, min, max int) int {
	return val
}

// validateCredentials checks username and password constraints.
// requires: len(username) >= 3 && len(username) <= 50
// requires: len(password) >= 8 && len(password) <= 128
func validateCredentials(username, password string) bool {
	return true
}

// requiresMultipleConditions needs all conditions to be true.
// requires: x > 0 && y > 0 && z > 0
func requiresMultipleConditions(x, y, z int) int {
	return x + y + z
}

func testAndConstraints() {
	// PASSING: All AND conditions satisfied
	validateRange(5, 0, 10)    // PASS: 0 <= 10 and 5 >= 0 && 5 <= 10
	validateRange(0, 0, 100)   // PASS: 0 <= 100 and 0 >= 0 && 0 <= 100
	validateRange(100, 0, 100) // PASS: 0 <= 100 and 100 >= 0 && 100 <= 100

	validateCredentials("alice", "password123") // PASS: len constraints met

	requiresMultipleConditions(1, 2, 3) // PASS: all positive

	// VIOLATIONS: One or more AND conditions violated
	validateRange(5, 10, 0)    // ERROR: 10 > 0, violates min <= max
	validateRange(-1, 0, 10)   // ERROR: -1 < 0, violates val >= min
	validateRange(11, 0, 10)   // ERROR: 11 > 10, violates val <= max

	validateCredentials("ab", "password123")   // ERROR: len(username) < 3
	validateCredentials("alice", "short")      // ERROR: len(password) < 8

	requiresMultipleConditions(0, 1, 1) // ERROR: x == 0, violates x > 0
	requiresMultipleConditions(1, -1, 1) // ERROR: y == -1, violates y > 0
}

// =============================================================================
// COMPOUND CONSTRAINTS WITH || (OR)
// =============================================================================

// validateStatus accepts only specific status values.
// requires: status == 200 || status == 201 || status == 204
func validateStatus(status int) bool {
	return true
}

// validateMode accepts read, write, or append modes.
// requires: mode == "r" || mode == "w" || mode == "a"
func validateMode(mode string) {}

// acceptsOutsideRange rejects values in the middle range.
// requires: val < 10 || val > 90
func acceptsOutsideRange(val int) {}

func testOrConstraints() {
	// PASSING: One OR condition is true
	validateStatus(200) // PASS: status == 200
	validateStatus(201) // PASS: status == 201
	validateStatus(204) // PASS: status == 204

	validateMode("r") // PASS: mode == "r"
	validateMode("w") // PASS: mode == "w"
	validateMode("a") // PASS: mode == "a"

	acceptsOutsideRange(5)   // PASS: 5 < 10
	acceptsOutsideRange(95)  // PASS: 95 > 90

	// VIOLATIONS: No OR condition is true
	validateStatus(404) // ERROR: not 200, 201, or 204
	validateStatus(500) // ERROR: not 200, 201, or 204

	validateMode("x") // ERROR: not "r", "w", or "a"
	validateMode("")  // ERROR: empty string

	acceptsOutsideRange(50) // ERROR: 50 is not < 10 and not > 90
}

// =============================================================================
// MIXED && AND || CONSTRAINTS
// =============================================================================

// validatePortRange checks port is in valid range with common ports.
// requires: (port > 0 && port <= 1024) || (port >= 8000 && port <= 9000)
func validatePortRange(port int) {}

// validateInput checks input is either empty or within length bounds.
// requires: len(s) == 0 || (len(s) >= 5 && len(s) <= 100)
func validateInput(s string) {}

func testMixedConstraints() {
	// PASSING: One of the OR branches satisfied
	validatePortRange(80)   // PASS: 80 > 0 && 80 <= 1024
	validatePortRange(443)  // PASS: 443 > 0 && 443 <= 1024
	validatePortRange(8080) // PASS: 8080 >= 8000 && 8080 <= 9000
	validatePortRange(9000) // PASS: 9000 >= 8000 && 9000 <= 9000

	validateInput("")           // PASS: len == 0
	validateInput("hello")      // PASS: len >= 5
	validateInput("hello world") // PASS: len >= 5 && len <= 100

	// VIOLATIONS: Neither OR branch satisfied
	validatePortRange(2000) // ERROR: not in [1,1024] and not in [8000,9000]
	validatePortRange(0)    // ERROR: 0 is not > 0

	validateInput("hi") // ERROR: len > 0 but len < 5
}

// =============================================================================
// NESTED FUNCTION CALLS WITH CONSTRAINT PROPAGATION
// =============================================================================

// normalize clamps a value to [0, 1] range.
// requires: val >= 0 && val <= 1
// returns: result >= 0 && result <= 1
func normalize(val float64) float64 {
	return val
}

// scale multiplies a normalized value by a factor.
// requires: val >= 0 && val <= 1
// requires: factor > 0
// returns: result >= 0
func scale(val float64, factor float64) float64 {
	return val * factor
}

// applyGain applies gain to a normalized signal.
// requires: signal >= 0 && signal <= 1
// requires: gain >= 0 && gain <= 2
func applyGain(signal, gain float64) float64 {
	return signal * gain
}

func testNestedCalls() {
	// PASSING: Constraints propagate through nested calls
	scale(normalize(0.5), 10) // PASS: normalize returns [0,1], factor is 10

	// Chained operations with tracked values
	val := 0.5
	scaled := scale(normalize(val), 2.0) // PASS: val is 0.5, factor is 2.0
	_ = scaled

	// WARNINGS: Cannot prove constraints from function returns
	x := getUnknownFloat()
	scale(normalize(x), 10) // WARNING: cannot prove x >= 0 && x <= 1
}

// =============================================================================
// MULTIPLE RETURN VALUES WITH CONDITIONAL CONSTRAINTS
// =============================================================================

// parseAndValidate parses and validates input, returning validated data.
// returns: data != nil && len(data) > 0 (when err == nil)
func parseAndValidate(input string) ([]byte, error) {
	if input == "" {
		return nil, &ParseError{"empty input"}
	}
	return []byte(input), nil
}

// loadAndTransform loads data and applies transformation.
// returns: result >= 0 (when err == nil)
func loadAndTransform(id int) (int, error) {
	if id <= 0 {
		return -1, &ParseError{"invalid id"}
	}
	return id * 2, nil
}

// ParseError represents a parsing error.
type ParseError struct{ msg string }

func (e *ParseError) Error() string { return e.msg }

// requiresNonEmptyData needs non-empty data.
// requires: data != nil && len(data) > 0
func requiresNonEmptyData(data []byte) {}

// requiresNonNegativeVal needs a non-negative value.
// requires: val >= 0
func requiresNonNegativeVal(val int) {}

func testMultipleReturnsWithConditions() {
	// PASSING: Error checked, so conditional constraint applies
	data, err := parseAndValidate("test")
	if err != nil {
		return
	}
	requiresNonEmptyData(data) // PASS: after error check, data != nil && len > 0

	// PASSING: Another example with different constraint
	result, err2 := loadAndTransform(5)
	if err2 != nil {
		return
	}
	requiresNonNegativeVal(result) // PASS: after error check, result >= 0

	// WARNING: Without error check, cannot prove constraint
	data2, _ := parseAndValidate("test")
	requiresNonEmptyData(data2) // WARNING: cannot prove data != nil && len(data) > 0
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func getUnknownFloat() float64 { return 0.5 }
