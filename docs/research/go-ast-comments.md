# Research: go/ast Comment Association

**Date:** 2026-01-14
**Task:** 1.2.1
**Agent:** A

## Overview

This document researches how Go's `go/ast` package associates comments with AST declarations, specifically for extracting constraint annotations from Go source code.

## Research Questions and Answers

### 1. How does `go/parser.ParseFile` return comments?

When using `parser.ParseFile` with the `parser.ParseComments` mode flag, the function returns an `*ast.File` that contains:

- `Comments`: A slice of all comment groups (`[]*ast.CommentGroup`) in the file, in source order
- `Doc`: Package documentation (the comment immediately preceding the package keyword)

```go
import (
    "go/parser"
    "go/token"
)

fset := token.NewFileSet()
file, err := parser.ParseFile(fset, "example.go", src, parser.ParseComments)
if err != nil {
    return err
}

// All comments in the file
for _, cg := range file.Comments {
    for _, c := range cg.List {
        fmt.Println(c.Text) // "// comment text" or "/* comment text */"
    }
}
```

### 2. What is a `*ast.CommentGroup` and how does it relate to declarations?

An `ast.CommentGroup` represents a sequence of comments with no blank lines between them:

```go
type CommentGroup struct {
    List []*Comment // List of comments; len(List) > 0
}
```

Key methods:
- `Text() string` - Returns the text of all comments, stripped of markers (`//`, `/*`, `*/`)

Declarations (`*ast.FuncDecl`, `*ast.GenDecl`, etc.) have a `Doc` field of type `*ast.CommentGroup` that contains the documentation comment directly associated with that declaration:

```go
type FuncDecl struct {
    Doc  *CommentGroup // associated documentation; or nil
    Recv *FieldList    // receiver (methods); or nil (functions)
    Name *Ident        // function/method name
    Type *FuncType     // function signature: parameters, results, and position of "func" keyword
    Body *BlockStmt    // function body; or nil for external (non-Go) function
}
```

### 3. How do you get the comment immediately preceding a `*ast.FuncDecl`?

The comment immediately preceding a function declaration is stored in the `Doc` field of `*ast.FuncDecl`. This is automatically populated by the parser when using `parser.ParseComments`.

```go
package main

import (
    "go/ast"
    "go/parser"
    "go/token"
    "fmt"
)

func main() {
    src := `package example

// requires: x > 0
// requires: name != ""
func process(x int, name string) int {
    return 0
}
`
    fset := token.NewFileSet()
    file, _ := parser.ParseFile(fset, "example.go", src, parser.ParseComments)

    ast.Inspect(file, func(n ast.Node) bool {
        if fn, ok := n.(*ast.FuncDecl); ok {
            if fn.Doc != nil {
                fmt.Println("Function:", fn.Name.Name)
                for _, comment := range fn.Doc.List {
                    fmt.Println("  Doc comment:", comment.Text)
                }
            }
        }
        return true
    })
}
```

Output:
```
Function: process
  Doc comment: // requires: x > 0
  Doc comment: // requires: name != ""
```

**Important:** The `Doc` field only contains comments that are immediately adjacent to the declaration (no blank lines between). A blank line separates the comment from being associated with the declaration.

### 4. How do you get comments inside a function body?

Comments inside a function body are NOT attached to any specific declaration via `Doc`. They appear in the `file.Comments` slice and must be located by position.

To find comments inside a function body:

1. Get the function's body position range (`fn.Body.Pos()` to `fn.Body.End()`)
2. Search through `file.Comments` to find comments within that range
3. For `// assumes:` comments, associate them with the next statement

```go
package main

import (
    "go/ast"
    "go/parser"
    "go/token"
    "fmt"
)

func main() {
    src := `package example

func process(x int) {
    // assumes: x > 0
    y := x + 1
    // regular comment
    return y
}
`
    fset := token.NewFileSet()
    file, _ := parser.ParseFile(fset, "example.go", src, parser.ParseComments)

    ast.Inspect(file, func(n ast.Node) bool {
        if fn, ok := n.(*ast.FuncDecl); ok && fn.Body != nil {
            bodyStart := fn.Body.Pos()
            bodyEnd := fn.Body.End()

            fmt.Println("Function:", fn.Name.Name)
            fmt.Println("Body range:", fset.Position(bodyStart), "to", fset.Position(bodyEnd))

            for _, cg := range file.Comments {
                // Check if comment is inside the function body
                if cg.Pos() > bodyStart && cg.End() < bodyEnd {
                    for _, c := range cg.List {
                        fmt.Println("  Body comment:", c.Text, "at line", fset.Position(c.Pos()).Line)
                    }
                }
            }
        }
        return true
    })
}
```

### 5. What parse mode flags are needed?

The essential flag is `parser.ParseComments`:

```go
const (
    PackageClauseOnly Mode = 1 << iota // stop parsing after package clause
    ImportsOnly                        // stop parsing after import declarations
    ParseComments                      // parse comments and add them to AST
    Trace                              // print a trace of parsed productions
    DeclarationErrors                  // report declaration errors
    SpuriousErrors                     // report all errors (not just first 10)
    AllErrors = SpuriousErrors         // report all errors
)
```

For gobound, we need:

```go
file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
```

## Code Examples for gobound

### Parsing a file with comments

```go
func parseFile(filename string, src []byte) (*ast.File, *token.FileSet, error) {
    fset := token.NewFileSet()
    file, err := parser.ParseFile(fset, filename, src, parser.ParseComments)
    return file, fset, err
}
```

### Finding comments before a function

```go
func extractFunctionConstraints(fn *ast.FuncDecl, fset *token.FileSet) []Constraint {
    var constraints []Constraint

    if fn.Doc == nil {
        return constraints
    }

    for _, comment := range fn.Doc.List {
        text := comment.Text
        // Strip "// " prefix
        if strings.HasPrefix(text, "// ") {
            text = text[3:]
        }

        // Check for constraint keywords
        if strings.HasPrefix(text, "requires:") {
            expr := strings.TrimSpace(text[9:])
            pos := fset.Position(comment.Pos())
            constraints = append(constraints, Constraint{
                Raw:  expr,
                Kind: "requires",
                Line: pos.Line,
                Column: pos.Column,
            })
        } else if strings.HasPrefix(text, "returns:") {
            expr := strings.TrimSpace(text[8:])
            pos := fset.Position(comment.Pos())
            constraints = append(constraints, Constraint{
                Raw:  expr,
                Kind: "returns",
                Line: pos.Line,
                Column: pos.Column,
            })
        }
    }

    return constraints
}
```

### Finding comments inside a function body

```go
func extractBodyConstraints(fn *ast.FuncDecl, file *ast.File, fset *token.FileSet) []Constraint {
    var constraints []Constraint

    if fn.Body == nil {
        return constraints
    }

    bodyStart := fn.Body.Pos()
    bodyEnd := fn.Body.End()

    for _, cg := range file.Comments {
        if cg.Pos() > bodyStart && cg.End() < bodyEnd {
            for _, comment := range cg.List {
                text := comment.Text
                if strings.HasPrefix(text, "// ") {
                    text = text[3:]
                }

                if strings.HasPrefix(text, "assumes:") {
                    expr := strings.TrimSpace(text[8:])
                    pos := fset.Position(comment.Pos())
                    constraints = append(constraints, Constraint{
                        Raw:  expr,
                        Kind: "assumes",
                        Line: pos.Line,
                        Column: pos.Column,
                    })
                }
            }
        }
    }

    return constraints
}
```

## Edge Cases Discovered

1. **Blank lines break association**: A blank line between a comment and a function declaration means the comment is NOT in `fn.Doc`. For example:
   ```go
   // This comment is NOT in fn.Doc due to blank line

   func foo() {}
   ```

2. **Multiple comment styles**: Both `//` and `/* */` comments can be used. The parser handles both:
   ```go
   /* requires: x > 0 */
   func foo(x int) {}
   ```

3. **Comment position tracking**: The `token.FileSet` is essential for getting line/column information. Always keep the `fset` around.

4. **Comments on same line as code**: Comments at the end of a line are NOT in `Doc`:
   ```go
   func foo() {} // This is NOT in fn.Doc
   ```

5. **Whitespace handling**: The constraint keyword should be followed by `:` with optional whitespace:
   ```go
   // requires: x > 0     // standard
   // requires:x > 0      // no space after colon (should work)
   //requires: x > 0      // no space after // (should work)
   ```

6. **Method receivers**: For methods, the `Doc` field works the same way:
   ```go
   // requires: s.count > 0
   func (s *Stack) Pop() {}
   ```

7. **Comments between declarations**: Comments between multiple function declarations belong to the following function:
   ```go
   func foo() {}

   // This belongs to bar, not foo
   func bar() {}
   ```

## Summary

For gobound's parser:

1. Use `parser.ParseFile` with `parser.ParseComments` flag
2. For `requires` and `returns`: Check `fn.Doc.List` for function declarations
3. For `assumes`: Search `file.Comments` for comments within function body bounds
4. Always use `token.FileSet.Position()` to get line/column information
5. Handle both `//` and `/* */` comment styles
6. Trim comment markers and whitespace before parsing constraint expressions
