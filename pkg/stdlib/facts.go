// Package stdlib provides built-in knowledge about standard library functions.
//
// This package contains facts about standard library function return values
// and behaviors that the constraint analyzer can use to reduce false positives.
// For example, strings.Split always returns a non-nil slice, and os.ReadFile
// returns non-nil bytes when err == nil.
//
// Design for extensibility:
// - Facts are stored in a map keyed by full function path (e.g., "os.ReadFile")
// - Users can add their own facts via configuration (future feature)
// - The structure supports conditional constraints (e.g., "when err == nil")
package stdlib

import "github.com/gobound/gobound/pkg/types"

// ReturnFact describes a constraint on a function's return value.
type ReturnFact struct {
	// Position is the 0-based index of the return value this fact applies to.
	// For example, os.ReadFile returns ([]byte, error), so position 0 is the []byte.
	Position int

	// Constraint describes what is known about this return value.
	// The Variable field uses "result" as a placeholder for the return value.
	Constraint types.Constraint

	// Condition is an optional constraint that must be satisfied for this fact to apply.
	// For example, "err == nil" means the fact only applies when the error is nil.
	// If nil, the fact always applies.
	Condition *types.Constraint
}

// FunctionFact contains all known facts about a standard library function.
type FunctionFact struct {
	// Path is the full function path, e.g., "os.ReadFile", "strings.Split".
	Path string

	// Package is the package name, e.g., "os", "strings".
	Package string

	// Function is the function name without package, e.g., "ReadFile", "Split".
	Function string

	// ReturnFacts describes constraints on the function's return values.
	ReturnFacts []ReturnFact

	// AlwaysNonNil indicates which return positions are always non-nil.
	// This is a convenience for the common case where a return is never nil.
	// The key is the 0-based position of the return value.
	AlwaysNonNil map[int]bool

	// Description provides human-readable documentation of this fact.
	Description string
}

// stdlibFacts is the internal map of all known stdlib function facts.
// Key is the full function path (e.g., "os.ReadFile").
var stdlibFacts map[string]*FunctionFact

// init initializes the stdlibFacts map with built-in knowledge.
func init() {
	stdlibFacts = make(map[string]*FunctionFact)
	registerBuiltinFacts()
}

// registerBuiltinFacts registers all built-in stdlib function facts.
func registerBuiltinFacts() {
	// Error when err == nil condition
	errNilCondition := &types.Constraint{
		Variable: "err",
		Operator: "==",
		Value:    "nil",
		Raw:      "err == nil",
	}

	// os.ReadFile - returns ([]byte, error), bytes != nil when err == nil
	Register(&FunctionFact{
		Path:     "os.ReadFile",
		Package:  "os",
		Function: "ReadFile",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "os.ReadFile returns ([]byte, error). Bytes are non-nil when err == nil.",
	})

	// os.Open - returns (*os.File, error), file != nil when err == nil
	Register(&FunctionFact{
		Path:     "os.Open",
		Package:  "os",
		Function: "Open",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "os.Open returns (*os.File, error). File is non-nil when err == nil.",
	})

	// os.Create - returns (*os.File, error), file != nil when err == nil
	Register(&FunctionFact{
		Path:     "os.Create",
		Package:  "os",
		Function: "Create",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "os.Create returns (*os.File, error). File is non-nil when err == nil.",
	})

	// os.OpenFile - returns (*os.File, error), file != nil when err == nil
	Register(&FunctionFact{
		Path:     "os.OpenFile",
		Package:  "os",
		Function: "OpenFile",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "os.OpenFile returns (*os.File, error). File is non-nil when err == nil.",
	})

	// json.Marshal - returns ([]byte, error), bytes != nil when err == nil
	Register(&FunctionFact{
		Path:     "json.Marshal",
		Package:  "json",
		Function: "Marshal",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "json.Marshal returns ([]byte, error). Bytes are non-nil when err == nil.",
	})

	// json.MarshalIndent - returns ([]byte, error), bytes != nil when err == nil
	Register(&FunctionFact{
		Path:     "json.MarshalIndent",
		Package:  "json",
		Function: "MarshalIndent",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "json.MarshalIndent returns ([]byte, error). Bytes are non-nil when err == nil.",
	})

	// json.Unmarshal - returns error (no non-nil guarantee on output, it's passed by pointer)
	Register(&FunctionFact{
		Path:        "json.Unmarshal",
		Package:     "json",
		Function:    "Unmarshal",
		ReturnFacts: []ReturnFact{}, // Only returns error
		Description: "json.Unmarshal returns error. The unmarshaled value is passed by pointer.",
	})

	// strings.Split - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "strings.Split",
		Package:  "strings",
		Function: "Split",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil, // Always applies
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "strings.Split always returns a non-nil slice (may be empty, but never nil).",
	})

	// strings.SplitN - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "strings.SplitN",
		Package:  "strings",
		Function: "SplitN",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "strings.SplitN always returns a non-nil slice.",
	})

	// strings.SplitAfter - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "strings.SplitAfter",
		Package:  "strings",
		Function: "SplitAfter",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "strings.SplitAfter always returns a non-nil slice.",
	})

	// strings.Fields - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "strings.Fields",
		Package:  "strings",
		Function: "Fields",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "strings.Fields always returns a non-nil slice.",
	})

	// strings.Join - always returns string (never nil in Go, but non-empty if parts non-empty)
	// Note: strings are value types in Go and can never be nil, but we document the behavior
	Register(&FunctionFact{
		Path:        "strings.Join",
		Package:     "strings",
		Function:    "Join",
		ReturnFacts: []ReturnFact{},                         // String return, always valid
		Description: "strings.Join always returns a string.", // Strings cannot be nil in Go
	})

	// fmt.Sprintf - always returns string
	Register(&FunctionFact{
		Path:        "fmt.Sprintf",
		Package:     "fmt",
		Function:    "Sprintf",
		ReturnFacts: []ReturnFact{},
		Description: "fmt.Sprintf always returns a string.",
	})

	// fmt.Sprint - always returns string
	Register(&FunctionFact{
		Path:        "fmt.Sprint",
		Package:     "fmt",
		Function:    "Sprint",
		ReturnFacts: []ReturnFact{},
		Description: "fmt.Sprint always returns a string.",
	})

	// fmt.Errorf - always returns non-nil error
	Register(&FunctionFact{
		Path:     "fmt.Errorf",
		Package:  "fmt",
		Function: "Errorf",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil, // Always applies
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "fmt.Errorf always returns a non-nil error.",
	})

	// errors.New - always returns non-nil error
	Register(&FunctionFact{
		Path:     "errors.New",
		Package:  "errors",
		Function: "New",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "errors.New always returns a non-nil error.",
	})

	// errors.Unwrap - returns nil if no wrapped error, non-nil otherwise
	// This is complex to model, so we don't add a fact for it

	// bytes.Split - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "bytes.Split",
		Package:  "bytes",
		Function: "Split",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "bytes.Split always returns a non-nil slice.",
	})

	// bytes.Fields - always returns non-nil slice
	Register(&FunctionFact{
		Path:     "bytes.Fields",
		Package:  "bytes",
		Function: "Fields",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "bytes.Fields always returns a non-nil slice.",
	})

	// ioutil.ReadFile - deprecated but still used, same as os.ReadFile
	Register(&FunctionFact{
		Path:     "ioutil.ReadFile",
		Package:  "ioutil",
		Function: "ReadFile",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "ioutil.ReadFile returns ([]byte, error). Bytes are non-nil when err == nil. (Deprecated: use os.ReadFile)",
	})

	// ioutil.ReadAll - deprecated but still used
	Register(&FunctionFact{
		Path:     "ioutil.ReadAll",
		Package:  "ioutil",
		Function: "ReadAll",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "ioutil.ReadAll returns ([]byte, error). Bytes are non-nil when err == nil. (Deprecated: use io.ReadAll)",
	})

	// io.ReadAll - returns ([]byte, error), bytes != nil when err == nil
	Register(&FunctionFact{
		Path:     "io.ReadAll",
		Package:  "io",
		Function: "ReadAll",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "io.ReadAll returns ([]byte, error). Bytes are non-nil when err == nil.",
	})

	// regexp.Compile - returns (*Regexp, error), regexp != nil when err == nil
	Register(&FunctionFact{
		Path:     "regexp.Compile",
		Package:  "regexp",
		Function: "Compile",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: errNilCondition,
			},
		},
		Description: "regexp.Compile returns (*Regexp, error). Regexp is non-nil when err == nil.",
	})

	// regexp.MustCompile - always returns non-nil (panics on error)
	Register(&FunctionFact{
		Path:     "regexp.MustCompile",
		Package:  "regexp",
		Function: "MustCompile",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "regexp.MustCompile always returns a non-nil *Regexp (panics on invalid pattern).",
	})

	// context.Background - always returns non-nil context
	Register(&FunctionFact{
		Path:     "context.Background",
		Package:  "context",
		Function: "Background",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.Background always returns a non-nil context.",
	})

	// context.TODO - always returns non-nil context
	Register(&FunctionFact{
		Path:     "context.TODO",
		Package:  "context",
		Function: "TODO",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.TODO always returns a non-nil context.",
	})

	// context.WithCancel - returns (context.Context, CancelFunc), context != nil always
	Register(&FunctionFact{
		Path:     "context.WithCancel",
		Package:  "context",
		Function: "WithCancel",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.WithCancel always returns a non-nil context.",
	})

	// context.WithTimeout - returns (context.Context, CancelFunc), context != nil always
	Register(&FunctionFact{
		Path:     "context.WithTimeout",
		Package:  "context",
		Function: "WithTimeout",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.WithTimeout always returns a non-nil context.",
	})

	// context.WithDeadline - returns (context.Context, CancelFunc), context != nil always
	Register(&FunctionFact{
		Path:     "context.WithDeadline",
		Package:  "context",
		Function: "WithDeadline",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.WithDeadline always returns a non-nil context.",
	})

	// context.WithValue - always returns non-nil context
	Register(&FunctionFact{
		Path:     "context.WithValue",
		Package:  "context",
		Function: "WithValue",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
				Condition: nil,
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
		Description:  "context.WithValue always returns a non-nil context.",
	})

	// Document built-in operations (not functions, but for reference)
	// make([]T, n) - always returns non-nil slice (handled in analyzer, documented here)
	// make(map[K]V) - always returns non-nil map (handled in analyzer, documented here)
	// make(chan T) - always returns non-nil channel (handled in analyzer, documented here)
	// new(T) - always returns non-nil pointer (handled in analyzer, documented here)
}

// Register adds a FunctionFact to the stdlib facts registry.
// This allows external code to register additional facts.
//
// requires: fact != nil
// requires: fact.Path != ""
func Register(fact *FunctionFact) {
	if fact == nil || fact.Path == "" {
		return
	}
	stdlibFacts[fact.Path] = fact
}

// Lookup returns the FunctionFact for a given function path.
// Returns nil if no fact is registered for this function.
//
// The path should be in the format "package.Function", e.g., "os.ReadFile".
// For functions in nested packages, use the full path, e.g., "encoding/json.Marshal"
// becomes "json.Marshal" (just the imported name and function).
//
// returns: result may be nil
func Lookup(path string) *FunctionFact {
	return stdlibFacts[path]
}

// LookupByParts returns the FunctionFact for a given package and function name.
// This is useful when you have the package and function names separately.
//
// requires: pkg != ""
// requires: fn != ""
// returns: result may be nil
func LookupByParts(pkg, fn string) *FunctionFact {
	if pkg == "" || fn == "" {
		return nil
	}
	return stdlibFacts[pkg+"."+fn]
}

// GetAllFacts returns a copy of all registered stdlib facts.
// This is useful for debugging, testing, or extending the fact base.
//
// returns: result != nil
func GetAllFacts() map[string]*FunctionFact {
	result := make(map[string]*FunctionFact, len(stdlibFacts))
	for k, v := range stdlibFacts {
		result[k] = v
	}
	return result
}

// IsAlwaysNonNil returns true if the function's return value at the given
// position is always non-nil (without any condition).
//
// requires: position >= 0
func IsAlwaysNonNil(path string, position int) bool {
	fact := Lookup(path)
	if fact == nil {
		return false
	}
	return fact.AlwaysNonNil[position]
}

// GetReturnFact returns the ReturnFact for a function's return value at the given position.
// Returns nil if no fact is registered for this return position.
//
// requires: position >= 0
// returns: result may be nil
func GetReturnFact(path string, position int) *ReturnFact {
	fact := Lookup(path)
	if fact == nil {
		return nil
	}
	for i := range fact.ReturnFacts {
		if fact.ReturnFacts[i].Position == position {
			return &fact.ReturnFacts[i]
		}
	}
	return nil
}

// HasFact returns true if there is a registered fact for the given function path.
func HasFact(path string) bool {
	_, ok := stdlibFacts[path]
	return ok
}

// Count returns the number of registered stdlib facts.
func Count() int {
	return len(stdlibFacts)
}
