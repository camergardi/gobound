package fieldconstraint

// Test field/selector constraint support.
// Constraints like `// requires: c.User != nil` should be recognized
// and facts about field accesses should be tracked.

type User struct {
	Name  string
	Email *Email
}

type Email struct {
	Address string
}

type Container struct {
	User   *User
	Config *Config
}

type Config struct {
	Enabled bool
	Timeout int
}

// ===========================================================================
// BASIC FIELD CONSTRAINTS
// ===========================================================================

// requires: u != nil
func useUser(u *User) {}

// requires: e != nil
func useEmail(e *Email) {}

// requires: c != nil
func useConfig(c *Config) {}

// requires: c.User != nil
func processUser(c *Container) {}

// requires: c.Config != nil
func processConfig(c *Container) {}

// Test calling a function with field constraint - should warn
func testFieldConstraintWarning(c *Container) {
	processUser(c) // want "cannot prove constraint: c.User != nil"
}

// Test calling a function after checking the field
func testFieldConstraintAfterCheck(c *Container) {
	if c.User != nil {
		processUser(c) // OK - c.User != nil is known
	}
	processUser(c) // want "cannot prove constraint: c.User != nil"
}

// Test early return pattern with field check
func testFieldConstraintEarlyReturn(c *Container) {
	if c.User == nil {
		return
	}
	processUser(c) // OK - c.User != nil after early return
}

// ===========================================================================
// PASSING FIELDS AS ARGUMENTS
// ===========================================================================

// Test passing a field directly when constraint is on the field
func testPassField(c *Container) {
	useUser(c.User) // want "cannot prove constraint: u != nil"
}

// Test passing a field after checking it
func testPassFieldAfterCheck(c *Container) {
	if c.User != nil {
		useUser(c.User) // OK - c.User != nil is known
	}
}

// Test passing a field with early return
func testPassFieldEarlyReturn(c *Container) {
	if c.User == nil {
		return
	}
	useUser(c.User) // OK - c.User != nil after early return
}

// ===========================================================================
// NESTED FIELD CONSTRAINTS
// ===========================================================================

// requires: c.User.Email != nil
func processEmail(c *Container) {}

// Test nested field constraint - should warn
func testNestedFieldWarning(c *Container) {
	processEmail(c) // want "cannot prove constraint: c.User.Email != nil"
}

// Test nested field after checking
func testNestedFieldAfterCheck(c *Container) {
	if c.User != nil && c.User.Email != nil {
		processEmail(c) // OK - c.User.Email != nil is known
	}
}

// Test nested field with early return
func testNestedFieldEarlyReturn(c *Container) {
	if c.User == nil {
		return
	}
	if c.User.Email == nil {
		return
	}
	processEmail(c) // OK - c.User.Email != nil after early returns
}

// ===========================================================================
// MULTIPLE FIELD CONSTRAINTS
// ===========================================================================

// requires: c.User != nil
// requires: c.Config != nil
func processBoth(c *Container) {}

// Test multiple field constraints - should warn for both
func testMultipleFieldWarnings(c *Container) {
	processBoth(c) // want "cannot prove constraint: c.User != nil" "cannot prove constraint: c.Config != nil"
}

// Test multiple field constraints with one checked
func testMultipleFieldsPartialCheck(c *Container) {
	if c.User != nil {
		processBoth(c) // want "cannot prove constraint: c.Config != nil"
	}
}

// Test multiple field constraints with both checked
func testMultipleFieldsBothChecked(c *Container) {
	if c.User != nil && c.Config != nil {
		processBoth(c) // OK - both fields are non-nil
	}
}

// ===========================================================================
// FIELD CONSTRAINTS ON PARAMETERS
// ===========================================================================

// requires: c != nil
// requires: c.User != nil
func needsContainerAndUser(c *Container) {}

// Test that container check alone is not enough
func testContainerCheckNotEnough(c *Container) {
	if c != nil {
		needsContainerAndUser(c) // want "cannot prove constraint: c.User != nil"
	}
}

// Test both checks
func testBothChecks(c *Container) {
	if c != nil && c.User != nil {
		needsContainerAndUser(c) // OK - both constraints satisfied
	}
}

// ===========================================================================
// PROPAGATION FROM PARAMETER CONSTRAINTS
// ===========================================================================

// requires: c != nil
// requires: c.User != nil
func processWithKnownUser(c *Container) {
	// Inside this function, c.User is known to be non-nil
	useUser(c.User) // OK - c.User != nil from parameter constraint
}

// requires: c.User != nil
func processAndPassUser(c *Container) {
	useUser(c.User) // OK - c.User != nil from parameter constraint
}

// ===========================================================================
// DIFFERENT VARIABLES WITH SAME FIELD
// ===========================================================================

func testDifferentVarsSameField(a, b *Container) {
	if a.User != nil {
		useUser(a.User) // OK - a.User != nil
		useUser(b.User) // want "cannot prove constraint: u != nil"
	}
}

// ===========================================================================
// NUMERIC FIELD CONSTRAINTS
// ===========================================================================

// requires: n > 0
func needsPositive(n int) {}

// requires: c.Config.Timeout > 0
func needsTimeout(c *Container) {}

func testNumericFieldConstraint(c *Container) {
	needsTimeout(c) // want "cannot prove constraint: c.Config.Timeout > 0"
}

func testNumericFieldAfterCheck(c *Container) {
	if c.Config != nil && c.Config.Timeout > 0 {
		needsTimeout(c) // OK - c.Config.Timeout > 0 is known
	}
}

// ===========================================================================
// EDGE CASES
// ===========================================================================

// Test with nil container (should not crash)
func testNilContainer() {
	var c *Container
	processUser(c) // want "cannot prove constraint: c.User != nil"
}

// Test field access through type assertion (not supported yet)
type HasUser interface {
	GetUser() *User
}

// Test that simple identifier constraints still work
// requires: x != nil
func needsNonNil(x *int) {}

func testSimpleConstraintStillWorks(x *int) {
	needsNonNil(x) // want "cannot prove constraint: x != nil"
}

func testSimpleConstraintWithCheck(x *int) {
	if x != nil {
		needsNonNil(x) // OK
	}
}
