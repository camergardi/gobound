package examples

// Return Value Propagation
//
// This example shows how gobound tracks constraints through
// function return values and how they propagate to callers.

import "errors"

type Connection struct {
	Host string
}

type Database struct {
	conn *Connection
}

// returns: result >= 0
func Abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// returns: result > 0
func AbsPositive(x int) int {
	if x == 0 {
		return 1
	}
	if x < 0 {
		return -x
	}
	return x
}

// requires: x > 0
func requiresPositive(x int) {}

// requires: x >= 0
func requiresNonNegative(x int) {}

// PROPAGATION TEST: return constraints flow to callers
func TestReturnPropagation(x int) {
	result := Abs(x)
	requiresNonNegative(result) // OK: Abs returns >= 0
	requiresPositive(result)    // want "cannot prove: x > 0" (Abs can return 0)

	positiveResult := AbsPositive(x)
	requiresPositive(positiveResult) // OK: AbsPositive returns > 0
}

// CONDITIONAL RETURNS
// returns: conn != nil (when err == nil)
func Connect(host string) (*Connection, error) {
	if host == "" {
		return nil, errors.New("empty host")
	}
	return &Connection{Host: host}, nil
}

// requires: conn != nil
func UseConnection(conn *Connection) {}

func TestConditionalReturn() {
	// CORRECT: check error before using result
	conn, err := Connect("localhost")
	if err != nil {
		return
	}
	UseConnection(conn) // OK: err == nil means conn != nil

	// INCORRECT: ignore error
	conn2, _ := Connect("localhost")
	UseConnection(conn2) // want "cannot prove: conn != nil"
}

// CHAINED RETURNS
// returns: db != nil (when err == nil)
// returns: db.conn != nil (when err == nil)
func OpenDatabase(host string) (*Database, error) {
	conn, err := Connect(host)
	if err != nil {
		return nil, err
	}
	return &Database{conn: conn}, nil
}

// requires: db != nil
// requires: db.conn != nil
func Query(db *Database) {}

func TestChainedReturn() {
	db, err := OpenDatabase("localhost")
	if err != nil {
		return
	}
	Query(db) // OK: both db != nil and db.conn != nil
}

// MULTIPLE RETURN VALUES
// returns: a > 0
// returns: b > 0
func TwoPositives() (int, int) {
	return 1, 2
}

func TestMultipleReturns() {
	a, b := TwoPositives()
	requiresPositive(a) // OK: a > 0
	requiresPositive(b) // OK: b > 0
}

// NAMED RETURNS
// returns: result > 0
func NamedReturn(x int) (result int) {
	result = 1
	if x > 0 {
		result = x
	}
	return // returns result which is >= 1, so > 0
}

func TestNamedReturn(x int) {
	r := NamedReturn(x)
	requiresPositive(r) // OK: NamedReturn guarantees > 0
}
