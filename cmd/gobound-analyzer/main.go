// Command gobound-analyzer is the go/analysis-based version of gobound.
// This is a transitional binary while we migrate from the custom CLI.
package main

import (
	"github.com/gobound/gobound/pkg/analyzer"
	"golang.org/x/tools/go/analysis/singlechecker"
)

func main() {
	singlechecker.Main(analyzer.Analyzer)
}
