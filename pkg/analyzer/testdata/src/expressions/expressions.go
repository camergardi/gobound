package expressions

// requires: x > 0
func NeedsPositive(x int) {}

// requires: ptr != nil
func NeedsNonNil(ptr *int) {}

// requires: cfg != nil
func UseConfig(cfg *Config) {}

type Config struct {
	Value int
}

// === TYPE CONVERSIONS ===

func TestTypeConversions() {
	var i32 int32 = 5
	NeedsPositive(int(i32)) // want "cannot prove constraint: x > 0"

	var i64 int64 = -5
	NeedsPositive(int(i64)) // want "cannot prove constraint: x > 0"
}

// === NESTED FUNCTION CALLS ===

func GetPositive() int { return 5 }
func GetNegative() int { return -5 }

func TestNestedCalls() {
	NeedsPositive(GetPositive()) // want "cannot prove constraint: x > 0"
	NeedsPositive(GetNegative()) // want "cannot prove constraint: x > 0"
}

// === STRUCT LITERALS ===

func TestStructLiterals() {
	UseConfig(&Config{})         // OK - &T{} is non-nil
	UseConfig(&Config{Value: 5}) // OK - &T{...} is non-nil
	UseConfig(new(Config))       // OK - new() is non-nil
}

// === POINTER EXPRESSIONS ===

func TestPointerExpressions() {
	x := 5
	NeedsNonNil(&x) // OK - address-of is non-nil

	var p *int
	NeedsNonNil(p) // want "cannot prove constraint: ptr != nil"

	arr := [3]int{1, 2, 3}
	NeedsNonNil(&arr[0]) // OK - address of array element
}

// === UNARY EXPRESSIONS ===

func TestUnaryExpressions() {
	NeedsPositive(-(-5)) // OK - nested negation evaluates to 5
	NeedsPositive(+5)    // OK - unary plus on positive constant
	NeedsPositive(-5)    // want "constraint violated: x > 0"
}

// === BINARY EXPRESSIONS (constant evaluation supported) ===

func TestBinaryExpressions() {
	NeedsPositive(2 + 3)  // OK - constant expression evaluates to 5
	NeedsPositive(10 - 5) // OK - constant expression evaluates to 5
	NeedsPositive(2 * 3)  // OK - constant expression evaluates to 6
}

// === SLICE/ARRAY/MAP EXPRESSIONS ===

// requires: items != nil
func NeedsNonNilSlice(items []int) {}

// requires: m != nil
func NeedsNonNilMap(m map[string]int) {}

func TestCollectionExpressions() {
	NeedsNonNilSlice([]int{1, 2, 3})     // OK - slice literal
	NeedsNonNilSlice([]int{})            // OK - empty slice literal is non-nil
	NeedsNonNilSlice(make([]int, 5))     // OK - make is non-nil
	NeedsNonNilSlice(nil)                // want "constraint violated: items != nil"

	NeedsNonNilMap(map[string]int{})     // OK - map literal
	NeedsNonNilMap(make(map[string]int)) // OK - make is non-nil
	NeedsNonNilMap(nil)                  // want "constraint violated: m != nil"
}

// === FUNCTION LITERALS ===

// requires: fn != nil
func NeedsFunc(fn func()) {}

func TestFunctionLiterals() {
	NeedsFunc(func() {})                    // OK - function literal is non-nil
	NeedsFunc(func() { x := 1; _ = x })     // OK
	NeedsFunc(nil)                          // want "constraint violated: fn != nil"
}

// === CHANNEL EXPRESSIONS ===

// requires: ch != nil
func NeedsChan(ch chan int) {}

func TestChannelExpressions() {
	NeedsChan(make(chan int))     // OK - make is non-nil
	NeedsChan(make(chan int, 10)) // OK - buffered channel
	NeedsChan(nil)                // want "constraint violated: ch != nil"
}
