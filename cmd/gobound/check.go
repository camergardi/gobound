package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/gobound/gobound/pkg/config"
	"github.com/gobound/gobound/pkg/parser"
	"github.com/gobound/gobound/pkg/report"
	"github.com/gobound/gobound/pkg/solver"
	"github.com/gobound/gobound/pkg/types"
)

// checkCmd handles the 'gobound check' command.
type checkCmd struct {
	warnLevel string
	output    string
}

// newCheckCmd creates a new check command.
//
// returns: cmd != nil
func newCheckCmd() *checkCmd {
	return &checkCmd{
		warnLevel: "warn",
		output:    "text",
	}
}

// run executes the check command with the given arguments.
func (c *checkCmd) run(args []string) int {
	// Parse flags - use empty string as default to detect if flag was set
	var cliWarnLevel string
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	fs.StringVar(&cliWarnLevel, "warn-level", "", "Set warning level (error, warn, off)")
	fs.StringVar(&c.output, "output", "text", "Set output format (text, json)")

	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 2
	}

	// Get file patterns from remaining arguments
	patterns := fs.Args()
	if len(patterns) == 0 {
		c.printHelp()
		return 0
	}

	// Load config file
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "warning: error loading config: %v\n", err)
		cfg = config.DefaultConfig()
	}

	// Merge CLI flags (CLI takes precedence)
	cfg = cfg.Merge(cliWarnLevel)
	c.warnLevel = cfg.WarnLevel

	// Expand file patterns to actual file paths
	files, err := expandPatterns(patterns)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		return 2
	}

	if len(files) == 0 {
		fmt.Fprintln(os.Stderr, "no Go files found")
		return 0
	}

	// Parse all files and collect per-file directives
	var sets []*types.ConstraintSet
	fileWarnLevels := make(map[string]string) // file -> warn-level override
	ignoreMap := parser.NewIgnoreMap()        // ignore directives

	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error reading %s: %v\n", file, err)
			continue
		}

		// Check for per-file warn-level override
		if warnLevel := parser.GetFileWarnLevel(file, src); warnLevel != "" {
			fileWarnLevels[file] = warnLevel
		}

		// Parse ignore directives
		ignores, err := parser.ParseIgnoreDirectives(file, src)
		if err == nil {
			processIgnoreDirectives(file, ignores, ignoreMap)
		}

		cs, err := parser.Parse(file, src)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error parsing %s: %v\n", file, err)
			continue
		}

		sets = append(sets, cs)
	}

	// Check constraints
	diagnostics := solver.Check(sets)

	// Apply ignore directives
	diagnostics = c.applyIgnoreDirectives(diagnostics, ignoreMap)

	// Apply per-file warn-level overrides
	diagnostics = c.applyFileOverrides(diagnostics, fileWarnLevels)

	// Filter by global warn-level (for files without overrides)
	diagnostics = c.filterByWarnLevel(diagnostics)

	// Format output
	output := c.formatOutput(diagnostics)
	if output != "" {
		fmt.Println(output)
	}

	// Determine exit code
	return c.getExitCode(diagnostics)
}

// applyIgnoreDirectives filters out diagnostics that are suppressed by gobound:ignore directives.
// Checks both the constraint definition location and the call site for ignore directives.
//
// requires: ignoreMap != nil
func (c *checkCmd) applyIgnoreDirectives(diagnostics []types.Diagnostic, ignoreMap *parser.IgnoreMap) []types.Diagnostic {
	var result []types.Diagnostic

	for _, d := range diagnostics {
		// Check if this diagnostic should be ignored at the constraint definition
		constraintLine := d.Constraint.Line
		if constraintLine > 0 && ignoreMap.ShouldIgnore(d.Constraint.File, constraintLine, d.Level) {
			continue // Skip this diagnostic
		}

		// Also check if the call site has an ignore directive
		if d.Line > 0 && ignoreMap.ShouldIgnore(d.File, d.Line, d.Level) {
			continue // Skip this diagnostic
		}

		result = append(result, d)
	}

	return result
}

// applyFileOverrides applies per-file warn-level overrides to diagnostics.
func (c *checkCmd) applyFileOverrides(diagnostics []types.Diagnostic, fileWarnLevels map[string]string) []types.Diagnostic {
	var result []types.Diagnostic

	for _, d := range diagnostics {
		warnLevel, hasOverride := fileWarnLevels[d.File]
		if !hasOverride {
			// No override for this file, keep diagnostic as-is
			result = append(result, d)
			continue
		}

		// Apply the file's warn-level
		switch warnLevel {
		case "off":
			// Only keep errors
			if d.Level == "error" {
				result = append(result, d)
			}
		case "error":
			// Convert warnings to errors
			if d.Level == "warning" {
				d.Level = "error"
			}
			result = append(result, d)
		default:
			// "warn" - keep as-is
			result = append(result, d)
		}
	}

	return result
}

// filterByWarnLevel filters diagnostics based on the warn-level setting.
func (c *checkCmd) filterByWarnLevel(diagnostics []types.Diagnostic) []types.Diagnostic {
	switch c.warnLevel {
	case "off":
		// Only keep errors
		var filtered []types.Diagnostic
		for _, d := range diagnostics {
			if d.Level == "error" {
				filtered = append(filtered, d)
			}
		}
		return filtered
	case "error":
		// Convert warnings to errors
		for i := range diagnostics {
			if diagnostics[i].Level == "warning" {
				diagnostics[i].Level = "error"
			}
		}
		return diagnostics
	default:
		// "warn" - keep as-is
		return diagnostics
	}
}

// formatOutput formats the diagnostics for output.
func (c *checkCmd) formatOutput(diagnostics []types.Diagnostic) string {
	switch c.output {
	case "json":
		data, err := report.FormatJSON(diagnostics)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error formatting JSON: %v\n", err)
			return ""
		}
		return string(data)
	default:
		return report.FormatText(diagnostics)
	}
}

// getExitCode determines the exit code based on diagnostics.
// 0 = No errors or warnings
// 1 = Warnings only (no errors)
// 2 = Errors (with or without warnings)
func (c *checkCmd) getExitCode(diagnostics []types.Diagnostic) int {
	hasErrors := false
	hasWarnings := false

	for _, d := range diagnostics {
		if d.Level == "error" {
			hasErrors = true
		} else if d.Level == "warning" {
			hasWarnings = true
		}
	}

	if hasErrors {
		return 2
	}
	if hasWarnings {
		return 1
	}
	return 0
}

// printHelp prints help for the check command.
func (c *checkCmd) printHelp() {
	fmt.Println(`Usage: gobound check [flags] <files>

Check Go files for constraint violations.

Examples:
  gobound check ./...                     Check all Go files recursively
  gobound check ./pkg/...                 Check specific package
  gobound check file.go                   Check single file
  gobound check --warn-level=error ./...  Treat warnings as errors
  gobound check --warn-level=off ./...    Only show errors
  gobound check --output=json ./...       JSON output

Flags:
  --warn-level=<level>  Set warning level (error, warn, off)
                        error: treat warnings as errors
                        warn:  show both errors and warnings (default)
                        off:   only show errors
  --output=<format>     Set output format (text, json)
                        text: human-readable (default)
                        json: machine-readable

Exit codes:
  0  No errors or warnings
  1  Warnings only (no errors)
  2  Errors (with or without warnings)`)
}

// processIgnoreDirectives processes parsed ignore directives and updates the IgnoreMap.
// Handles file ignores, range ignores (ignore-next N), and block ignores.
//
// requires: file != ""
// requires: ignoreMap != nil
func processIgnoreDirectives(file string, directives []parser.IgnoreDirective, ignoreMap *parser.IgnoreMap) {
	// Track block starts for pairing with ends
	var blockStarts []int

	for _, d := range directives {
		switch d.Kind {
		case "file":
			// Mark entire file as ignored
			ignoreMap.AddFileIgnore(file)

		case "next":
			// ignore-next N: ignore lines [directive.Line+1, directive.Line+N]
			if d.N > 0 {
				ignoreMap.AddRangeIgnore(parser.RangeIgnore{
					File:      file,
					StartLine: d.Line + 1,
					EndLine:   d.Line + d.N,
				})
			}

		case "block-start":
			// Track the start line for later pairing
			blockStarts = append(blockStarts, d.Line)

		case "block-end":
			// Pair with the most recent unmatched block-start
			if len(blockStarts) > 0 {
				startLine := blockStarts[len(blockStarts)-1]
				blockStarts = blockStarts[:len(blockStarts)-1]
				ignoreMap.AddRangeIgnore(parser.RangeIgnore{
					File:      file,
					StartLine: startLine,
					EndLine:   d.Line,
				})
			}
			// If no matching start, ignore (graceful handling)

		default:
			// Standard line ignore (all, uncertain) - add to the map
			ignoreMap.Add(d)
		}
	}

	// Handle unclosed blocks gracefully: ignore to end of file (use a very large line number)
	// We don't crash, but we could log a warning if desired
	for _, startLine := range blockStarts {
		// Unclosed block: ignore from start to a very large line number
		// Using MaxInt would be overkill; 999999 should cover any reasonable file
		ignoreMap.AddRangeIgnore(parser.RangeIgnore{
			File:      file,
			StartLine: startLine,
			EndLine:   999999, // Effectively "end of file"
		})
	}
}
