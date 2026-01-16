//go:build js && wasm

package main

import (
	"encoding/json"
	"syscall/js"
)

func main() {
	// Register JavaScript functions
	js.Global().Set("goboundParseConstraints", js.FuncOf(parseConstraintsJS))
	js.Global().Set("goboundValidateConstraint", js.FuncOf(validateConstraintJS))

	// Keep program running
	select {}
}

// parseConstraintsJS is the JavaScript-callable wrapper for ParseConstraints
// Usage: goboundParseConstraints(code) -> JSON string with array of constraints
func parseConstraintsJS(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return toJSONString(ParseResult{
			Success: false,
			Error:   "parseConstraints requires 1 argument: code string",
		})
	}

	code := args[0].String()
	constraints := ParseConstraints(code)

	return toJSONString(ParseResult{
		Success:     true,
		Constraints: constraints,
	})
}

// validateConstraintJS is the JavaScript-callable wrapper for ValidateConstraint
// Usage: goboundValidateConstraint(constraint) -> JSON string with validation result
func validateConstraintJS(this js.Value, args []js.Value) interface{} {
	if len(args) < 1 {
		return toJSONString(ValidationResult{
			Valid: false,
			Error: "validateConstraint requires 1 argument: constraint string",
		})
	}

	constraint := args[0].String()
	valid, errMsg := ValidateConstraint(constraint)

	return toJSONString(ValidationResult{
		Valid: valid,
		Error: errMsg,
	})
}

// ParseResult is the response structure for parseConstraints
type ParseResult struct {
	Success     bool         `json:"success"`
	Constraints []Constraint `json:"constraints,omitempty"`
	Error       string       `json:"error,omitempty"`
}

// ValidationResult is the response structure for validateConstraint
type ValidationResult struct {
	Valid bool   `json:"valid"`
	Error string `json:"error,omitempty"`
}

// toJSONString converts a value to a JSON string, handling errors gracefully
func toJSONString(v interface{}) string {
	data, err := json.Marshal(v)
	if err != nil {
		return `{"success":false,"error":"JSON marshaling failed"}`
	}
	return string(data)
}
