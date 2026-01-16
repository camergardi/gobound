package examples

// Return Value Propagation
//
// Gobound propagates return constraints to callers, but only when the
// function's implementation can prove it satisfies the constraint.
// If gobound can't verify a function meets its return constraint,
// callers won't benefit from the propagation.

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
// NOTE: Abs/AbsPositive can't prove their return constraints (gobound doesn't
// reason about -x >= 0 when x < 0), so callers don't benefit from propagation.
func TestReturnPropagation(x int) {
	result := Abs(x)
	requiresNonNegative(result) // want "cannot prove" (Abs can't prove its constraint)
	requiresPositive(result)    // want "cannot prove: x > 0"

	positiveResult := AbsPositive(x)
	requiresPositive(positiveResult) // want "cannot prove" (AbsPositive can't prove its constraint)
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
	UseConnection(conn) // OK: err == nil + early return proves conn != nil

	// INCORRECT: ignore error
	conn2, _ := Connect("localhost")
	UseConnection(conn2) // want "cannot prove: conn != nil"
}

// CHAINED RETURNS
// NOTE: Field constraints (db.conn != nil) are not yet supported (Task 2.8).
// The db.conn constraint below is ignored by gobound.
//
// returns: db != nil (when err == nil)
// returns: db.conn != nil (when err == nil)
func OpenDatabase(host string) (*Database, error) {
	conn, err := Connect(host)
	if err != nil {
		return nil, err
	}
	return &Database{conn: conn}, nil
}

// NOTE: db.conn constraint is ignored (field constraints not supported)
// requires: db != nil
// requires: db.conn != nil
func Query(db *Database) {}

func TestChainedReturn() {
	db, err := OpenDatabase("localhost")
	if err != nil {
		return
	}
	Query(db) // OK: db != nil works (db.conn constraint is ignored)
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
