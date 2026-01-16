package testdata

// requires: x > 0
func requiresPositive(x int) {}

// requires: s != ""
func requiresNonEmpty(s string) {}

func testIgnoreBlock() {
	// gobound:ignore-block start
	requiresPositive(-1)  // ignored - inside block
	requiresPositive(-2)  // ignored - inside block
	requiresNonEmpty("")  // ignored - inside block
	// gobound:ignore-block end
	requiresPositive(-3)  // NOT ignored - after block (should produce diagnostic)
}

func testNestedContent() {
	requiresPositive(1)  // OK - valid call

	// gobound:ignore-block start
	// This block contains multiple violations that are all ignored
	for i := 0; i < 5; i++ {
		requiresPositive(-i)  // ignored
		requiresNonEmpty("")  // ignored
	}
	// gobound:ignore-block end

	requiresNonEmpty("valid")  // OK - valid call
	requiresPositive(-999)     // NOT ignored - outside block (should produce diagnostic)
}
