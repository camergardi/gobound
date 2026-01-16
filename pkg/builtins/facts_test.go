package builtins

import (
	"testing"

	"github.com/gobound/gobound/pkg/types"
)

func TestLenCapReturnNonNegative(t *testing.T) {
	// len() satisfies result >= 0
	if !SatisfiesConstraint("len", 0, types.Constraint{Operator: ">=", Value: "0"}) {
		t.Error("len() should satisfy result >= 0")
	}
	// cap() satisfies result >= 0
	if !SatisfiesConstraint("cap", 0, types.Constraint{Operator: ">=", Value: "0"}) {
		t.Error("cap() should satisfy result >= 0")
	}
}

func TestMakeNewReturnNonNil(t *testing.T) {
	if !SatisfiesConstraint("make", 0, types.Constraint{Operator: "!=", Value: "nil"}) {
		t.Error("make() should satisfy result != nil")
	}
	if !SatisfiesConstraint("new", 0, types.Constraint{Operator: "!=", Value: "nil"}) {
		t.Error("new() should satisfy result != nil")
	}
}

func TestLookup(t *testing.T) {
	tests := []struct {
		name     string
		expected bool
	}{
		{"len", true},
		{"cap", true},
		{"make", true},
		{"new", true},
		{"unknown", false},
		{"println", false},
	}

	for _, tt := range tests {
		fact := Lookup(tt.name)
		got := fact != nil
		if got != tt.expected {
			t.Errorf("Lookup(%q): got %v, want %v", tt.name, got, tt.expected)
		}
	}
}

func TestReturnsNonNil(t *testing.T) {
	if !ReturnsNonNil("make") {
		t.Error("make should return non-nil")
	}
	if !ReturnsNonNil("new") {
		t.Error("new should return non-nil")
	}
	if ReturnsNonNil("len") {
		t.Error("len does not return non-nil (returns int)")
	}
}

func TestReturnsNonNegative(t *testing.T) {
	if !ReturnsNonNegative("len") {
		t.Error("len should return non-negative")
	}
	if !ReturnsNonNegative("cap") {
		t.Error("cap should return non-negative")
	}
	if ReturnsNonNegative("make") {
		t.Error("make does not return non-negative (returns slice/map/chan)")
	}
}

func TestFactImplication(t *testing.T) {
	// Test that >= 0 implies > -1
	if !SatisfiesConstraint("len", 0, types.Constraint{Operator: ">", Value: "-1"}) {
		t.Error("len() >= 0 should imply > -1")
	}
}

func TestUnknownBuiltin(t *testing.T) {
	// Unknown builtins should not satisfy any constraints
	if SatisfiesConstraint("unknown", 0, types.Constraint{Operator: ">=", Value: "0"}) {
		t.Error("unknown builtin should not satisfy constraints")
	}
}
