// Package parser extracts constraint annotations from Go source files.
package parser

import (
	"go/ast"
	"go/parser"
	"go/token"

	"github.com/gobound/gobound/pkg/types"
)

// Parse extracts constraints from a Go source file.
// Returns ConstraintSet and any parse errors.
//
// requires: src != nil
// returns: cs != nil (when err == nil)
func Parse(filename string, src []byte) (*types.ConstraintSet, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	cs := &types.ConstraintSet{
		File:    filename,
		Package: file.Name.Name,
	}

	// Extract constraints from all function declarations
	ast.Inspect(file, func(n ast.Node) bool {
		if fn, ok := n.(*ast.FuncDecl); ok {
			// Extract requires and returns from function doc comments
			funcConstraints := extractFunctionConstraints(fn, fset, filename)
			cs.Constraints = append(cs.Constraints, funcConstraints...)

			// Extract assumes from inside the function body
			bodyConstraints := extractBodyConstraints(fn, file, fset, filename)
			cs.Constraints = append(cs.Constraints, bodyConstraints...)
		}
		return true
	})

	return cs, nil
}
