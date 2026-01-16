package crossfile

// requires: x > 0
func NeedsPositive(x int) {}

// requires: cfg != nil
func UseConfig(cfg *Config) {}

// returns: result != nil
func NewConfig() *Config {
	return &Config{}
}

// returns: result != nil (when err == nil)
func LoadConfig() (*Config, error) {
	return &Config{}, nil
}

type Config struct {
	Name string
}
