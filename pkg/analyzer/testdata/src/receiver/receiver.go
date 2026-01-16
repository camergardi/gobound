package receiver

type Config struct{}

// requires: c != nil
func (c *Config) Process() {}

// requires: c != nil
func (c *Config) GetName() string { return "" }

func TestReceiverNilCheck() {
	cfg := &Config{}
	cfg.Process() // OK - cfg is non-nil (address-of)

	var nilCfg *Config
	nilCfg.Process() // want "cannot prove constraint: c != nil"
}

func TestReceiverWithNew() {
	cfg := new(Config)
	cfg.Process() // OK - new() returns non-nil
}

func TestReceiverWithAddressOfLiteral() {
	(&Config{}).Process() // OK - &Config{} is non-nil
}

func TestReceiverUnknown() {
	cfg := getConfig()
	cfg.Process() // want "cannot prove constraint: c != nil"
}

func getConfig() *Config { return nil }
