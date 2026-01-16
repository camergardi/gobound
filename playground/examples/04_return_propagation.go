package examples

// Return Value Propagation
//
// This example demonstrates how gobound tracks return value constraints
// through assignments and conditional returns.

// ==== BASIC RETURN CONSTRAINTS ====

// returns: result >= 0
func Abs(x int) int {
	if x < 0 {
		return -x // want "cannot prove return constraint: result >= 0"
	}
	return x
}

// returns: result > 0
func AbsPositive(x int) int {
	if x < 0 {
		return -x // want "cannot prove return constraint: result > 0"
	}
	return x // want "cannot prove return constraint: result > 0"
}

// ==== RETURN VALUE ASSIGNMENT ====

// requires: x > 0
func requiresPositive(x int) {}

func UseAbsResult() {
	result := Abs(-5)
	// result is known to be >= 0 from Abs's returns constraint
	// But requires x > 0, and >= 0 doesn't prove > 0
	requiresPositive(result) // want "cannot prove constraint: x > 0"
}

// ==== CONDITIONAL RETURNS ====

type Connection struct{}

// returns: conn != nil (when err == nil)
func Connect(addr string) (*Connection, error) {
	if addr == "" {
		return nil, ErrInvalidAddr // want "return violates constraint: conn != nil"
	}
	return &Connection{}, nil
}

var ErrInvalidAddr = errType{}

type errType struct{}

func (errType) Error() string { return "invalid address" }

// requires: conn != nil
func UseConnection(conn *Connection) {}

func UseConnectResult() {
	conn, err := Connect("localhost")
	if err != nil {
		return
	}
	// conn != nil is established because err == nil
	UseConnection(conn)
}

func UseConnectResultUnsafe() {
	conn, _ := Connect("localhost")
	// Ignored error - conn may be nil
	UseConnection(conn) // want "cannot prove constraint: conn != nil"
}

// ==== NESTED CONDITIONAL RETURNS ====

type DB struct {
	conn *Connection
}

// returns: db != nil (when err == nil)
// returns: db.conn != nil (when err == nil)
func OpenDB(addr string) (*DB, error) {
	if addr == "" {
		return nil, ErrInvalidAddr // want "return violates constraint: db != nil" "return violates constraint: db.conn != nil"
	}
	return &DB{conn: &Connection{}}, nil
}

// requires: db != nil
// requires: db.conn != nil
func Query(db *DB) {}

func UseOpenDB() {
	db, err := OpenDB("localhost")
	if err != nil {
		return
	}
	// db != nil is established, but db.conn != nil tracking is limited
	Query(db) // want "cannot prove constraint: db.conn != nil"
}

func UseOpenDBUnsafe() {
	db, _ := OpenDB("localhost")
	// Ignored error - db may be nil
	Query(db) // want "cannot prove constraint: db != nil" "cannot prove constraint: db.conn != nil"
}
