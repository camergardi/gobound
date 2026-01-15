// Package types defines shared types for the gobound constraint system.
package types

// Constraint represents a single constraint expression.
type Constraint struct {
	Raw       string       // Original comment text: "x > 0" or "x != nil (when err == nil)"
	Variable  string       // Variable name: "x"
	Operator  string       // Operator: ">", "<", ">=", "<=", "==", "!="
	Value     string       // Compared value: "0", "nil", "len(s)"
	Kind      string       // "requires", "returns", "assumes"
	Logic     string       // "", "&&", "||" for compound
	Children  []Constraint // Sub-constraints for compound expressions
	File      string       // Source file path
	Line      int          // Line number in source
	Column    int          // Column number
	Condition *Constraint  // Optional condition for when this constraint applies: "(when err == nil)"
}

// Diagnostic represents an error or warning from the solver.
type Diagnostic struct {
	Level      string     // "error", "warning"
	Message    string     // Human-readable message
	File       string
	Line       int
	Column     int
	Constraint Constraint // The constraint that caused this
	Suggestion string     // Optional fix suggestion for warnings (empty for errors)
	FuncName   string     // Name of the function being called (for call site errors)
	CallExpr   string     // String representation of the call expression, e.g. "Process(value)"
}

// ConstraintSet contains all constraints from a single file.
type ConstraintSet struct {
	File        string
	Package     string
	Constraints []Constraint
}
