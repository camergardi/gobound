package testdata

// requires: x > 0
func positive(x int) {}

// requires: s != ""
// requires: len(s) < 100
func bounded(s string) {}

// returns: result >= 0
func absolute(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func withAssumes() {
	val := external()
	// assumes: val != nil
	val.Method()
}

func external() *Config { return nil }

type Config struct{}

func (c *Config) Method() {}
