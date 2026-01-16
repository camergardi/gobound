// Package complex demonstrates advanced gobound constraint patterns.
//
// This file focuses on method receiver constraints, builder patterns,
// and interface constraint checking.
package complex

// =============================================================================
// METHOD RECEIVER CONSTRAINTS
// =============================================================================

// Buffer represents a byte buffer with methods that require non-nil receiver.
type Buffer struct {
	data []byte
	cap  int
}

// Write appends data to the buffer.
// requires: b != nil
// requires: data != nil
func (b *Buffer) Write(data []byte) *Buffer {
	b.data = append(b.data, data...)
	return b
}

// WriteString appends a string to the buffer.
// requires: b != nil
// requires: s != ""
func (b *Buffer) WriteString(s string) *Buffer {
	b.data = append(b.data, []byte(s)...)
	return b
}

// Read returns the buffer contents.
// requires: b != nil
// returns: result != nil
func (b *Buffer) Read() []byte {
	if b.data == nil {
		return []byte{}
	}
	return b.data
}

// Reset clears the buffer.
// requires: b != nil
func (b *Buffer) Reset() {
	b.data = nil
}

// Len returns the buffer length.
// requires: b != nil
// returns: result >= 0
func (b *Buffer) Len() int {
	return len(b.data)
}

func testReceiverConstraints() {
	// PASSING: Buffer created with address-of, known non-nil
	buf := &Buffer{}
	buf.Write([]byte("hello"))  // PASS: buf is &Buffer{}, non-nil
	buf.WriteString("world")    // PASS: buf is non-nil
	_ = buf.Read()              // PASS: buf is non-nil
	buf.Reset()                 // PASS: buf is non-nil

	// PASSING: Buffer created with new(), known non-nil
	buf2 := new(Buffer)
	buf2.Write([]byte("test")) // PASS: new() returns non-nil

	// PASSING: Inline address-of literal
	(&Buffer{}).Write([]byte("data")) // PASS: &Buffer{} is non-nil

	// WARNING: Nil receiver
	var nilBuf *Buffer
	nilBuf.Write([]byte("x")) // WARNING: cannot prove nilBuf != nil

	// WARNING: Unknown receiver
	unknownBuf := getBuffer()
	unknownBuf.Write([]byte("y")) // WARNING: cannot prove unknownBuf != nil
}

func getBuffer() *Buffer { return nil }

// =============================================================================
// BUILDER PATTERN WITH CHAINED METHOD CALLS
// =============================================================================

// QueryBuilder builds database queries with fluent interface.
type QueryBuilder struct {
	table   string
	columns []string
	where   string
	orderBy string
	limit   int
}

// NewQueryBuilder creates a new query builder.
// returns: qb != nil
func NewQueryBuilder() *QueryBuilder {
	return &QueryBuilder{limit: -1}
}

// Select sets the columns to select.
// requires: qb != nil
// requires: len(columns) > 0
// returns: result != nil
func (qb *QueryBuilder) Select(columns ...string) *QueryBuilder {
	qb.columns = columns
	return qb
}

// From sets the table to query.
// requires: qb != nil
// requires: table != ""
// returns: result != nil
func (qb *QueryBuilder) From(table string) *QueryBuilder {
	qb.table = table
	return qb
}

// Where sets the where clause.
// requires: qb != nil
// requires: condition != ""
// returns: result != nil
func (qb *QueryBuilder) Where(condition string) *QueryBuilder {
	qb.where = condition
	return qb
}

// OrderBy sets the order by clause.
// requires: qb != nil
// requires: column != ""
// returns: result != nil
func (qb *QueryBuilder) OrderBy(column string) *QueryBuilder {
	qb.orderBy = column
	return qb
}

// Limit sets the maximum number of rows.
// requires: qb != nil
// requires: n > 0
// returns: result != nil
func (qb *QueryBuilder) Limit(n int) *QueryBuilder {
	qb.limit = n
	return qb
}

// Build constructs the final query string.
// requires: qb != nil
// requires: qb.table != ""
// returns: result != ""
func (qb *QueryBuilder) Build() string {
	return "SELECT ... FROM " + qb.table
}

func testBuilderPattern() {
	// PASSING: Full chain with NewQueryBuilder
	query := NewQueryBuilder().
		Select("id", "name", "email"). // PASS: NewQueryBuilder returns non-nil
		From("users").                  // PASS: Select returns non-nil
		Where("active = true").         // PASS: From returns non-nil
		OrderBy("name").                // PASS: Where returns non-nil
		Limit(10).                      // PASS: OrderBy returns non-nil
		Build()                         // PASS: Limit returns non-nil
	_ = query

	// PASSING: Step by step with intermediate variables
	qb := NewQueryBuilder()
	qb = qb.Select("id", "name") // PASS: qb is non-nil from NewQueryBuilder
	qb = qb.From("products")     // PASS: Select returns non-nil
	qb = qb.Where("price > 0")   // PASS: From returns non-nil
	result := qb.Build()         // PASS: Where returns non-nil
	_ = result

	// VIOLATIONS: Constraint violations in chain
	NewQueryBuilder().
		Select().       // ERROR: len(columns) == 0
		From("").       // ERROR: table == ""
		Where("").      // ERROR: condition == ""
		Limit(0)        // ERROR: n == 0, violates n > 0

	// WARNING: Unknown builder
	unknownQB := getQueryBuilder()
	unknownQB.From("users") // WARNING: cannot prove qb != nil
}

func getQueryBuilder() *QueryBuilder { return nil }

// =============================================================================
// HTTP REQUEST BUILDER PATTERN
// =============================================================================

// Request represents an HTTP request builder.
type Request struct {
	method  string
	url     string
	headers map[string]string
	body    []byte
}

// NewRequest creates a new request builder.
// returns: r != nil
func NewRequest() *Request {
	return &Request{
		headers: make(map[string]string),
	}
}

// Method sets the HTTP method.
// requires: r != nil
// requires: method != ""
// returns: result != nil
func (r *Request) Method(method string) *Request {
	r.method = method
	return r
}

// URL sets the request URL.
// requires: r != nil
// requires: url != ""
// returns: result != nil
func (r *Request) URL(url string) *Request {
	r.url = url
	return r
}

// Header adds a header.
// requires: r != nil
// requires: key != ""
// returns: result != nil
func (r *Request) Header(key, value string) *Request {
	r.headers[key] = value
	return r
}

// Body sets the request body.
// requires: r != nil
// requires: body != nil
// returns: result != nil
func (r *Request) Body(body []byte) *Request {
	r.body = body
	return r
}

// Send sends the request (simulated).
// requires: r != nil
// requires: r.method != ""
// requires: r.url != ""
func (r *Request) Send() error {
	return nil
}

func testRequestBuilder() {
	// PASSING: Complete request chain
	err := NewRequest().
		Method("POST").
		URL("https://api.example.com/users").
		Header("Content-Type", "application/json").
		Body([]byte(`{"name": "Alice"}`)).
		Send()
	_ = err

	// PASSING: GET request (no body needed)
	NewRequest().
		Method("GET").
		URL("https://api.example.com/users").
		Send()

	// VIOLATIONS: Missing required fields
	NewRequest().
		Method("").  // ERROR: method == ""
		URL("")      // ERROR: url == ""
}

// =============================================================================
// INTERFACE CONSTRAINT CHECKING
// =============================================================================

// Writer defines a write interface.
type Writer interface {
	Write(data []byte) (int, error)
}

// Closer defines a close interface.
type Closer interface {
	Close() error
}

// WriteCloser combines Writer and Closer.
type WriteCloser interface {
	Writer
	Closer
}

// writeToWriter writes data to a writer.
// requires: w != nil
// requires: data != nil
func writeToWriter(w Writer, data []byte) error {
	_, err := w.Write(data)
	return err
}

// closeCloser closes a closer.
// requires: c != nil
func closeCloser(c Closer) error {
	return c.Close()
}

// writeAndClose writes data and closes.
// requires: wc != nil
// requires: data != nil
func writeAndClose(wc WriteCloser, data []byte) error {
	if _, err := wc.Write(data); err != nil {
		return err
	}
	return wc.Close()
}

// FileWriter implements WriteCloser.
type FileWriter struct {
	path string
}

// Write writes data to file.
func (f *FileWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

// Close closes the file.
func (f *FileWriter) Close() error {
	return nil
}

func testInterfaceConstraints() {
	// PASSING: Concrete type assigned to interface
	fw := &FileWriter{path: "/tmp/test.txt"}
	writeToWriter(fw, []byte("hello")) // PASS: fw is &FileWriter{}, non-nil
	closeCloser(fw)                     // PASS: fw is non-nil
	writeAndClose(fw, []byte("world")) // PASS: fw is non-nil

	// PASSING: Interface variable with known non-nil value
	var w Writer = &FileWriter{path: "/tmp/out.txt"}
	writeToWriter(w, []byte("data")) // PASS: w assigned from &FileWriter{}

	// WARNING: Interface variable with unknown value
	unknownWriter := getWriter()
	writeToWriter(unknownWriter, []byte("x")) // WARNING: cannot prove w != nil

	// VIOLATION: Explicit nil interface
	writeToWriter(nil, []byte("y")) // ERROR: w == nil
	closeCloser(nil)                 // ERROR: c == nil
}

func getWriter() Writer { return nil }

// =============================================================================
// CHAINED METHODS WITH MIXED CONSTRAINTS
// =============================================================================

// Logger provides structured logging with builder pattern.
type Logger struct {
	level  string
	fields map[string]interface{}
}

// NewLogger creates a new logger.
// returns: l != nil
func NewLogger() *Logger {
	return &Logger{
		level:  "info",
		fields: make(map[string]interface{}),
	}
}

// WithLevel sets the log level.
// requires: l != nil
// requires: level == "debug" || level == "info" || level == "warn" || level == "error"
// returns: result != nil
func (l *Logger) WithLevel(level string) *Logger {
	l.level = level
	return l
}

// WithField adds a field.
// requires: l != nil
// requires: key != ""
// returns: result != nil
func (l *Logger) WithField(key string, value interface{}) *Logger {
	l.fields[key] = value
	return l
}

// Log logs a message.
// requires: l != nil
// requires: msg != ""
func (l *Logger) Log(msg string) {
	// logging implementation
}

func testLoggerChain() {
	// PASSING: Full logger chain
	NewLogger().
		WithLevel("debug").
		WithField("user_id", 123).
		WithField("action", "login").
		Log("User logged in")

	// VIOLATIONS: Invalid level and empty message
	NewLogger().
		WithLevel("invalid"). // ERROR: level not in valid set
		Log("")               // ERROR: msg == ""
}
