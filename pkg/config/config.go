// Package config handles configuration loading for gobound.
package config

// Config holds the gobound configuration.
type Config struct {
	// WarnLevel controls how warnings are handled.
	// "error" = treat warnings as errors
	// "warn"  = show both errors and warnings (default)
	// "off"   = only show errors
	WarnLevel string `yaml:"warn-level"`

	// Exclude is a list of file patterns to exclude from checking.
	// Supports glob patterns like "vendor/", "*_test.go".
	Exclude []string `yaml:"exclude"`
}

// DefaultConfig returns the default configuration.
func DefaultConfig() *Config {
	return &Config{
		WarnLevel: "warn",
		Exclude:   []string{},
	}
}

// IsExcluded checks if a file path matches any exclude pattern.
func (c *Config) IsExcluded(path string) bool {
	for _, pattern := range c.Exclude {
		if matchPattern(pattern, path) {
			return true
		}
	}
	return false
}

// matchPattern checks if a path matches a glob-like pattern.
// Supports:
//   - Exact directory match: "vendor/" matches paths starting with "vendor/"
//   - Glob patterns: "*_test.go" matches files ending with "_test.go"
func matchPattern(pattern, path string) bool {
	// Handle directory patterns (ending with /)
	if len(pattern) > 0 && pattern[len(pattern)-1] == '/' {
		dirPattern := pattern[:len(pattern)-1]
		if len(path) >= len(dirPattern) && path[:len(dirPattern)] == dirPattern {
			if len(path) == len(dirPattern) || path[len(dirPattern)] == '/' {
				return true
			}
		}
		return false
	}

	// Handle simple glob patterns with *
	if len(pattern) > 0 && pattern[0] == '*' {
		suffix := pattern[1:]
		return len(path) >= len(suffix) && path[len(path)-len(suffix):] == suffix
	}

	// Exact match
	return pattern == path
}
