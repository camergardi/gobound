package parser

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
)

// FileDirectives holds gobound directives parsed from a file.
type FileDirectives struct {
	WarnLevel string // Override warn-level for this file (empty if not set)
}

// IgnoreDirective represents a gobound:ignore directive.
type IgnoreDirective struct {
	Line  int    // Line number where the ignore directive appears
	Kind  string // "all", "uncertain", or empty (same as "uncertain")
	File  string // Source file
}

// IgnoreMap holds ignore directives indexed by file and line.
type IgnoreMap struct {
	// byFile maps filename -> line -> IgnoreDirective
	byFile map[string]map[int]IgnoreDirective
}

// NewIgnoreMap creates a new IgnoreMap.
func NewIgnoreMap() *IgnoreMap {
	return &IgnoreMap{
		byFile: make(map[string]map[int]IgnoreDirective),
	}
}

// Add adds an ignore directive.
func (m *IgnoreMap) Add(dir IgnoreDirective) {
	if m.byFile[dir.File] == nil {
		m.byFile[dir.File] = make(map[int]IgnoreDirective)
	}
	m.byFile[dir.File][dir.Line] = dir
}

// GetIgnoreForLine checks if there's an ignore directive for a specific line.
// It checks the line itself and the line immediately before (for inline ignores).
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
func (m *IgnoreMap) ShouldIgnore(file string, line int, level string) bool {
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

// ParseIgnoreDirectives extracts all gobound:ignore directives from a file.
func ParseIgnoreDirectives(filename string, src []byte) ([]IgnoreDirective, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var directives []IgnoreDirective

	// Scan all comments for ignore directives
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

			// Parse the ignore kind (strip any trailing comment after " - ")
			kindStr := strings.TrimPrefix(text, "gobound:ignore")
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
