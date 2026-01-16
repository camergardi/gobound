package lencheck

// requires: len(items) > 0
func NeedsNonEmpty(items []int) {}

// requires: len(s) >= 5
func NeedsAtLeast5(s string) {}

// requires: len(data) == 3
func NeedsExactly3(data []byte) {}

func TestLenConstraints() {
	NeedsNonEmpty([]int{1, 2, 3}) // OK - len is 3
	NeedsNonEmpty([]int{1})       // OK - len is 1
	NeedsNonEmpty([]int{})        // want "constraint violated: len\\(items\\) > 0"

	NeedsAtLeast5("hello") // OK - len is 5
	NeedsAtLeast5("hi")    // want "constraint violated: len\\(s\\) >= 5"

	NeedsExactly3([]byte{1, 2, 3}) // OK - len is 3
	NeedsExactly3([]byte{1, 2})    // want "constraint violated: len\\(data\\) == 3"
}
