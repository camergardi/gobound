// Command gobound verifies constraint annotations in Go code.
//
// gobound is a static analysis tool that checks constraint annotations
// (requires/returns/assumes) on function boundaries.
//
// Usage:
//
//	gobound [flags] [packages]
//
// Flags:
//
//	-json    Output diagnostics in JSON format
//	-c int   Display offending line with context lines
//	-fix     Apply suggested fixes (if any)
//
// Examples:
//
//	gobound ./...                  Check all packages recursively
//	gobound ./pkg/...              Check specific package
//	gobound -json ./...            JSON output for CI integration
//	go vet -vettool=$(which gobound) ./...   Use with go vet
package main

import (
	"github.com/gobound/gobound/pkg/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
