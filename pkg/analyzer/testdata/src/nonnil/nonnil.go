package nonnil

// Test built-in non-nil expressions that should satisfy requires: x != nil

type Config struct {
	Name string
}

// requires: data != nil
func ProcessBytes(data []byte) {}

// requires: items != nil
func ProcessInts(items []int) {}

// requires: m != nil
func ProcessMap(m map[string]int) {}

// requires: ch != nil
func ProcessChan(ch chan int) {}

// requires: ptr != nil
func ProcessPtr(ptr *int) {}

// requires: fn != nil
func ProcessFunc(fn func()) {}

// requires: cfg != nil
func ProcessConfig(cfg *Config) {}

// Test make() calls - all should pass (no warnings)
func TestMakeCalls() {
	ProcessBytes(make([]byte, 10))     // OK - make returns non-nil
	ProcessInts(make([]int, 5))        // OK - make returns non-nil
	ProcessMap(make(map[string]int))   // OK - make returns non-nil
	ProcessChan(make(chan int))        // OK - make returns non-nil
	ProcessChan(make(chan int, 10))    // OK - make returns non-nil (buffered)
}

// Test new() calls - should pass (no warnings)
func TestNewCalls() {
	ProcessPtr(new(int))    // OK - new returns non-nil
	ProcessConfig(new(Config)) // OK - new returns non-nil
}

// Test type conversions - should pass (no warnings)
func TestTypeConversions() {
	ProcessBytes([]byte("hello"))  // OK - conversion from string is non-nil
	ProcessBytes([]byte(""))       // OK - even empty string conversion is non-nil
}

// Test slice/array literals - should pass (no warnings)
func TestSliceLiterals() {
	ProcessInts([]int{1, 2, 3})  // OK - slice literal is non-nil
	ProcessInts([]int{})        // OK - empty slice literal is non-nil
	ProcessBytes([]byte{1, 2})  // OK - byte slice literal is non-nil
}

// Test address-of composite literal - should pass (no warnings)
func TestAddressOfLiteral() {
	ProcessConfig(&Config{})           // OK - &T{} is non-nil
	ProcessConfig(&Config{Name: "x"})  // OK - &T{...} is non-nil
}

// Test address-of variable - should pass (no warnings)
func TestAddressOfVariable() {
	x := 5
	ProcessPtr(&x)  // OK - &x is non-nil

	cfg := Config{}
	ProcessConfig(&cfg)  // OK - &cfg is non-nil
}

// Test function literals - should pass (no warnings)
func TestFunctionLiterals() {
	ProcessFunc(func() {})           // OK - function literal is non-nil
	ProcessFunc(func() { x := 1; _ = x })  // OK - function literal is non-nil
}

// Test explicit nil - should fail
func TestNilArgument() {
	ProcessPtr(nil)    // want "constraint violated: ptr != nil"
	ProcessConfig(nil) // want "constraint violated: cfg != nil"
	ProcessFunc(nil)   // want "constraint violated: fn != nil"
	ProcessBytes(nil)  // want "constraint violated: data != nil"
	ProcessMap(nil)    // want "constraint violated: m != nil"
}

// Test unknown variables - should warn (cannot prove)
func TestUnknownVariables() {
	p := getUnknownPtr()
	ProcessPtr(p) // want "cannot prove constraint: ptr != nil"

	b := getUnknownBytes()
	ProcessBytes(b) // want "cannot prove constraint: data != nil"

	m := getUnknownMap()
	ProcessMap(m) // want "cannot prove constraint: m != nil"

	fn := getUnknownFunc()
	ProcessFunc(fn) // want "cannot prove constraint: fn != nil"
}

func getUnknownPtr() *int            { return nil }
func getUnknownBytes() []byte        { return nil }
func getUnknownMap() map[string]int  { return nil }
func getUnknownFunc() func()         { return nil }
