package crossfile

func TestCrossFile() {
	// This should ERROR - -1 violates x > 0
	ProcessData(-1, "test")
	
	// This should PASS - 5 satisfies x > 0
	ProcessData(5, "hello")
	
	// This should ERROR - nil violates cfg != nil
	UseConfig(nil)
}
