package solver

import (
	"testing"

	"github.com/gobound/gobound/pkg/types"
)

// =============================================================================
// METHOD RECEIVER NIL CHECK TESTS
// =============================================================================

// TestMethodReceiverNilCheck_Unit tests the receiver nil check at unit level
func TestMethodReceiverNilCheck_Unit(t *testing.T) {
	t.Run("receiver constraint is checked against call site receiver", func(t *testing.T) {
		// Method call: ctx.AddFact(f)
		// Method has receiver constraint: c != nil
		call := CallSite{
			FuncName: "AddFact",
			Args:     []string{"f"},
			Receiver: "ctx", // The receiver expression
			File:     "test.go",
			Line:     10,
			Column:   5,
		}

		fc := FuncConstraints{
			Name:         "AddFact",
			ParamNames:   []string{"f"},
			ReceiverName: "c", // Receiver parameter name in method definition
			ReceiverType: "*Context",
			Requires: []types.Constraint{
				{
					Raw:      "c != nil",
					Variable: "c", // This matches ReceiverName
					Operator: "!=",
					Value:    "nil",
					Kind:     "requires",
				},
			},
		}

		// Context has no facts about ctx, so it should warn
		ctx := NewContext()
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic for unknown receiver, got %d", len(diags))
		}

		if diags[0].Level != "warning" {
			t.Errorf("expected warning level, got %s", diags[0].Level)
		}
	})

	t.Run("nil receiver literal produces error", func(t *testing.T) {
		// (*Context)(nil).AddFact(f) - explicit nil receiver
		call := CallSite{
			FuncName: "AddFact",
			Args:     []string{"f"},
			Receiver: "nil",
			File:     "test.go",
			Line:     10,
			Column:   5,
		}

		fc := FuncConstraints{
			Name:         "AddFact",
			ParamNames:   []string{"f"},
			ReceiverName: "c",
			ReceiverType: "*Context",
			Requires: []types.Constraint{
				{
					Raw:      "c != nil",
					Variable: "c",
					Operator: "!=",
					Value:    "nil",
					Kind:     "requires",
				},
			},
		}

		ctx := NewContext()
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 1 {
			t.Fatalf("expected 1 diagnostic for nil receiver, got %d", len(diags))
		}

		if diags[0].Level != "error" {
			t.Errorf("expected error level for nil receiver, got %s", diags[0].Level)
		}
	})

	t.Run("receiver with assumes passes", func(t *testing.T) {
		call := CallSite{
			FuncName: "AddFact",
			Args:     []string{"f"},
			Receiver: "ctx",
			File:     "test.go",
			Line:     10,
			Column:   5,
		}

		fc := FuncConstraints{
			Name:         "AddFact",
			ParamNames:   []string{"f"},
			ReceiverName: "c",
			ReceiverType: "*Context",
			Requires: []types.Constraint{
				{
					Raw:      "c != nil",
					Variable: "c",
					Operator: "!=",
					Value:    "nil",
					Kind:     "requires",
				},
			},
		}

		// Context knows ctx != nil
		ctx := NewContext()
		ctx.AddFact(Fact{Variable: "ctx", Operator: "!=", Value: nil})

		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 0 {
			t.Errorf("expected 0 diagnostics when receiver is known non-nil, got %d", len(diags))
			for _, d := range diags {
				t.Logf("  %s: %s", d.Level, d.Message)
			}
		}
	})

	t.Run("method with no receiver constraint is not checked", func(t *testing.T) {
		call := CallSite{
			FuncName: "Method",
			Args:     []string{},
			Receiver: "unknownVar",
			File:     "test.go",
			Line:     10,
			Column:   5,
		}

		// Method has no requires constraints
		fc := FuncConstraints{
			Name:         "Method",
			ParamNames:   []string{},
			ReceiverName: "m",
			ReceiverType: "*MyType",
			Requires:     []types.Constraint{}, // No constraints
		}

		ctx := NewContext()
		diags := CheckCallSite(call, fc, ctx)

		if len(diags) != 0 {
			t.Errorf("expected 0 diagnostics for method with no constraints, got %d", len(diags))
		}
	})
}

// TestMethodReceiverNilCheck_ExtractCallSites tests receiver extraction
func TestMethodReceiverNilCheck_ExtractCallSites(t *testing.T) {
	t.Run("extracts receiver from method call", func(t *testing.T) {
		src := `package test

func caller() {
	ctx.Method()
}
`
		calls, err := ExtractCallSites("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractCallSites failed: %v", err)
		}

		if len(calls) != 1 {
			t.Fatalf("expected 1 call site, got %d", len(calls))
		}

		if calls[0].FuncName != "Method" {
			t.Errorf("expected FuncName='Method', got %q", calls[0].FuncName)
		}

		if calls[0].Receiver != "ctx" {
			t.Errorf("expected Receiver='ctx', got %q", calls[0].Receiver)
		}
	})

	t.Run("extracts chained receiver", func(t *testing.T) {
		src := `package test

func caller() {
	obj.field.Method()
}
`
		calls, err := ExtractCallSites("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractCallSites failed: %v", err)
		}

		if len(calls) != 1 {
			t.Fatalf("expected 1 call site, got %d", len(calls))
		}

		if calls[0].Receiver != "obj.field" {
			t.Errorf("expected Receiver='obj.field', got %q", calls[0].Receiver)
		}
	})

	t.Run("regular function call has empty receiver", func(t *testing.T) {
		src := `package test

func caller() {
	Process(x)
}
`
		calls, err := ExtractCallSites("test.go", []byte(src))
		if err != nil {
			t.Fatalf("ExtractCallSites failed: %v", err)
		}

		if len(calls) != 1 {
			t.Fatalf("expected 1 call site, got %d", len(calls))
		}

		if calls[0].Receiver != "" {
			t.Errorf("expected empty Receiver for function call, got %q", calls[0].Receiver)
		}
	})
}

// TestMethodReceiverNilCheck_BuildFuncConstraintsMap tests receiver name extraction from method declarations
func TestMethodReceiverNilCheck_BuildFuncConstraintsMap(t *testing.T) {
	t.Run("extracts receiver name from method declaration", func(t *testing.T) {
		src := `package test

type Context struct{}

// requires: c != nil
func (c *Context) AddFact(f Fact) {}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		fcMap, err := BuildFuncConstraintsMap([]*types.ConstraintSet{cs}, "test.go", []byte(src))
		if err != nil {
			t.Fatalf("BuildFuncConstraintsMap failed: %v", err)
		}

		fc, exists := fcMap["AddFact"]
		if !exists {
			t.Fatal("AddFact not found in constraints map")
		}

		if fc.ReceiverName != "c" {
			t.Errorf("expected ReceiverName='c', got %q", fc.ReceiverName)
		}

		if fc.ReceiverType != "*Context" {
			t.Errorf("expected ReceiverType='*Context', got %q", fc.ReceiverType)
		}
	})

	t.Run("regular function has no receiver", func(t *testing.T) {
		src := `package test

// requires: x > 0
func Process(x int) {}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		fcMap, err := BuildFuncConstraintsMap([]*types.ConstraintSet{cs}, "test.go", []byte(src))
		if err != nil {
			t.Fatalf("BuildFuncConstraintsMap failed: %v", err)
		}

		fc, exists := fcMap["Process"]
		if !exists {
			t.Fatal("Process not found in constraints map")
		}

		if fc.ReceiverName != "" {
			t.Errorf("expected empty ReceiverName for function, got %q", fc.ReceiverName)
		}

		if fc.ReceiverType != "" {
			t.Errorf("expected empty ReceiverType for function, got %q", fc.ReceiverType)
		}
	})
}

// TestMethodReceiverNilCheck_EndToEnd tests the complete flow
func TestMethodReceiverNilCheck_EndToEnd(t *testing.T) {
	t.Run("nil receiver via variable produces warning", func(t *testing.T) {
		src := `package test

type Context struct {
	Facts []Fact
}

type Fact struct{}

// requires: c != nil
func (c *Context) AddFact(f Fact) {
	c.Facts = append(c.Facts, f)
}

func caller() {
	var ctx *Context
	ctx.AddFact(Fact{})
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Should produce a warning for ctx.AddFact call
		var relevantDiags []types.Diagnostic
		for _, d := range diags {
			if d.Line == 16 { // ctx.AddFact(Fact{}) line
				relevantDiags = append(relevantDiags, d)
			}
		}

		if len(relevantDiags) == 0 {
			t.Error("expected warning for method call with unproven receiver != nil")
		}
	})

	t.Run("receiver with assumes passes", func(t *testing.T) {
		src := `package test

type Context struct {
	Facts []Fact
}

type Fact struct{}

// requires: c != nil
func (c *Context) AddFact(f Fact) {
	c.Facts = append(c.Facts, f)
}

func caller() {
	var ctx *Context
	// assumes: ctx != nil
	ctx.AddFact(Fact{})
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Should NOT produce diagnostic for ctx.AddFact call (assumes satisfies it)
		var relevantDiags []types.Diagnostic
		for _, d := range diags {
			if d.Line == 18 { // ctx.AddFact(Fact{}) line
				relevantDiags = append(relevantDiags, d)
			}
		}

		if len(relevantDiags) != 0 {
			t.Errorf("expected no diagnostics when receiver has assumes, got %d", len(relevantDiags))
			for _, d := range relevantDiags {
				t.Logf("  %s: %s", d.Level, d.Message)
			}
		}
	})

	t.Run("receiver from return constraint passes", func(t *testing.T) {
		src := `package test

type Context struct {
	Facts []Fact
}

type Fact struct{}

// returns: ctx != nil
func NewContext() *Context {
	return &Context{}
}

// requires: c != nil
func (c *Context) AddFact(f Fact) {
	c.Facts = append(c.Facts, f)
}

func caller() {
	ctx := NewContext()
	ctx.AddFact(Fact{})
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Should NOT produce diagnostic for ctx.AddFact call (return constraint satisfies it)
		var relevantDiags []types.Diagnostic
		for _, d := range diags {
			if d.Line == 21 { // ctx.AddFact(Fact{}) line
				relevantDiags = append(relevantDiags, d)
			}
		}

		if len(relevantDiags) != 0 {
			t.Errorf("expected no diagnostics when receiver has return constraint, got %d", len(relevantDiags))
			for _, d := range relevantDiags {
				t.Logf("  %s: %s", d.Level, d.Message)
			}
		}
	})

	t.Run("method with only parameter constraint still works", func(t *testing.T) {
		src := `package test

type Context struct{}

type Fact struct{}

// requires: f != nil
func (c *Context) AddFact(f *Fact) {}

func caller() {
	var ctx *Context
	ctx.AddFact(nil)
}
`
		cs, err := parseSource("test.go", src)
		if err != nil {
			t.Fatalf("parseSource failed: %v", err)
		}

		diags := CheckFile(cs, []byte(src))

		// Should produce error for nil argument
		var relevantDiags []types.Diagnostic
		for _, d := range diags {
			if d.Line == 12 { // ctx.AddFact(nil) line
				relevantDiags = append(relevantDiags, d)
			}
		}

		if len(relevantDiags) != 1 {
			t.Errorf("expected 1 diagnostic for nil argument, got %d", len(relevantDiags))
		}

		if len(relevantDiags) > 0 && relevantDiags[0].Level != "error" {
			t.Errorf("expected error for nil argument, got %s", relevantDiags[0].Level)
		}
	})
}
