package crossfile

// requires: x > 0
// requires: name != ""
func ProcessData(x int, name string) int {
	return x * len(name)
}

// requires: cfg != nil
func UseConfig(cfg *Config) {
	_ = cfg
}

type Config struct {
	Value int
}
