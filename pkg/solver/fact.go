package solver

// CheckResult represents the outcome of checking a constraint.
type CheckResult int

const (
	Unknown   CheckResult = iota // Cannot prove either way
	Satisfied                    // Constraint is proven true
	Violated                     // Constraint is proven false
)

// String returns a human-readable string for the check result.
func (r CheckResult) String() string {
	switch r {
	case Satisfied:
		return "satisfied"
	case Violated:
		return "violated"
	default:
		return "unknown"
	}
}

// Fact represents a single known constraint about a variable.
type Fact struct {
	Variable string      // Variable name: "x", "len(s)", "ptr"
	Operator string      // ">", "<", ">=", "<=", "==", "!="
	Value    interface{} // int64, string, or nil
}

// Context holds all known facts at a program point.
type Context struct {
	Facts []Fact
}

// NewContext creates an empty context.
//
// returns: ctx != nil
func NewContext() *Context {
	return &Context{Facts: make([]Fact, 0)}
}

// AddFact adds a known fact to the context.
func (c *Context) AddFact(f Fact) {
	c.Facts = append(c.Facts, f)
}

// Clone creates a copy of the context (for branching analysis).
//
// returns: ctx != nil
func (c *Context) Clone() *Context {
	newFacts := make([]Fact, len(c.Facts))
	copy(newFacts, c.Facts)
	return &Context{Facts: newFacts}
}

// HasFact checks if a matching fact exists in the context.
// A match requires same variable, operator, and value.
func (c *Context) HasFact(variable, operator string, value interface{}) bool {
	for _, f := range c.Facts {
		if f.Variable == variable && f.Operator == operator && compareValues(f.Value, value) {
			return true
		}
	}
	return false
}

// GetFactsForVariable returns all facts about a specific variable.
func (c *Context) GetFactsForVariable(variable string) []Fact {
	var result []Fact
	for _, f := range c.Facts {
		if f.Variable == variable {
			result = append(result, f)
		}
	}
	return result
}

// compareValues compares two values for equality.
func compareValues(a, b interface{}) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	// Handle int64 comparisons
	if ai, ok := a.(int64); ok {
		if bi, ok := b.(int64); ok {
			return ai == bi
		}
	}
	// Handle string comparisons
	if as, ok := a.(string); ok {
		if bs, ok := b.(string); ok {
			return as == bs
		}
	}
	return false
}
