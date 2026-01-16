package examples

// Methods and Interfaces
//
// This example shows constraints on method receivers,
// interface implementations, and type assertions.

type Buffer struct {
	data []byte
	pos  int
}

type Writer interface {
	Write([]byte) (int, error)
}

type Closer interface {
	Close() error
}

type WriteCloser interface {
	Writer
	Closer
}

// METHOD RECEIVER CONSTRAINTS

// requires: b != nil
// requires: len(b.data) > 0
func (b *Buffer) Read() byte {
	result := b.data[b.pos]
	b.pos++
	return result
}

// requires: b != nil
func (b *Buffer) Write(data []byte) {
	b.data = append(b.data, data...)
}

// requires: b != nil
// returns: result >= 0
func (b *Buffer) Len() int {
	return len(b.data)
}

func TestMethodReceivers() {
	// Nil receiver
	var nilBuf *Buffer
	nilBuf.Write([]byte{1, 2, 3}) // want "cannot prove: b != nil"

	// Valid receiver, empty data
	emptyBuf := &Buffer{}
	emptyBuf.Read() // want "cannot prove: len(b.data) > 0"

	// Valid receiver, has data
	buf := &Buffer{data: []byte{1, 2, 3}}
	buf.Read() // OK: buf != nil and len(buf.data) > 0
}

// BUILDER PATTERN - chained methods
type QueryBuilder struct {
	table  string
	wheres []string
}

// requires: qb != nil
// returns: result != nil
func (qb *QueryBuilder) Select(table string) *QueryBuilder {
	qb.table = table
	return qb
}

// requires: qb != nil
// requires: qb.table != ""
// returns: result != nil
func (qb *QueryBuilder) Where(cond string) *QueryBuilder {
	qb.wheres = append(qb.wheres, cond)
	return qb
}

// requires: qb != nil
// requires: qb.table != ""
func (qb *QueryBuilder) Execute() {}

func TestBuilderPattern() {
	qb := &QueryBuilder{}

	// Chained calls - each returns non-nil
	qb.Select("users").Where("id = 1").Execute() // OK

	// Starting from nil
	var nilQB *QueryBuilder
	nilQB.Select("users") // want "cannot prove: qb != nil"

	// Missing Select before Where
	qb2 := &QueryBuilder{}
	qb2.Where("id = 1") // want "cannot prove: qb.table != \"\""
}

// INTERFACE TYPE ASSERTIONS

// requires: w != nil
func WriteData(w Writer, data []byte) error {
	_, err := w.Write(data)
	return err
}

// requires: wc != nil
func WriteAndClose(wc WriteCloser, data []byte) error {
	_, err := wc.Write(data)
	if err != nil {
		wc.Close()
		return err
	}
	return wc.Close()
}

func TestInterfaceConstraints(w Writer) {
	if w == nil {
		return
	}
	WriteData(w, []byte("hello")) // OK: w != nil after check
}

func TestTypeAssertion(w Writer) {
	// Type assertion can return nil if w is nil
	if wc, ok := w.(WriteCloser); ok {
		// wc is non-nil if ok is true AND w was non-nil
		// But if w was nil, ok is false
		WriteAndClose(wc, []byte("data")) // Tricky: depends on w
	}
}

func TestTypeAssertionSafe(w Writer) {
	if w == nil {
		return
	}
	// w != nil

	if wc, ok := w.(WriteCloser); ok {
		// w != nil AND ok == true means wc != nil
		WriteAndClose(wc, []byte("data")) // OK
	}
}

// EMBEDDING AND PROMOTION
type EnhancedBuffer struct {
	*Buffer // Embedded pointer - could be nil!
	extra   int
}

// requires: eb != nil
// requires: eb.Buffer != nil
func (eb *EnhancedBuffer) EnhancedWrite(data []byte) {
	eb.Write(data) // Calls embedded Buffer.Write
}

func TestEmbedding() {
	eb := &EnhancedBuffer{} // Buffer is nil!
	eb.EnhancedWrite([]byte{1}) // want "cannot prove: eb.Buffer != nil"

	eb2 := &EnhancedBuffer{Buffer: &Buffer{}}
	eb2.EnhancedWrite([]byte{1}) // OK
}
