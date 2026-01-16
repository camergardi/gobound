// Package complex demonstrates advanced gobound constraint patterns.
//
// This file focuses on error handling idioms and how gobound tracks error state.
package complex

import "errors"

// =============================================================================
// BASIC ERROR HANDLING IDIOMS
// =============================================================================

// Config represents application configuration.
type Config struct {
	Name    string
	Timeout int
}

// useConfig processes a configuration object.
// requires: cfg != nil
func useConfig(cfg *Config) string {
	return cfg.Name
}

// loadConfig loads configuration from a source.
// returns: cfg != nil (when err == nil)
func loadConfig(source string) (*Config, error) {
	if source == "" {
		return nil, errors.New("empty source")
	}
	return &Config{Name: source, Timeout: 30}, nil
}

// The standard Go error check pattern: if err != nil { return ... }
func testStandardErrorCheck() error {
	cfg, err := loadConfig("app.yaml")
	if err != nil {
		return err // Early return on error
	}
	useConfig(cfg) // PASS: after error check, cfg is known non-nil
	return nil
}

// Multiple error checks in sequence
func testMultipleErrorChecks() error {
	cfg1, err := loadConfig("primary.yaml")
	if err != nil {
		return err
	}
	useConfig(cfg1) // PASS: first error check passed

	cfg2, err := loadConfig("secondary.yaml")
	if err != nil {
		return err
	}
	useConfig(cfg2) // PASS: second error check passed

	// Both configs are usable here
	_ = cfg1.Name + cfg2.Name // PASS: both are non-nil
	return nil
}

// =============================================================================
// RETURN PROPAGATION WITH (when err == nil) SYNTAX
// =============================================================================

// User represents a user account.
type User struct {
	ID   int
	Name string
}

// useUser processes a user.
// requires: u != nil
func useUser(u *User) {}

// getUser retrieves a user by ID.
// returns: user != nil (when err == nil)
func getUser(id int) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid user id")
	}
	return &User{ID: id, Name: "User"}, nil
}

// getActiveUser retrieves an active user.
// returns: user != nil (when err == nil)
func getActiveUser(id int) (*User, error) {
	user, err := getUser(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// validateUser validates user data.
// returns: valid == true (when err == nil)
func validateUser(u *User) (bool, error) {
	if u == nil {
		return false, errors.New("nil user")
	}
	if u.Name == "" {
		return false, errors.New("empty name")
	}
	return true, nil
}

func testReturnPropagation() error {
	// Direct function call with error check
	user, err := getUser(1)
	if err != nil {
		return err
	}
	useUser(user) // PASS: getUser guarantees user != nil when err == nil

	// Nested function call propagates constraints
	activeUser, err := getActiveUser(2)
	if err != nil {
		return err
	}
	useUser(activeUser) // PASS: getActiveUser also guarantees != nil when err == nil

	return nil
}

// =============================================================================
// ERROR STATE TRACKING ACROSS BRANCHES
// =============================================================================

// Connection represents a network connection.
type Connection struct {
	Host string
	Port int
}

// useConnection uses a connection.
// requires: conn != nil
func useConnection(conn *Connection) {}

// connect establishes a connection.
// returns: conn != nil (when err == nil)
func connect(host string) (*Connection, error) {
	if host == "" {
		return nil, errors.New("empty host")
	}
	return &Connection{Host: host, Port: 80}, nil
}

// Error check with continue in loop
func testErrorWithContinue() {
	hosts := []string{"host1", "host2", "host3"}
	for _, host := range hosts {
		conn, err := connect(host)
		if err != nil {
			continue // Skip failed connections
		}
		useConnection(conn) // PASS: error check with continue
	}
}

// Error check with break in loop
func testErrorWithBreak() {
	hosts := []string{"host1", "host2", "host3"}
	for _, host := range hosts {
		conn, err := connect(host)
		if err != nil {
			break // Stop on first error
		}
		useConnection(conn) // PASS: error check with break
	}
}

// Error check with panic
func testErrorWithPanic() {
	conn, err := connect("critical-host")
	if err != nil {
		panic(err) // Panic terminates function
	}
	useConnection(conn) // PASS: panic exits, so conn must be non-nil here
}

// =============================================================================
// COMMON PITFALLS AND WARNINGS
// =============================================================================

// Error check must come BEFORE using the value
func testErrorCheckAfterUse() {
	cfg, err := loadConfig("app.yaml")
	useConfig(cfg) // WARNING: cannot prove cfg != nil (error not yet checked)
	if err != nil {
		return
	}
	// Too late! Already used cfg before error check
}

// Ignoring error doesn't give us facts
func testIgnoredError() {
	cfg, _ := loadConfig("app.yaml") // Error ignored with blank identifier
	useConfig(cfg) // WARNING: cannot prove cfg != nil
}

// Checking a different error variable doesn't help
func testDifferentErrorVariable() error {
	cfg, err := loadConfig("app.yaml")
	otherErr := loadSomethingElse()
	if otherErr != nil { // Wrong! Checking otherErr, not err
		return otherErr
	}
	_ = err
	useConfig(cfg) // WARNING: cannot prove cfg != nil (err was not checked)
	return nil
}

func loadSomethingElse() error { return nil }

// =============================================================================
// ADVANCED ERROR PATTERNS
// =============================================================================

// Result wraps a value with potential error.
type Result struct {
	Value int
	Err   error
}

// getResult returns a result.
// returns: r.Err == nil (when r.Value >= 0)
func getResult(input int) Result {
	if input < 0 {
		return Result{Value: -1, Err: errors.New("negative input")}
	}
	return Result{Value: input * 2, Err: nil}
}

// requiresPositiveVal needs a positive value.
// requires: val > 0
func requiresPositiveVal(val int) {}

// Checking error field in struct
func testStructErrorField() {
	result := getResult(5)
	if result.Err != nil {
		return
	}
	// After checking result.Err, we know result.Value >= 0
	// However, this pattern is more complex than the standard (val, err) pattern
	requiresPositiveVal(result.Value) // May need explicit assumes for complex cases
}

// Wrapping errors while preserving constraints
func testErrorWrapping() error {
	cfg, err := loadConfig("app.yaml")
	if err != nil {
		// Wrapping the error preserves the early return semantics
		return errors.New("failed to load config: " + err.Error())
	}
	useConfig(cfg) // PASS: error was checked and returned
	return nil
}

// Multiple assignments between error check and use
func testInterleavedAssignments() error {
	cfg, err := loadConfig("primary.yaml")

	// Some other operations between assignment and check
	x := 42
	y := x * 2
	_ = y

	if err != nil {
		return err
	}

	// cfg is still known to be non-nil after the interleaved operations
	useConfig(cfg) // PASS: error check accounts for cfg assignment
	return nil
}

// =============================================================================
// CASCADING ERROR CHECKS
// =============================================================================

// Database represents a database connection.
type Database struct {
	Name string
}

// Transaction represents a database transaction.
type Transaction struct {
	ID int
}

// openDB opens a database.
// returns: db != nil (when err == nil)
func openDB(name string) (*Database, error) {
	if name == "" {
		return nil, errors.New("empty name")
	}
	return &Database{Name: name}, nil
}

// beginTx starts a transaction.
// requires: db != nil
// returns: tx != nil (when err == nil)
func beginTx(db *Database) (*Transaction, error) {
	return &Transaction{ID: 1}, nil
}

// useTx uses a transaction.
// requires: tx != nil
func useTx(tx *Transaction) {}

// Chain of error checks builds up constraints
func testCascadingErrorChecks() error {
	db, err := openDB("mydb")
	if err != nil {
		return err
	}
	// db is now known to be non-nil

	tx, err := beginTx(db) // PASS: db != nil from error check
	if err != nil {
		return err
	}
	// tx is now known to be non-nil

	useTx(tx) // PASS: tx != nil from second error check
	return nil
}
