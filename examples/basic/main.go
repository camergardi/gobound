// Package main demonstrates basic gobound constraint checking.
//
// Run: go vet -vettool=$(which gobound) ./examples/basic/...
// Or:  gobound ./examples/basic/...
package main

import "fmt"

// =============================================================================
// EXAMPLE 1: Basic Preconditions (requires)
// =============================================================================

// safeDivide performs division with a non-zero divisor constraint.
// requires: divisor != 0
func safeDivide(dividend, divisor int) int {
	return dividend / divisor
}

// greet creates a greeting for a non-empty name.
// requires: name != ""
func greet(name string) string {
	return "Hello, " + name
}

// processData processes non-nil byte data.
// requires: data != nil
func processData(data []byte) int {
	return len(data)
}

// =============================================================================
// EXAMPLE 2: Postconditions (returns)
// =============================================================================

// absolute returns the absolute value, always non-negative.
// returns: result >= 0
func absolute(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// newConfig creates a new configuration, never returns nil.
// returns: cfg != nil
func newConfig() *Config {
	return &Config{Name: "default"}
}

// Config represents application configuration.
type Config struct {
	Name string
}

// =============================================================================
// EXAMPLE 3: Conditional Returns (error handling)
// =============================================================================

// parseConfig parses config data, returning non-nil config when successful.
// returns: result != nil (when err == nil)
func parseConfig(data []byte) (*Config, error) {
	if len(data) == 0 {
		return nil, &ConfigError{"empty data"}
	}
	return &Config{Name: string(data)}, nil
}

// ConfigError represents a configuration error.
type ConfigError struct{ msg string }

func (e *ConfigError) Error() string { return e.msg }

// =============================================================================
// DEMO: Calls that PASS
// =============================================================================

func passingExamples() {
	// Literal values that satisfy constraints
	safeDivide(10, 2)      // PASS: 2 != 0
	greet("Alice")         // PASS: "Alice" != ""
	processData([]byte{1}) // PASS: slice literal is non-nil

	// Tracked assignments
	x := 5
	safeDivide(10, x) // PASS: x == 5, and 5 != 0

	// Non-nil expressions are recognized
	processData([]byte("hello"))  // PASS: []byte() always non-nil
	processData(make([]byte, 10)) // PASS: make() always non-nil

	// Return constraint propagation
	cfg := newConfig()
	useConfig(cfg) // PASS: newConfig guarantees cfg != nil

	// Error-path awareness
	data, err := parseConfig([]byte("test"))
	if err != nil {
		return
	}
	useConfig(data) // PASS: after error check, data != nil
}

// useConfig uses a configuration.
// requires: cfg != nil
func useConfig(cfg *Config) string {
	return cfg.Name
}

// =============================================================================
// DEMO: Calls that FAIL (violations)
// =============================================================================

func failingExamples() {
	safeDivide(10, 0) // ERROR: 0 == 0, violates divisor != 0
	greet("")         // ERROR: "" == "", violates name != ""
	processData(nil)  // ERROR: nil is nil, violates data != nil

	// Tracked assignment with bad value
	x := 0
	safeDivide(10, x) // ERROR: x == 0, violates divisor != 0
}

// =============================================================================
// DEMO: Calls that WARN (cannot prove)
// =============================================================================

func warningExamples(unknownValue int, maybeNil []byte) {
	safeDivide(10, unknownValue) // WARNING: cannot prove unknownValue != 0
	processData(maybeNil)        // WARNING: cannot prove maybeNil != nil

	// Silence warnings with assumes
	// assumes: unknownValue != 0
	safeDivide(10, unknownValue) // PASS: assumed valid
}

func main() {
	fmt.Println("gobound basic examples")
	passingExamples()
}
