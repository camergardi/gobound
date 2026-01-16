// gobound:ignore-file
package testdata

// This entire file should be ignored due to ignore-file directive at top

// requires: x > 0
func ignoredFunc1(x int) {}

// requires: s != ""
func ignoredFunc2(s string) {}

func caller() {
	ignoredFunc1(-1)  // Would violate x > 0, but file is ignored
	ignoredFunc2("")  // Would violate s != "", but file is ignored
}
