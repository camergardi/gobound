package mapcheck

// Test map-ok pattern tracking.
// Inside `if v, ok := m[k]; ok { }`, v should be known non-nil for pointer/interface types.
// The map value is "found" so it's valid.

type Config struct {
	Name string
}

// requires: cfg != nil
func UseConfig(cfg *Config) {}

// requires: r != nil
func UseReader(r Reader) {}

// requires: s != nil
func UseSlice(s []int) {}

// requires: m != nil
func UseMap(m map[string]int) {}

// requires: ch != nil
func UseChan(ch chan int) {}

type Reader interface {
	Read() []byte
}

// ===========================================================================
// Basic map-ok patterns
// ===========================================================================

// Test map-ok pattern with pointer value type
func TestMapOkPattern(m map[string]*Config) {
	if cfg, ok := m["key"]; ok {
		UseConfig(cfg) // OK - cfg is from map with ok=true
	}
}

// Test map lookup WITHOUT ok check - should warn
func TestMapNoOkPattern(m map[string]*Config) {
	cfg := m["key"]
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// Test map-ok pattern with separate assignment and check
func TestMapOkPatternOutside(m map[string]*Config) {
	cfg, ok := m["key"]
	if ok {
		UseConfig(cfg) // OK - inside if ok
	}
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// ===========================================================================
// Different value types
// ===========================================================================

// Test map-ok pattern with interface value type
func TestMapOkInterface(m map[string]Reader) {
	if r, ok := m["key"]; ok {
		UseReader(r) // OK - r is from map with ok=true
	}
}

// Test map-ok pattern with slice value type
func TestMapOkSlice(m map[string][]int) {
	if s, ok := m["key"]; ok {
		UseSlice(s) // want "cannot prove constraint: s != nil"
		// Slices from map could still be nil even if key exists
	}
}

// Test map-ok pattern with map value type
func TestMapOkMap(m map[string]map[string]int) {
	if inner, ok := m["key"]; ok {
		UseMap(inner) // want "cannot prove constraint: m != nil"
		// Maps from map could still be nil even if key exists
	}
}

// Test map-ok pattern with channel value type
func TestMapOkChan(m map[string]chan int) {
	if ch, ok := m["key"]; ok {
		UseChan(ch) // want "cannot prove constraint: ch != nil"
		// Channels from map could still be nil even if key exists
	}
}

// ===========================================================================
// Edge cases
// ===========================================================================

// Test map-ok pattern without using value (discard)
func TestMapOkDiscardValue(m map[string]*Config) {
	if _, ok := m["key"]; ok {
		// We discarded the value, nothing to track
	}
}

// Test map-ok pattern with named ok variable
func TestMapOkNamedOk(m map[string]*Config) {
	if cfg, exists := m["key"]; exists {
		UseConfig(cfg) // OK - exists is the ok variable
	}
}

// Test map-ok pattern in loop
func TestMapOkInLoop(items []string, m map[string]*Config) {
	for _, key := range items {
		if cfg, ok := m[key]; ok {
			UseConfig(cfg) // OK - inside if ok
		}
	}
}

// Test nested map-ok patterns
func TestNestedMapOk(m1 map[string]*Config, m2 map[int]*Config) {
	if cfg1, ok := m1["key"]; ok {
		if cfg2, ok := m2[42]; ok {
			UseConfig(cfg1) // OK
			UseConfig(cfg2) // OK
		}
		UseConfig(cfg1) // OK - still in outer if
	}
}

// Test map-ok fact doesn't leak outside
func TestMapOkFactDoesNotLeak(m map[string]*Config) {
	if cfg, ok := m["key"]; ok {
		UseConfig(cfg) // OK
	}
	// cfg is not in scope here anyway - Go scoping handles this
}

// Test map lookup without ok, then assign (should warn)
func TestMapNoOkThenAssign(m map[string]*Config) {
	cfg := m["key"]
	// Reassigning doesn't help without ok check
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// Test ignoring ok with blank identifier
func TestMapOkIgnoreOk(m map[string]*Config) {
	cfg, _ := m["key"]
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// ===========================================================================
// Value types that should still warn (non-pointer, non-interface)
// ===========================================================================

// requires: x != 0
func UseNonZero(x int) {}

// Primitive value types don't need nil checks
func TestMapOkPrimitive(m map[string]int) {
	if v, ok := m["key"]; ok {
		// v is an int - not a pointer type, no nil concern
		_ = v
	}
}

// ===========================================================================
// Combined with other patterns
// ===========================================================================

// Test map-ok with early return on !ok
func TestMapOkEarlyReturn(m map[string]*Config) *Config {
	cfg, ok := m["key"]
	if !ok {
		return nil
	}
	UseConfig(cfg) // OK - after !ok early return, cfg is known valid
	return cfg
}

// Test multiple sequential map lookups
func TestSequentialMapLookups(m map[string]*Config) {
	cfg1, ok1 := m["key1"]
	if !ok1 {
		return
	}
	cfg2, ok2 := m["key2"]
	if !ok2 {
		return
	}
	UseConfig(cfg1) // OK - after !ok1 early return
	UseConfig(cfg2) // OK - after !ok2 early return
}

// Test map-ok with struct pointer type
type MyStruct struct {
	Value int
}

// requires: s != nil
func UseStruct(s *MyStruct) {}

func TestMapOkStructPointer(m map[string]*MyStruct) {
	if s, ok := m["key"]; ok {
		UseStruct(s) // OK - s is from map with ok=true
	}
}

// ===========================================================================
// Additional edge cases for !ok early return
// ===========================================================================

// Test !ok early return with panic
func TestMapNotOkPanic(m map[string]*Config) {
	cfg, ok := m["key"]
	if !ok {
		panic("key not found")
	}
	UseConfig(cfg) // OK - after !ok panic
}

// Test !ok early return with continue in loop
func TestMapNotOkContinue(keys []string, m map[string]*Config) {
	for _, key := range keys {
		cfg, ok := m[key]
		if !ok {
			continue
		}
		UseConfig(cfg) // OK - after !ok continue
	}
}

// Test !ok early return with break in loop
func TestMapNotOkBreak(keys []string, m map[string]*Config) {
	for _, key := range keys {
		cfg, ok := m[key]
		if !ok {
			break
		}
		UseConfig(cfg) // OK - after !ok break
	}
}

// Test nested !ok checks
func TestNestedNotOkChecks(m1 map[string]*Config, m2 map[int]*Config) {
	cfg1, ok1 := m1["key"]
	if !ok1 {
		return
	}
	cfg2, ok2 := m2[42]
	if !ok2 {
		return
	}
	UseConfig(cfg1) // OK
	UseConfig(cfg2) // OK
}

// Test !ok check with else clause (not early return)
func TestMapNotOkWithElse(m map[string]*Config) {
	cfg, ok := m["key"]
	if !ok {
		// This is NOT an early return, so fact doesn't apply after
	} else {
		UseConfig(cfg) // OK - in else branch where ok is true
	}
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
}

// Test ok == false early return (equivalent to !ok)
func TestMapOkEqualsFalseEarlyReturn(m map[string]*Config) {
	cfg, ok := m["key"]
	if ok == false {
		return
	}
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
	// Note: We only handle !ok, not ok == false (would need additional handling)
}

// Test complex condition with !ok (should not trigger fact)
func TestMapNotOkComplex(m map[string]*Config, flag bool) {
	cfg, ok := m["key"]
	if !ok && flag {
		return
	}
	UseConfig(cfg) // want "cannot prove constraint: cfg != nil"
	// Complex conditions need more sophisticated handling
}
