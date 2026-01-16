package stdlib

import (
	"testing"

	"github.com/gobound/gobound/pkg/types"
)

func TestLookup(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		wantNil  bool
		wantDesc string
	}{
		{
			name:     "os.ReadFile exists",
			path:     "os.ReadFile",
			wantNil:  false,
			wantDesc: "os.ReadFile returns ([]byte, error). Bytes are non-nil when err == nil.",
		},
		{
			name:     "os.Open exists",
			path:     "os.Open",
			wantNil:  false,
			wantDesc: "os.Open returns (*os.File, error). File is non-nil when err == nil.",
		},
		{
			name:     "json.Marshal exists",
			path:     "json.Marshal",
			wantNil:  false,
			wantDesc: "json.Marshal returns ([]byte, error). Bytes are non-nil when err == nil.",
		},
		{
			name:     "json.Unmarshal exists",
			path:     "json.Unmarshal",
			wantNil:  false,
			wantDesc: "json.Unmarshal returns error. The unmarshaled value is passed by pointer.",
		},
		{
			name:     "strings.Split exists",
			path:     "strings.Split",
			wantNil:  false,
			wantDesc: "strings.Split always returns a non-nil slice (may be empty, but never nil).",
		},
		{
			name:     "strings.Join exists",
			path:     "strings.Join",
			wantNil:  false,
			wantDesc: "strings.Join always returns a string.",
		},
		{
			name:     "fmt.Sprintf exists",
			path:     "fmt.Sprintf",
			wantNil:  false,
			wantDesc: "fmt.Sprintf always returns a string.",
		},
		{
			name:     "fmt.Errorf exists",
			path:     "fmt.Errorf",
			wantNil:  false,
			wantDesc: "fmt.Errorf always returns a non-nil error.",
		},
		{
			name:     "errors.New exists",
			path:     "errors.New",
			wantNil:  false,
			wantDesc: "errors.New always returns a non-nil error.",
		},
		{
			name:    "nonexistent function returns nil",
			path:    "fake.Function",
			wantNil: true,
		},
		{
			name:    "empty path returns nil",
			path:    "",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fact := Lookup(tt.path)
			if tt.wantNil {
				if fact != nil {
					t.Errorf("Lookup(%q) = %v, want nil", tt.path, fact)
				}
				return
			}

			if fact == nil {
				t.Fatalf("Lookup(%q) = nil, want non-nil", tt.path)
			}

			if fact.Description != tt.wantDesc {
				t.Errorf("Lookup(%q).Description = %q, want %q", tt.path, fact.Description, tt.wantDesc)
			}

			if fact.Path != tt.path {
				t.Errorf("Lookup(%q).Path = %q, want %q", tt.path, fact.Path, tt.path)
			}
		})
	}
}

func TestLookupByParts(t *testing.T) {
	tests := []struct {
		name    string
		pkg     string
		fn      string
		wantNil bool
	}{
		{
			name:    "os ReadFile",
			pkg:     "os",
			fn:      "ReadFile",
			wantNil: false,
		},
		{
			name:    "strings Split",
			pkg:     "strings",
			fn:      "Split",
			wantNil: false,
		},
		{
			name:    "errors New",
			pkg:     "errors",
			fn:      "New",
			wantNil: false,
		},
		{
			name:    "empty package",
			pkg:     "",
			fn:      "ReadFile",
			wantNil: true,
		},
		{
			name:    "empty function",
			pkg:     "os",
			fn:      "",
			wantNil: true,
		},
		{
			name:    "nonexistent combination",
			pkg:     "os",
			fn:      "FakeFunction",
			wantNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fact := LookupByParts(tt.pkg, tt.fn)
			if tt.wantNil && fact != nil {
				t.Errorf("LookupByParts(%q, %q) = %v, want nil", tt.pkg, tt.fn, fact)
			}
			if !tt.wantNil && fact == nil {
				t.Errorf("LookupByParts(%q, %q) = nil, want non-nil", tt.pkg, tt.fn)
			}
		})
	}
}

func TestIsAlwaysNonNil(t *testing.T) {
	tests := []struct {
		name     string
		path     string
		position int
		want     bool
	}{
		{
			name:     "strings.Split position 0 is always non-nil",
			path:     "strings.Split",
			position: 0,
			want:     true,
		},
		{
			name:     "fmt.Errorf position 0 is always non-nil",
			path:     "fmt.Errorf",
			position: 0,
			want:     true,
		},
		{
			name:     "errors.New position 0 is always non-nil",
			path:     "errors.New",
			position: 0,
			want:     true,
		},
		{
			name:     "regexp.MustCompile position 0 is always non-nil",
			path:     "regexp.MustCompile",
			position: 0,
			want:     true,
		},
		{
			name:     "context.Background position 0 is always non-nil",
			path:     "context.Background",
			position: 0,
			want:     true,
		},
		{
			name:     "os.ReadFile position 0 is NOT always non-nil (conditional)",
			path:     "os.ReadFile",
			position: 0,
			want:     false,
		},
		{
			name:     "nonexistent function returns false",
			path:     "fake.Function",
			position: 0,
			want:     false,
		},
		{
			name:     "nonexistent position returns false",
			path:     "strings.Split",
			position: 5,
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsAlwaysNonNil(tt.path, tt.position)
			if got != tt.want {
				t.Errorf("IsAlwaysNonNil(%q, %d) = %v, want %v", tt.path, tt.position, got, tt.want)
			}
		})
	}
}

func TestGetReturnFact(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		position    int
		wantNil     bool
		wantOp      string
		wantValue   string
		hasCondition bool
	}{
		{
			name:         "os.ReadFile position 0 has conditional fact",
			path:         "os.ReadFile",
			position:     0,
			wantNil:      false,
			wantOp:       "!=",
			wantValue:    "nil",
			hasCondition: true,
		},
		{
			name:         "strings.Split position 0 has unconditional fact",
			path:         "strings.Split",
			position:     0,
			wantNil:      false,
			wantOp:       "!=",
			wantValue:    "nil",
			hasCondition: false,
		},
		{
			name:         "fmt.Errorf position 0 has unconditional fact",
			path:         "fmt.Errorf",
			position:     0,
			wantNil:      false,
			wantOp:       "!=",
			wantValue:    "nil",
			hasCondition: false,
		},
		{
			name:     "json.Unmarshal has no return fact at position 0",
			path:     "json.Unmarshal",
			position: 0,
			wantNil:  true,
		},
		{
			name:     "nonexistent function returns nil",
			path:     "fake.Function",
			position: 0,
			wantNil:  true,
		},
		{
			name:     "nonexistent position returns nil",
			path:     "os.ReadFile",
			position: 5,
			wantNil:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fact := GetReturnFact(tt.path, tt.position)
			if tt.wantNil {
				if fact != nil {
					t.Errorf("GetReturnFact(%q, %d) = %v, want nil", tt.path, tt.position, fact)
				}
				return
			}

			if fact == nil {
				t.Fatalf("GetReturnFact(%q, %d) = nil, want non-nil", tt.path, tt.position)
			}

			if fact.Constraint.Operator != tt.wantOp {
				t.Errorf("GetReturnFact(%q, %d).Constraint.Operator = %q, want %q",
					tt.path, tt.position, fact.Constraint.Operator, tt.wantOp)
			}

			if fact.Constraint.Value != tt.wantValue {
				t.Errorf("GetReturnFact(%q, %d).Constraint.Value = %q, want %q",
					tt.path, tt.position, fact.Constraint.Value, tt.wantValue)
			}

			if tt.hasCondition && fact.Condition == nil {
				t.Errorf("GetReturnFact(%q, %d).Condition = nil, want non-nil", tt.path, tt.position)
			}

			if !tt.hasCondition && fact.Condition != nil {
				t.Errorf("GetReturnFact(%q, %d).Condition = %v, want nil", tt.path, tt.position, fact.Condition)
			}
		})
	}
}

func TestHasFact(t *testing.T) {
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"os.ReadFile exists", "os.ReadFile", true},
		{"os.Open exists", "os.Open", true},
		{"json.Marshal exists", "json.Marshal", true},
		{"strings.Split exists", "strings.Split", true},
		{"fake.Function does not exist", "fake.Function", false},
		{"empty string does not exist", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := HasFact(tt.path)
			if got != tt.want {
				t.Errorf("HasFact(%q) = %v, want %v", tt.path, got, tt.want)
			}
		})
	}
}

func TestGetAllFacts(t *testing.T) {
	facts := GetAllFacts()

	if facts == nil {
		t.Fatal("GetAllFacts() = nil, want non-nil map")
	}

	// Check that we got a reasonable number of facts
	if len(facts) < 10 {
		t.Errorf("GetAllFacts() returned %d facts, want at least 10", len(facts))
	}

	// Verify that it's a copy (modifying shouldn't affect original)
	originalCount := Count()
	facts["test.Fake"] = &FunctionFact{Path: "test.Fake"}

	if Count() != originalCount {
		t.Error("GetAllFacts() did not return a copy; modifying it affected the original")
	}

	// Verify some expected keys exist
	expectedKeys := []string{"os.ReadFile", "strings.Split", "errors.New"}
	for _, key := range expectedKeys {
		if _, ok := facts[key]; !ok {
			t.Errorf("GetAllFacts() missing expected key %q", key)
		}
	}
}

func TestCount(t *testing.T) {
	count := Count()
	if count < 10 {
		t.Errorf("Count() = %d, want at least 10 stdlib facts", count)
	}
}

func TestRegister(t *testing.T) {
	// Test registering a custom fact
	customFact := &FunctionFact{
		Path:        "custom.TestFunc",
		Package:     "custom",
		Function:    "TestFunc",
		Description: "A custom test function",
		ReturnFacts: []ReturnFact{
			{
				Position: 0,
				Constraint: types.Constraint{
					Variable: "result",
					Operator: "!=",
					Value:    "nil",
					Raw:      "result != nil",
				},
			},
		},
		AlwaysNonNil: map[int]bool{0: true},
	}

	Register(customFact)

	// Verify it was registered
	retrieved := Lookup("custom.TestFunc")
	if retrieved == nil {
		t.Fatal("Registered fact was not retrievable")
	}

	if retrieved.Description != customFact.Description {
		t.Errorf("Retrieved fact description = %q, want %q", retrieved.Description, customFact.Description)
	}

	// Test that nil facts are ignored
	countAfterCustom := Count()
	Register(nil)
	if Count() != countAfterCustom {
		t.Error("Register(nil) should not add a fact")
	}

	// Test that facts with empty path are ignored
	Register(&FunctionFact{Path: ""})
	if Count() != countAfterCustom {
		t.Error("Register with empty path should not add a fact")
	}

	// Clean up
	delete(stdlibFacts, "custom.TestFunc")
}

func TestReturnFactCondition(t *testing.T) {
	// Test that os.ReadFile has the correct condition
	fact := GetReturnFact("os.ReadFile", 0)
	if fact == nil {
		t.Fatal("GetReturnFact(os.ReadFile, 0) = nil")
	}

	if fact.Condition == nil {
		t.Fatal("os.ReadFile return fact should have a condition")
	}

	if fact.Condition.Variable != "err" {
		t.Errorf("Condition.Variable = %q, want %q", fact.Condition.Variable, "err")
	}

	if fact.Condition.Operator != "==" {
		t.Errorf("Condition.Operator = %q, want %q", fact.Condition.Operator, "==")
	}

	if fact.Condition.Value != "nil" {
		t.Errorf("Condition.Value = %q, want %q", fact.Condition.Value, "nil")
	}
}

func TestFunctionFactFields(t *testing.T) {
	fact := Lookup("os.ReadFile")
	if fact == nil {
		t.Fatal("Lookup(os.ReadFile) = nil")
	}

	if fact.Path != "os.ReadFile" {
		t.Errorf("Path = %q, want %q", fact.Path, "os.ReadFile")
	}

	if fact.Package != "os" {
		t.Errorf("Package = %q, want %q", fact.Package, "os")
	}

	if fact.Function != "ReadFile" {
		t.Errorf("Function = %q, want %q", fact.Function, "ReadFile")
	}

	if len(fact.ReturnFacts) != 1 {
		t.Errorf("len(ReturnFacts) = %d, want 1", len(fact.ReturnFacts))
	}
}

func TestContextFunctions(t *testing.T) {
	contextFuncs := []string{
		"context.Background",
		"context.TODO",
		"context.WithCancel",
		"context.WithTimeout",
		"context.WithDeadline",
		"context.WithValue",
	}

	for _, path := range contextFuncs {
		t.Run(path, func(t *testing.T) {
			if !IsAlwaysNonNil(path, 0) {
				t.Errorf("%s should always return non-nil", path)
			}
		})
	}
}

func TestBytesFunctions(t *testing.T) {
	bytesFuncs := []string{
		"bytes.Split",
		"bytes.Fields",
	}

	for _, path := range bytesFuncs {
		t.Run(path, func(t *testing.T) {
			if !IsAlwaysNonNil(path, 0) {
				t.Errorf("%s should always return non-nil", path)
			}
		})
	}
}

func TestRegexpFunctions(t *testing.T) {
	// MustCompile is always non-nil
	if !IsAlwaysNonNil("regexp.MustCompile", 0) {
		t.Error("regexp.MustCompile should always return non-nil")
	}

	// Compile is conditional (non-nil when err == nil)
	if IsAlwaysNonNil("regexp.Compile", 0) {
		t.Error("regexp.Compile should NOT be always non-nil (it's conditional)")
	}

	// But Compile should have a return fact with condition
	fact := GetReturnFact("regexp.Compile", 0)
	if fact == nil {
		t.Fatal("regexp.Compile should have a return fact")
	}
	if fact.Condition == nil {
		t.Error("regexp.Compile return fact should have a condition")
	}
}

// Ensure types package is used
var _ = types.Constraint{}
