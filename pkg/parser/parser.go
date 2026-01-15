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

	return ParseFile(fset, file)
}

// ParseFile extracts constraints from a pre-parsed AST file.
// Use this when you already have a parsed *ast.File.
//
// requires: fset != nil
// requires: file != nil
// returns: cs != nil
func ParseFile(fset *token.FileSet, file *ast.File) (*types.ConstraintSet, error) {
	filename := fset.Position(file.Pos()).Filename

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

// ParseFiles extracts constraints from multiple pre-parsed AST files.
// Use this when integrating with go/analysis framework.
//
// requires: fset != nil
// requires: len(files) > 0
// returns: result != nil
func ParseFiles(fset *token.FileSet, files []*ast.File) ([]*types.ConstraintSet, error) {
	result := make([]*types.ConstraintSet, 0, len(files))

	for _, file := range files {
		cs, err := ParseFile(fset, file)
		if err != nil {
			return nil, err
		}
		result = append(result, cs)
	}

	return result, nil
}
