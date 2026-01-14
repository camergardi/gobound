package parser

import (
	"go/ast"
	"go/token"
	"strings"

	"github.com/gobound/gobound/pkg/types"
)

// constraintKeywords maps keywords to their constraint kinds
var constraintKeywords = []struct {
	prefix string
	kind   string
}{
	{"requires:", "requires"},
	{"returns:", "returns"},
	{"assumes:", "assumes"},
}

// extractFunctionConstraints extracts requires and returns constraints from
// the documentation comments preceding a function declaration.
func extractFunctionConstraints(fn *ast.FuncDecl, fset *token.FileSet, filename string) []types.Constraint {
	var constraints []types.Constraint

	if fn.Doc == nil {
		return constraints
	}

	for _, comment := range fn.Doc.List {
		text := extractCommentText(comment.Text)
		pos := fset.Position(comment.Pos())

		// Check for constraint keywords
		for _, kw := range constraintKeywords {
			// Only allow requires and returns in function doc (not assumes)
			if kw.kind == "assumes" {
				continue
			}

			if strings.HasPrefix(text, kw.prefix) {
				raw := strings.TrimSpace(text[len(kw.prefix):])
				if raw != "" {
					c := types.Constraint{
						Raw:    raw,
						Kind:   kw.kind,
						File:   filename,
						Line:   pos.Line,
						Column: pos.Column,
					}
					// Parse the expression to fill Variable, Operator, Value
					// Ignore parse errors here - they'll be caught later
					_ = ApplyParsedExpression(&c)
					constraints = append(constraints, c)
				}
				break
			}
		}
	}

	return constraints
}

// extractBodyConstraints extracts assumes constraints from inside a function body.
func extractBodyConstraints(fn *ast.FuncDecl, file *ast.File, fset *token.FileSet, filename string) []types.Constraint {
	var constraints []types.Constraint

	if fn.Body == nil {
		return constraints
	}

	bodyStart := fn.Body.Pos()
	bodyEnd := fn.Body.End()

	// Search through all comments in the file for those inside the function body
	for _, cg := range file.Comments {
		// Check if this comment group is inside the function body
		if cg.Pos() > bodyStart && cg.End() < bodyEnd {
			for _, comment := range cg.List {
				text := extractCommentText(comment.Text)
				pos := fset.Position(comment.Pos())

				// Only look for assumes inside function bodies
				if strings.HasPrefix(text, "assumes:") {
					raw := strings.TrimSpace(text[len("assumes:"):])
					if raw != "" {
						c := types.Constraint{
							Raw:    raw,
							Kind:   "assumes",
							File:   filename,
							Line:   pos.Line,
							Column: pos.Column,
						}
						// Parse the expression to fill Variable, Operator, Value
						// Ignore parse errors here - they'll be caught later
						_ = ApplyParsedExpression(&c)
						constraints = append(constraints, c)
					}
				}
			}
		}
	}

	return constraints
}

// extractCommentText strips comment markers and leading/trailing whitespace.
// Handles both // and /* */ style comments.
func extractCommentText(text string) string {
	// Handle line comments: "// text" or "//text"
	if strings.HasPrefix(text, "//") {
		text = text[2:]
		// Trim leading space if present
		if len(text) > 0 && text[0] == ' ' {
			text = text[1:]
		}
		return text
	}

	// Handle block comments: "/* text */" or "/*text*/"
	if strings.HasPrefix(text, "/*") && strings.HasSuffix(text, "*/") {
		text = text[2 : len(text)-2]
		// Trim leading/trailing space
		text = strings.TrimSpace(text)
		return text
	}

	return text
}
