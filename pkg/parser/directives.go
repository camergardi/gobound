package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strconv"
	"strings"
)

// FileDirectives holds gobound directives parsed from a file.
type FileDirectives struct {
	WarnLevel string // Override warn-level for this file (empty if not set)
}

// IgnoreDirective represents a gobound:ignore directive.
// Kind values:
//   - "all": ignore all diagnostics on the next line
//   - "uncertain": ignore uncertain/warning diagnostics on the next line
//   - "file": ignore all diagnostics in the entire file
//   - "next": ignore diagnostics on the next N lines
//   - "block-start": marks the start of an ignored block
//   - "block-end": marks the end of an ignored block
type IgnoreDirective struct {
	Line  int    // Line number where the ignore directive appears
	Kind  string // "all", "uncertain", "file", "next", "block-start", "block-end"
	File  string // Source file
	N     int    // For "next" kind: number of lines to ignore
}

// RangeIgnore represents a range of lines to ignore in a file.
// Used for ignore-next N and ignore-block start/end directives.
type RangeIgnore struct {
	File      string
	StartLine int
	EndLine   int
}

// IgnoreMap holds ignore directives indexed by file and line.
type IgnoreMap struct {
	// byFile maps filename -> line -> IgnoreDirective
	byFile map[string]map[int]IgnoreDirective
	// ignoredFiles tracks files that are entirely ignored via ignore-file
	ignoredFiles map[string]bool
	// rangeIgnores holds ranges of lines to ignore per file
	rangeIgnores map[string][]RangeIgnore
}

// NewIgnoreMap creates a new IgnoreMap.
//
// returns: m != nil
func NewIgnoreMap() *IgnoreMap {
	return &IgnoreMap{
		byFile:       make(map[string]map[int]IgnoreDirective),
		ignoredFiles: make(map[string]bool),
		rangeIgnores: make(map[string][]RangeIgnore),
	}
}

// Add adds an ignore directive.
//
// requires: m != nil
func (m *IgnoreMap) Add(dir IgnoreDirective) {
	if m.byFile[dir.File] == nil {
		m.byFile[dir.File] = make(map[int]IgnoreDirective)
	}
	m.byFile[dir.File][dir.Line] = dir
}

// AddFileIgnore marks a file as entirely ignored.
//
// requires: m != nil
// requires: file != ""
func (m *IgnoreMap) AddFileIgnore(file string) {
	m.ignoredFiles[file] = true
}

// AddRangeIgnore adds a range of lines to ignore in a file.
//
// requires: m != nil
// requires: r.File != ""
// requires: r.StartLine > 0
// requires: r.EndLine >= r.StartLine
func (m *IgnoreMap) AddRangeIgnore(r RangeIgnore) {
	m.rangeIgnores[r.File] = append(m.rangeIgnores[r.File], r)
}

// IsFileIgnored checks if an entire file should be ignored.
//
// requires: m != nil
func (m *IgnoreMap) IsFileIgnored(file string) bool {
	return m.ignoredFiles[file]
}

// IsLineInIgnoredRange checks if a line is within an ignored range.
//
// requires: m != nil
func (m *IgnoreMap) IsLineInIgnoredRange(file string, line int) bool {
	ranges, ok := m.rangeIgnores[file]
	if !ok {
		return false
	}
	for _, r := range ranges {
		if line >= r.StartLine && line <= r.EndLine {
			return true
		}
	}
	return false
}

// GetIgnoreForLine checks if there's an ignore directive for a specific line.
// It checks the line itself and the line immediately before (for inline ignores).
//
// requires: m != nil
func (m *IgnoreMap) GetIgnoreForLine(file string, line int) (IgnoreDirective, bool) {
	fileIgnores, ok := m.byFile[file]
	if !ok {
		return IgnoreDirective{}, false
	}

	// Check the previous line (ignore before the constraint)
	if dir, ok := fileIgnores[line-1]; ok {
		return dir, true
	}

	// Check the same line (inline ignore - less common)
	if dir, ok := fileIgnores[line]; ok {
		return dir, true
	}

	return IgnoreDirective{}, false
}

// ShouldIgnore checks if a diagnostic should be ignored based on the ignore directives.
// It checks in order: file ignore, range ignore, then per-line ignore.
//
// requires: m != nil
func (m *IgnoreMap) ShouldIgnore(file string, line int, level string) bool {
	// Check if entire file is ignored
	if m.IsFileIgnored(file) {
		return true
	}

	// Check if line is in an ignored range
	if m.IsLineInIgnoredRange(file, line) {
		return true
	}

	// Check per-line ignore directive
	dir, found := m.GetIgnoreForLine(file, line)
	if !found {
		return false
	}

	// "all" ignores everything
	if dir.Kind == "all" {
		return true
	}

	// Default or "uncertain" only ignores warnings
	if level == "warning" {
		return true
	}

	return false
}

// ParseDirectives extracts gobound directives from a Go source file.
// Directives must appear at the top of the file, before or in the package comment.
func ParseDirectives(filename string, src []byte) (*FileDirectives, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	directives := &FileDirectives{}

	// Check package comment (doc comment above package declaration)
	if file.Doc != nil {
		for _, comment := range file.Doc.List {
			parseDirectiveComment(comment.Text, directives)
		}
	}

	// Also check the first few comment groups in the file
	// (in case directive is before the package comment)
	for _, cg := range file.Comments {
		// Only check comments that are before the package declaration
		if cg.Pos() >= file.Package {
			break
		}
		for _, comment := range cg.List {
			parseDirectiveComment(comment.Text, directives)
		}
	}

	return directives, nil
}

// parseDirectiveComment parses a single comment line for gobound directives.
func parseDirectiveComment(text string, directives *FileDirectives) {
	// Remove leading slashes and whitespace
	text = strings.TrimPrefix(text, "//")
	text = strings.TrimSpace(text)

	// Check for gobound directive prefix
	if !strings.HasPrefix(text, "gobound:") {
		return
	}

	// Extract the directive
	directive := strings.TrimPrefix(text, "gobound:")
	directive = strings.TrimSpace(directive)

	// Parse known directives
	if strings.HasPrefix(directive, "warn-level") {
		value := strings.TrimPrefix(directive, "warn-level")
		value = strings.TrimSpace(value)
		if value == "error" || value == "warn" || value == "off" {
			directives.WarnLevel = value
		}
	}
}

// GetFileWarnLevel returns the warn-level override for a file, if any.
// Returns empty string if no override is set.
func GetFileWarnLevel(filename string, src []byte) string {
	directives, err := ParseDirectives(filename, src)
	if err != nil {
		return ""
	}
	return directives.WarnLevel
}

// GetAllFileDirectives parses directives from a file and returns them.
// This is a convenience function combining parsing and directive extraction.
func GetAllFileDirectives(file *ast.File, fset *token.FileSet) *FileDirectives {
	directives := &FileDirectives{}

	// Check package comment
	if file.Doc != nil {
		for _, comment := range file.Doc.List {
			parseDirectiveComment(comment.Text, directives)
		}
	}

	// Check early comments
	for _, cg := range file.Comments {
		if cg.Pos() >= file.Package {
			break
		}
		for _, comment := range cg.List {
			parseDirectiveComment(comment.Text, directives)
		}
	}

	return directives
}

// ignoreNextRegex matches "gobound:ignore-next N" and extracts N
var ignoreNextRegex = regexp.MustCompile(`^ignore-next\s+(\d+)`)

// ParseIgnoreDirectives extracts all gobound:ignore directives from a file.
// Supports the following directive types:
//   - gobound:ignore           - ignore diagnostics on the next line (warnings only)
//   - gobound:ignore all       - ignore all diagnostics on the next line
//   - gobound:ignore-file      - ignore all diagnostics in this file (must be at top)
//   - gobound:ignore-next N    - ignore diagnostics on the next N lines
//   - gobound:ignore-block start/end - ignore block delimiters
//
// requires: filename != ""
// requires: src != nil
func ParseIgnoreDirectives(filename string, src []byte) ([]IgnoreDirective, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var directives []IgnoreDirective

	// First pass: check for ignore-file in top-of-file comments
	// ignore-file must be at the top of the file (before package or in package comment)
	for _, cg := range file.Comments {
		// Only check comments before the package declaration
		if cg.Pos() >= file.Package {
			break
		}
		for _, comment := range cg.List {
			text := strings.TrimPrefix(comment.Text, "//")
			text = strings.TrimSpace(text)

			if text == "gobound:ignore-file" {
				pos := fset.Position(comment.Pos())
				directives = append(directives, IgnoreDirective{
					Line: pos.Line,
					File: filename,
					Kind: "file",
				})
			}
		}
	}

	// Also check package doc comment for ignore-file
	if file.Doc != nil {
		for _, comment := range file.Doc.List {
			text := strings.TrimPrefix(comment.Text, "//")
			text = strings.TrimSpace(text)

			if text == "gobound:ignore-file" {
				pos := fset.Position(comment.Pos())
				directives = append(directives, IgnoreDirective{
					Line: pos.Line,
					File: filename,
					Kind: "file",
				})
			}
		}
	}

	// Second pass: scan all comments for other ignore directives
	for _, cg := range file.Comments {
		for _, comment := range cg.List {
			text := strings.TrimPrefix(comment.Text, "//")
			text = strings.TrimSpace(text)

			if !strings.HasPrefix(text, "gobound:ignore") {
				continue
			}

			pos := fset.Position(comment.Pos())
			directive := IgnoreDirective{
				Line: pos.Line,
				File: filename,
			}

			// Extract the directive type after "gobound:"
			directiveStr := strings.TrimPrefix(text, "gobound:")
			directiveStr = strings.TrimSpace(directiveStr)

			// Check for ignore-file (already handled above, skip)
			if directiveStr == "ignore-file" {
				continue
			}

			// Check for ignore-next N
			if strings.HasPrefix(directiveStr, "ignore-next") {
				matches := ignoreNextRegex.FindStringSubmatch(directiveStr)
				if len(matches) >= 2 {
					n, err := strconv.Atoi(matches[1])
					if err == nil && n > 0 {
						directive.Kind = "next"
						directive.N = n
						directives = append(directives, directive)
					}
				}
				continue
			}

			// Check for ignore-block start/end
			if strings.HasPrefix(directiveStr, "ignore-block") {
				blockType := strings.TrimPrefix(directiveStr, "ignore-block")
				blockType = strings.TrimSpace(blockType)
				if strings.HasPrefix(blockType, "start") {
					directive.Kind = "block-start"
					directives = append(directives, directive)
				} else if strings.HasPrefix(blockType, "end") {
					directive.Kind = "block-end"
					directives = append(directives, directive)
				}
				continue
			}

			// Handle standard ignore directive
			kindStr := strings.TrimPrefix(directiveStr, "ignore")
			kindStr = strings.TrimSpace(kindStr)
			// Handle "gobound:ignore all - some comment" format
			if idx := strings.Index(kindStr, " -"); idx != -1 {
				kindStr = strings.TrimSpace(kindStr[:idx])
			}
			if kindStr == "all" {
				directive.Kind = "all"
			} else if kindStr == "uncertain" || kindStr == "" {
				directive.Kind = "uncertain"
			}

			directives = append(directives, directive)
		}
	}

	return directives, nil
}

// BuildIgnoreMap creates an IgnoreMap from parsed ignore directives.
// It processes the directives to compute ranges for ignore-next and ignore-block,
// and tracks file-level ignores.
//
// requires: len(directives) >= 0
// returns: m != nil
func BuildIgnoreMap(directives []IgnoreDirective) *IgnoreMap {
	m := NewIgnoreMap()

	// Track block starts by file for matching with ends
	blockStarts := make(map[string][]int) // file -> list of start line numbers (stack)

	for _, d := range directives {
		switch d.Kind {
		case "file":
			m.AddFileIgnore(d.File)

		case "next":
			// ignore-next N: ignore lines [d.Line+1, d.Line+N]
			if d.N > 0 {
				m.AddRangeIgnore(RangeIgnore{
					File:      d.File,
					StartLine: d.Line + 1,
					EndLine:   d.Line + d.N,
				})
			}

		case "block-start":
			// Push the start line onto the stack for this file
			blockStarts[d.File] = append(blockStarts[d.File], d.Line)

		case "block-end":
			// Pop the most recent start line and create a range
			if starts := blockStarts[d.File]; len(starts) > 0 {
				startLine := starts[len(starts)-1]
				blockStarts[d.File] = starts[:len(starts)-1]
				m.AddRangeIgnore(RangeIgnore{
					File:      d.File,
					StartLine: startLine,
					EndLine:   d.Line,
				})
			}
			// If no matching start, ignore the end directive (graceful handling)

		case "all", "uncertain", "":
			// Per-line ignore directives - add to the map
			m.Add(d)
		}
	}

	// Handle any unclosed blocks by ignoring to end of file (graceful handling)
	// In practice, we just leave them - the block-start is recorded but has no range

	return m
}

// ParseAndBuildIgnoreMap is a convenience function that parses ignore directives
// from source code and builds an IgnoreMap in one call.
//
// requires: filename != ""
// requires: src != nil
// returns: m != nil (even on parse error, returns empty map)
func ParseAndBuildIgnoreMap(filename string, src []byte) (*IgnoreMap, error) {
	directives, err := ParseIgnoreDirectives(filename, src)
	if err != nil {
		return NewIgnoreMap(), err
	}
	return BuildIgnoreMap(directives), nil
}
