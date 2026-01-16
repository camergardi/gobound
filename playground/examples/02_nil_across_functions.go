// Nil Assertions Across Function Boundaries
//
// This example demonstrates tricky scenarios where nil checks
// happen in one function but usage occurs in another.

package examples

import "errors"

type User struct {
	Name  string
	Email string
}

type Config struct {
	Debug   bool
	Timeout int
}

// returns: user != nil (when err == nil)
func LoadUser(id int) (*User, error) {
	if id <= 0 {
		return nil, errors.New("invalid id") // want "return violates constraint: user != nil"
	}
	return &User{Name: "Test"}, nil
}

// requires: user != nil
func SendEmail(user *User) error {
	return nil // uses user.Email
}

// requires: cfg != nil
func ApplyConfig(cfg *Config) {
	// uses cfg.Debug
}

// TRICKY CASE 1: The nil check happens in caller
func ProcessUserSafe(id int) error {
	user, err := LoadUser(id)
	if err != nil {
		return err
	}
	// After error check, LoadUser guarantees user != nil
	return SendEmail(user) // OK: user != nil proven
}

// TRICKY CASE 2: Missing error check
func ProcessUserUnsafe(id int) error {
	user, _ := LoadUser(id) // Ignores error!
	return SendEmail(user)  // want "cannot prove constraint: user != nil"
}

// TRICKY CASE 3: Check in helper, use in caller
// requires: cfg != nil
func validateConfig(cfg *Config) bool {
	return cfg.Timeout > 0
}

func UseConfigSafe(cfg *Config) {
	if cfg == nil {
		return
	}
	// cfg != nil is established
	if validateConfig(cfg) { // OK: cfg != nil
		ApplyConfig(cfg)     // OK: cfg != nil
	}
}

func UseConfigUnsafe(cfg *Config) {
	if validateConfig(cfg) { // want "cannot prove constraint: cfg != nil"
		ApplyConfig(cfg)     // want "cannot prove constraint: cfg != nil"
	}
}

// TRICKY CASE 4: Nil check in different branch
func ConditionalNil(flag bool, user *User) {
	if flag {
		if user == nil {
			return
		}
	}
	// user may still be nil if flag was false!
	// NOTE: gobound currently can track this through if-branch facts
	SendEmail(user)
}

// TRICKY CASE 5: Double indirection with field constraints
type Container struct {
	User *User
}

// requires: c != nil
// requires: c.User != nil
func ProcessContainer(c *Container) {
	SendEmail(c.User) // OK with field constraint support
}

func TestContainer(c *Container) {
	if c == nil {
		return
	}
	// c != nil established, but c.User might be nil
	ProcessContainer(c) // want "cannot prove constraint: c.User != nil"
}

func TestContainerSafe(c *Container) {
	if c == nil || c.User == nil {
		return
	}
	// Both c != nil and c.User != nil established via if-branch facts
	ProcessContainer(c) // OK
}
