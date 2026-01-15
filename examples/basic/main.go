// Package main demonstrates gobound constraint annotations.
package main

import "fmt"

// divide divides a by b.
// requires: b != 0
// returns: result >= 0
func divide(a, b int) int {
	if b == 0 {
		return 0
	}
	return a / b
}

// process validates and processes a value.
// requires: x > 0
// requires: name != ""
func process(x int, name string) {
	fmt.Printf("Processing %s with value %d\n", name, x)
}

// fetchConfig returns a configuration.
// returns: cfg != nil
func fetchConfig() *Config {
	return &Config{Value: 42}
}

// Config represents application configuration.
type Config struct {
	Value int
}

func main() {
	// This should PASS - literal 5 satisfies x > 0
	process(5, "test")

	// This should ERROR - literal -1 violates x > 0
	process(-1, "negative")

	// This should ERROR - literal 0 violates b != 0
	result := divide(10, 0)
	fmt.Println(result)

	// This should PASS - cfg != nil is satisfied
	cfg := fetchConfig()
	// assumes: cfg != nil
	fmt.Println(cfg.Value)
}
