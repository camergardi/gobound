package constants

// Test constant expressions and named constants

const (
	MaxSize   = 100
	MinSize   = 1
	ZeroConst = 0
	EmptyStr  = ""
	HelloStr  = "hello"
)

// requires: x > 0
func NeedsPositive(x int) {}

// requires: s != ""
func NeedsNonEmpty(s string) {}

func TestNamedConstants() {
	NeedsPositive(MaxSize) // OK - MaxSize is 100
	NeedsPositive(MinSize) // OK - MinSize is 1
	NeedsPositive(ZeroConst) // want "constraint violated: x > 0"
}

func TestConstExpressions() {
	NeedsPositive(1 + 2)      // OK - evaluates to 3
	NeedsPositive(10 - 5)     // OK - evaluates to 5
	NeedsPositive(2 * 3)      // OK - evaluates to 6
	NeedsPositive(10 / 2)     // OK - evaluates to 5
	NeedsPositive(1 - 2)      // want "constraint violated: x > 0"
	NeedsPositive(0 + 0)      // want "constraint violated: x > 0"
}

func TestStringConstants() {
	NeedsNonEmpty(HelloStr) // OK - HelloStr is "hello"
	NeedsNonEmpty(EmptyStr) // want `constraint violated: s != ""`
}

func TestComplexExpressions() {
	const localConst = 42
	NeedsPositive(localConst) // OK - local const is 42

	const negConst = -5
	NeedsPositive(negConst) // want "constraint violated: x > 0"
}
