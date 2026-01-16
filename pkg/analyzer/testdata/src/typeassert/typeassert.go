package typeassert

// Test type assertion tracking.
// Inside `if v, ok := x.(Type); ok { }`, v should be known non-nil for pointer/interface types.

// requires: p != nil
func UsePointer(p *int) {}

// requires: r != nil
func UseReader(r Reader) {}

type Reader interface {
	Read() []byte
}

// ===========================================================================
// Basic type assertion patterns
// ===========================================================================

// Test type assertion with ok check - pointer type
func TestTypeAssertOkPattern(x interface{}) {
	if p, ok := x.(*int); ok {
		UsePointer(p) // OK - p is from successful type assertion
	}
}

// Test type assertion WITHOUT ok check - should warn
func TestTypeAssertNoOkPattern(x interface{}) {
	p := x.(*int)    // This panics if wrong type, but p could still be nil
	UsePointer(p)    // want "cannot prove constraint: p != nil"
}

// Test type assertion with ok check - interface type
func TestTypeAssertInterface(x interface{}) {
	if r, ok := x.(Reader); ok {
		UseReader(r) // OK - inside if ok
	}
}

// Test type assertion outside if (separate assignment and check)
func TestTypeAssertOutsideIf(x interface{}) {
	p, ok := x.(*int)
	if ok {
		UsePointer(p) // OK - inside if ok after type assertion
	}
	UsePointer(p) // want "cannot prove constraint: p != nil"
}

// ===========================================================================
// Edge cases and variations
// ===========================================================================

// Test type assertion in if-init without using the value
func TestTypeAssertDiscardValue(x interface{}) {
	if _, ok := x.(*int); ok {
		// We discarded the value, nothing to track
	}
}

// Test type assertion with struct pointer type
type MyStruct struct {
	Value int
}

// requires: s != nil
func UseStruct(s *MyStruct) {}

func TestTypeAssertStructPointer(x interface{}) {
	if s, ok := x.(*MyStruct); ok {
		UseStruct(s) // OK - s is from successful type assertion
	}
}

// Test type assertion in loop
func TestTypeAssertInLoop(items []interface{}) {
	for _, item := range items {
		if p, ok := item.(*int); ok {
			UsePointer(p) // OK - inside if ok
		}
	}
}

// Test multiple type assertions
func TestMultipleTypeAsserts(x interface{}) {
	if p, ok := x.(*int); ok {
		UsePointer(p) // OK
		return
	}
	if r, ok := x.(Reader); ok {
		UseReader(r) // OK
	}
}

// Test nested type assertions
func TestNestedTypeAsserts(x interface{}, y interface{}) {
	if p, ok := x.(*int); ok {
		if r, ok := y.(Reader); ok {
			UsePointer(p) // OK
			UseReader(r)  // OK
		}
		UsePointer(p) // OK - still in outer if
	}
}

// Test type assertion fact doesn't leak outside
func TestTypeAssertFactDoesNotLeak(x interface{}) {
	if p, ok := x.(*int); ok {
		UsePointer(p) // OK
	}
	// p is not in scope here anyway - Go scoping handles this
}

// Test type assertion with named ok variable
func TestTypeAssertNamedOk(x interface{}) {
	if p, isPtr := x.(*int); isPtr {
		UsePointer(p) // OK - isPtr is the ok variable
	}
}

// Test slice type assertion (slices can be nil)
// requires: s != nil
func UseSlice(s []int) {}

func TestTypeAssertSlice(x interface{}) {
	if s, ok := x.([]int); ok {
		UseSlice(s) // want "cannot prove constraint: s != nil"
		// Slices from type assertion could still be nil even if assertion succeeds
	}
}

// Test map type assertion (maps can be nil)
// requires: m != nil
func UseMap(m map[string]int) {}

func TestTypeAssertMap(x interface{}) {
	if m, ok := x.(map[string]int); ok {
		UseMap(m) // want "cannot prove constraint: m != nil"
		// Maps from type assertion could still be nil even if assertion succeeds
	}
}

// ===========================================================================
// Type assertion patterns that should still warn
// ===========================================================================

// Test using the value without checking ok
func TestTypeAssertIgnoreOk(x interface{}) {
	p, _ := x.(*int)
	UsePointer(p) // want "cannot prove constraint: p != nil"
}

// Test assertion without any ok check at all
func TestTypeAssertNoOk(x interface{}) {
	p := x.(*int)
	UsePointer(p) // want "cannot prove constraint: p != nil"
}

// ===========================================================================
// Negated ok check with early return (!ok pattern)
// ===========================================================================

// Test !ok early return
func TestTypeAssertNotOkEarlyReturn(x interface{}) {
	p, ok := x.(*int)
	if !ok {
		return
	}
	UsePointer(p) // OK - after !ok early return
}

// Test !ok early return with panic
func TestTypeAssertNotOkPanic(x interface{}) {
	p, ok := x.(*int)
	if !ok {
		panic("type assertion failed")
	}
	UsePointer(p) // OK - after !ok panic
}

// Test !ok early return with continue in loop
func TestTypeAssertNotOkContinue(items []interface{}) {
	for _, item := range items {
		p, ok := item.(*int)
		if !ok {
			continue
		}
		UsePointer(p) // OK - after !ok continue
	}
}

// Test sequential type assertions with !ok early return
func TestSequentialTypeAsserts(x, y interface{}) {
	p, ok := x.(*int)
	if !ok {
		return
	}
	r, rok := y.(Reader)
	if !rok {
		return
	}
	UsePointer(p) // OK
	UseReader(r)  // OK
}

// Test !ok with else branch (not early return)
func TestTypeAssertNotOkWithElse(x interface{}) {
	p, ok := x.(*int)
	if !ok {
		// Not an early return
	} else {
		UsePointer(p) // OK - in else branch where ok is true
	}
	UsePointer(p) // want "cannot prove constraint: p != nil"
}

// Test ok == false early return (not currently handled)
func TestTypeAssertOkEqualsFalse(x interface{}) {
	p, ok := x.(*int)
	if ok == false {
		return
	}
	UsePointer(p) // want "cannot prove constraint: p != nil"
	// Note: ok == false is not handled, only !ok
}

// Test complex condition with !ok (should not trigger fact)
func TestTypeAssertNotOkComplex(x interface{}, flag bool) {
	p, ok := x.(*int)
	if !ok && flag {
		return
	}
	UsePointer(p) // want "cannot prove constraint: p != nil"
}
