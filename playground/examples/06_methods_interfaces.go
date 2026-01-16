package examples

// Methods and Interfaces
//
// This example shows how gobound handles method receivers
// and interface types.

// ==== METHOD RECEIVER CONSTRAINTS ====

type Buffer struct {
	data []byte
}

// requires: b != nil
// requires: len(b.data) > 0
// returns: result >= 0
func (b *Buffer) Write() int {
	return len(b.data) // OK: len() is always >= 0
}

// requires: b != nil
func (b *Buffer) Reset() {
	b.data = nil
}

func TestBuffer() {
	buf := &Buffer{data: []byte("hello")}
	buf.Write() // OK: buf is non-nil
	buf.Reset() // OK

	var nilBuf *Buffer
	nilBuf.Write() // want "cannot prove constraint: .* != nil"
}

// ==== BUILDER PATTERN ====

type QueryBuilder struct {
	table  string
	fields []string
}

// requires: qb != nil
// requires: qb.table != ""
// returns: result != nil
func (qb *QueryBuilder) Select() *QueryBuilder {
	return qb
}

// requires: qb != nil
func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.table = table
	return qb
}

func TestQueryBuilder() {
	qb := &QueryBuilder{}
	qb.From("users").Select() // want "cannot prove constraint: qb != nil"

	var nilQB *QueryBuilder
	nilQB.Select() // want "cannot prove constraint: qb != nil"
}

// ==== INTERFACE RECEIVERS ====

type Writer interface {
	Write(data []byte) error
}

type FileWriter struct {
	path string
}

// requires: w != nil
// requires: len(data) > 0
func (w *FileWriter) Write(data []byte) error {
	return nil
}

// requires: w != nil
// requires: len(data) > 0
func WriteData(w Writer, data []byte) error {
	return w.Write(data) // want "cannot prove constraint: len\\(data\\) > 0"
}

func TestInterface() {
	fw := &FileWriter{path: "/tmp/test"}
	WriteData(fw, []byte("hello")) // OK

	var nilFW *FileWriter
	WriteData(nilFW, []byte("hello")) // want "cannot prove constraint: w != nil"
}

// ==== EMBEDDED STRUCTS ====

type ExtendedBuffer struct {
	Buffer
	name string
}

// requires: eb != nil
// requires: eb.Buffer != nil -- Note: embedded struct constraints are limited
func (eb *ExtendedBuffer) WriteNamed() int {
	return eb.Write()
}

func TestEmbedded() {
	eb := &ExtendedBuffer{
		Buffer: Buffer{data: []byte("test")},
		name:   "test",
	}
	eb.WriteNamed() // OK
}
