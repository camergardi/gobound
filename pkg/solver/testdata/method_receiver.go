package testdata

// Example demonstrating method receiver nil checking

type Context struct {
	Facts []Fact
}

type Fact struct {
	Name string
}

// requires: c != nil
func (c *Context) AddFact(f Fact) {
	c.Facts = append(c.Facts, f)
}

// requires: c != nil
// requires: f != nil
func (c *Context) AddFactPtr(f *Fact) {
	c.Facts = append(c.Facts, *f)
}

// No receiver constraint - should not warn about receiver
func (c *Context) Count() int {
	if c == nil {
		return 0
	}
	return len(c.Facts)
}

func testMethodReceiverNilCheck() {
	// Case 1: Nil receiver variable - should warn
	var ctx *Context
	ctx.AddFact(Fact{Name: "test"}) // WARNING: cannot prove c != nil

	// Case 2: Non-nil receiver from constructor - should pass
	ctx2 := &Context{}
	ctx2.AddFact(Fact{Name: "test"}) // PASS - literal &Context{} is non-nil

	// Case 3: Method with no receiver constraint - should not warn about receiver
	var ctx3 *Context
	_ = ctx3.Count() // No warning about receiver (no constraint)

	// Case 4: Method with both receiver and param constraints
	var ctx4 *Context
	ctx4.AddFactPtr(nil) // ERROR: f != nil violated, WARNING: c != nil cannot be proven
}
