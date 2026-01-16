package stdlib

// Test standard library knowledge: built-in knowledge about common stdlib
// function behaviors that can be used to verify constraints.
//
// Task 3.1: Standard Library Knowledge
// This test file documents expected behaviors for stdlib functions:
// - os.ReadFile: returns ([]byte, error) - bytes non-nil when err == nil
// - json.Marshal: returns ([]byte, error) - bytes non-nil when err == nil
// - strings.Split: always returns non-nil slice
// - fmt.Sprintf: always returns a string (non-empty depends on format)
// - fmt.Errorf: always returns non-nil error
// - errors.New: always returns non-nil error

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
)

// Helper functions with constraints

// requires: data != nil
func UseBytes(data []byte) {}

// requires: err != nil
func HandleError(err error) {}

// requires: items != nil
func UseSlice(items []string) {}

// requires: s != ""
func UseNonEmptyString(s string) {}

// -------------------------------------------------------------------
// os.ReadFile tests
// Behavior: returns ([]byte, error) - bytes non-nil when err == nil
// -------------------------------------------------------------------

func TestOsReadFileWithCheck() {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		return
	}
	UseBytes(data) // OK - error checked, data is non-nil when err == nil
}

func TestOsReadFileNoCheck() {
	data, _ := os.ReadFile("test.txt")
	UseBytes(data) // want "cannot prove constraint: data != nil"
}

func TestOsReadFileWithCheckContinue() {
	for i := 0; i < 10; i++ {
		data, err := os.ReadFile("test.txt")
		if err != nil {
			continue
		}
		UseBytes(data) // OK - error checked with continue
	}
}

func TestOsReadFileWithCheckPanic() {
	data, err := os.ReadFile("test.txt")
	if err != nil {
		panic(err)
	}
	UseBytes(data) // OK - error checked with panic
}

func TestOsReadFileCheckAfterUse() {
	data, err := os.ReadFile("test.txt")
	UseBytes(data) // want "cannot prove constraint: data != nil"
	if err != nil {
		return
	}
}

// -------------------------------------------------------------------
// strings.Split tests
// Behavior: always returns non-nil slice (even for empty input)
// -------------------------------------------------------------------

func TestStringsSplitBasic() {
	parts := strings.Split("a,b,c", ",")
	UseSlice(parts) // OK - strings.Split always returns non-nil
}

func TestStringsSplitEmptyInput() {
	parts := strings.Split("", ",")
	UseSlice(parts) // OK - strings.Split returns non-nil even for empty input
}

func TestStringsSplitNoMatch() {
	parts := strings.Split("abc", ",")
	UseSlice(parts) // OK - strings.Split returns non-nil (single element slice)
}

func TestStringsSplitN() {
	parts := strings.SplitN("a,b,c", ",", 2)
	UseSlice(parts) // OK - strings.SplitN also always returns non-nil
}

func TestStringsSplitAfter() {
	parts := strings.SplitAfter("a,b,c", ",")
	UseSlice(parts) // OK - strings.SplitAfter also always returns non-nil
}

func TestStringsFields() {
	parts := strings.Fields("  foo bar  baz   ")
	UseSlice(parts) // OK - strings.Fields always returns non-nil
}

// -------------------------------------------------------------------
// fmt.Sprintf tests
// Behavior: always returns a string (result is always valid string)
// -------------------------------------------------------------------

func TestFmtSprintfBasic() {
	s := fmt.Sprintf("Hello, %s!", "World")
	_ = s // OK - fmt.Sprintf always returns a valid string
}

func TestFmtSprintfNumeric() {
	s := fmt.Sprintf("Value: %d", 42)
	_ = s // OK - fmt.Sprintf always returns a valid string
}

// Note: Cannot guarantee non-empty string - fmt.Sprintf("") returns ""
// So we don't test UseNonEmptyString with fmt.Sprintf

// -------------------------------------------------------------------
// fmt.Errorf tests
// Behavior: always returns non-nil error
// -------------------------------------------------------------------

func TestFmtErrorfBasic() {
	err := fmt.Errorf("something went wrong")
	HandleError(err) // OK - fmt.Errorf always returns non-nil error
}

func TestFmtErrorfWithArgs() {
	err := fmt.Errorf("error code: %d", 500)
	HandleError(err) // OK - fmt.Errorf always returns non-nil error
}

func TestFmtErrorfWithWrapping() {
	original := errors.New("original")
	err := fmt.Errorf("wrapped: %w", original)
	HandleError(err) // OK - fmt.Errorf always returns non-nil error
}

// -------------------------------------------------------------------
// errors.New tests
// Behavior: always returns non-nil error
// -------------------------------------------------------------------

func TestErrorsNewBasic() {
	err := errors.New("something went wrong")
	HandleError(err) // OK - errors.New always returns non-nil error
}

func TestErrorsNewEmpty() {
	err := errors.New("")
	HandleError(err) // OK - errors.New returns non-nil even for empty string
}

// -------------------------------------------------------------------
// json.Marshal tests
// Behavior: returns ([]byte, error) - bytes non-nil when err == nil
// -------------------------------------------------------------------

type Sample struct {
	Name  string
	Value int
}

func TestJsonMarshalWithCheck() {
	data, err := json.Marshal(Sample{Name: "test", Value: 42})
	if err != nil {
		return
	}
	UseBytes(data) // OK - error checked, data is non-nil when err == nil
}

func TestJsonMarshalNoCheck() {
	data, _ := json.Marshal(Sample{Name: "test", Value: 42})
	UseBytes(data) // want "cannot prove constraint: data != nil"
}

func TestJsonMarshalWithCheckPanic() {
	data, err := json.Marshal(Sample{Name: "test", Value: 42})
	if err != nil {
		panic(err)
	}
	UseBytes(data) // OK - error checked with panic
}

func TestJsonMarshalIndentWithCheck() {
	data, err := json.MarshalIndent(Sample{Name: "test", Value: 42}, "", "  ")
	if err != nil {
		return
	}
	UseBytes(data) // OK - error checked, data is non-nil when err == nil
}

func TestJsonMarshalIndentNoCheck() {
	data, _ := json.MarshalIndent(Sample{Name: "test", Value: 42}, "", "  ")
	UseBytes(data) // want "cannot prove constraint: data != nil"
}

// -------------------------------------------------------------------
// Combined / Edge cases
// -------------------------------------------------------------------

func TestMultipleStdlibCalls() {
	// Test that multiple stdlib calls can be tracked independently
	data, err := os.ReadFile("config.json")
	if err != nil {
		return
	}
	UseBytes(data) // OK - os.ReadFile error checked

	parts := strings.Split(string(data), "\n")
	UseSlice(parts) // OK - strings.Split always non-nil

	err2 := fmt.Errorf("processed %d lines", len(parts))
	HandleError(err2) // OK - fmt.Errorf always non-nil
}

func TestStdlibWithDifferentErrorVariables() {
	data1, err1 := os.ReadFile("file1.txt")
	data2, err2 := os.ReadFile("file2.txt")

	if err1 != nil {
		return
	}
	UseBytes(data1) // OK - err1 checked

	UseBytes(data2) // want "cannot prove constraint: data != nil"
	_ = err2
}

func TestStdlibErrorCheckWrongVariable() {
	data, err := os.ReadFile("test.txt")
	otherErr := getError()
	if otherErr != nil {
		return
	}
	_ = err
	UseBytes(data) // want "cannot prove constraint: data != nil"
}

func getError() error { return nil }

// -------------------------------------------------------------------
// Negative tests - unknown function results
// -------------------------------------------------------------------

func TestUnknownFunctionBytes() {
	data := getUnknownBytes()
	UseBytes(data) // want "cannot prove constraint: data != nil"
}

func TestUnknownFunctionSlice() {
	items := getUnknownSlice()
	UseSlice(items) // want "cannot prove constraint: items != nil"
}

func TestUnknownFunctionError() {
	err := getUnknownError()
	HandleError(err) // want "cannot prove constraint: err != nil"
}

func getUnknownBytes() []byte    { return nil }
func getUnknownSlice() []string  { return nil }
func getUnknownError() error     { return nil }
