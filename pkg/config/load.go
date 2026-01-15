package config

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

const configFileName = ".gobound.yaml"

// Load looks for and loads a .gobound.yaml config file.
// It searches the current directory and parent directories.
// Returns the default config if no file is found.
func Load() (*Config, error) {
	return LoadFrom(".")
}

// LoadFrom looks for and loads a .gobound.yaml config file,
// starting from the given directory and searching parent directories.
// Returns the default config if no file is found.
func LoadFrom(startDir string) (*Config, error) {
	configPath := findConfigFile(startDir)
	if configPath == "" {
		return DefaultConfig(), nil
	}

	return LoadFile(configPath)
}

// LoadFile loads configuration from a specific file path.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	config := DefaultConfig()
	if err := yaml.Unmarshal(data, config); err != nil {
		return nil, err
	}

	return config, nil
}

// findConfigFile searches for .gobound.yaml starting from startDir
// and walking up parent directories. Returns empty string if not found.
func findConfigFile(startDir string) string {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return ""
	}

	for {
		configPath := filepath.Join(dir, configFileName)
		if _, err := os.Stat(configPath); err == nil {
			return configPath
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			// Reached root
			break
		}
		dir = parent
	}

	return ""
}

// Merge merges CLI flags into the configuration.
// CLI flags take precedence over config file values.
func (c *Config) Merge(warnLevel string) *Config {
	result := *c // Copy

	// Only override if CLI flag was explicitly set (non-empty)
	if warnLevel != "" {
		result.WarnLevel = warnLevel
	}

	return &result
}
