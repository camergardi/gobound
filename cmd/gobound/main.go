// Package main provides the CLI entrypoint for gobound.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: gobound check [flags] <files>")
		os.Exit(0)
	}
	fmt.Println("gobound - constraint annotations for Go")
}
