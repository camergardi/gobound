package methodchain

// Test method chaining patterns where methods return the receiver.

type QueryBuilder struct {
	table string
}

// requires: qb != nil
// returns: result != nil
func (qb *QueryBuilder) Select(table string) *QueryBuilder {
	qb.table = table
	return qb // Should satisfy result != nil because qb != nil
}

// requires: qb != nil
func useBuilder(qb *QueryBuilder) {}

func TestMethodChain() {
	qb := &QueryBuilder{}
	result := qb.Select("users")
	useBuilder(result) // Should be OK - Select returns non-nil
}

func TestDirectChain() {
	qb := &QueryBuilder{}
	useBuilder(qb.Select("users")) // Should be OK - Select returns non-nil
}
