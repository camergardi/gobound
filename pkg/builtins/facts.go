// Package builtins provides facts about Go builtin functions.
// This mirrors the structure of pkg/stdlib/facts.go but for builtins like
// len, cap, make, new, etc.
package builtins

import "github.com/gobound/gobound/pkg/types"

// BuiltinFact describes properties of a Go builtin function.
type BuiltinFact struct {
	Name        string
	ReturnFacts []ReturnFact
	Description string
}

// ReturnFact describes a constraint guaranteed by a builtin's return value.
type ReturnFact struct {
	Position   int              // Which return value (0-indexed)
	Constraint types.Constraint // The guaranteed constraint
}

var builtinFacts = make(map[string]*BuiltinFact)

func init() {
	registerBuiltinFacts()
}

func registerBuiltinFacts() {
	// Memory allocation - always non-nil
	Register(&BuiltinFact{
		Name:        "new",
		Description: "allocates zeroed storage and returns a pointer; never returns nil",
		ReturnFacts: []ReturnFact{{
			Position:   0,
			Constraint: types.Constraint{Variable: "result", Operator: "!=", Value: "nil"},
		}},
	})

	Register(&BuiltinFact{
		Name:        "make",
		Description: "allocates and initializes slices, maps, or channels; never returns nil",
		ReturnFacts: []ReturnFact{{
			Position:   0,
			Constraint: types.Constraint{Variable: "result", Operator: "!=", Value: "nil"},
		}},
	})

	// len/cap always return >= 0
	Register(&BuiltinFact{
		Name:        "len",
		Description: "returns the length of arrays, slices, maps, strings, or channels; always >= 0",
		ReturnFacts: []ReturnFact{{
			Position:   0,
			Constraint: types.Constraint{Variable: "result", Operator: ">=", Value: "0"},
		}},
	})

	Register(&BuiltinFact{
		Name:        "cap",
		Description: "returns the capacity of slices or channels; always >= 0",
		ReturnFacts: []ReturnFact{{
			Position:   0,
			Constraint: types.Constraint{Variable: "result", Operator: ">=", Value: "0"},
		}},
	})
}

// Register adds a builtin fact to the registry.
func Register(fact *BuiltinFact) {
	builtinFacts[fact.Name] = fact
}

// Lookup returns the fact for a builtin function, or nil if not found.
func Lookup(name string) *BuiltinFact {
	return builtinFacts[name]
}

// SatisfiesConstraint checks if a builtin's return value satisfies a constraint.
func SatisfiesConstraint(name string, position int, constraint types.Constraint) bool {
	fact := Lookup(name)
	if fact == nil {
		return false
	}
	for _, rf := range fact.ReturnFacts {
		if rf.Position == position {
			// Check if the builtin's fact implies the required constraint
			return factImpliesConstraint(rf.Constraint, constraint)
		}
	}
	return false
}

// factImpliesConstraint checks if a known fact implies the required constraint.
func factImpliesConstraint(fact, required types.Constraint) bool {
	// Direct match: fact: result >= 0, required: result >= 0
	if fact.Operator == required.Operator && fact.Value == required.Value {
		return true
	}

	// fact: result >= 0, required: result > -1 → satisfied
	if fact.Operator == ">=" && fact.Value == "0" {
		if required.Operator == ">" && required.Value == "-1" {
			return true
		}
	}

	// fact: result != nil, required: result != nil → satisfied
	if fact.Operator == "!=" && fact.Value == "nil" &&
		required.Operator == "!=" && required.Value == "nil" {
		return true
	}

	return false
}

// ReturnsNonNil checks if a builtin is guaranteed to return non-nil at position 0.
// This is a convenience method for the common case.
func ReturnsNonNil(name string) bool {
	return SatisfiesConstraint(name, 0, types.Constraint{Operator: "!=", Value: "nil"})
}

// ReturnsNonNegative checks if a builtin is guaranteed to return >= 0 at position 0.
// This is a convenience method for the common case.
func ReturnsNonNegative(name string) bool {
	return SatisfiesConstraint(name, 0, types.Constraint{Operator: ">=", Value: "0"})
}
