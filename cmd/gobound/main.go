// Package main provides the CLI entrypoint for gobound.
package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(0)
	}

	cmd := os.Args[1]
	args := os.Args[2:]

	switch cmd {
	case "check":
		checkCmd := newCheckCmd()
		os.Exit(checkCmd.run(args))
	case "help", "-h", "--help":
		printUsage()
		os.Exit(0)
	case "version", "-v", "--version":
		fmt.Println("gobound version 0.1.0")
		os.Exit(0)
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func printUsage() {
	fmt.Println(`gobound - constraint annotations for Go

Usage: gobound <command> [arguments]

Commands:
  check    Check Go files for constraint violations
  help     Show this help message
  version  Show version information

Run 'gobound check --help' for more information on the check command.`)
}
