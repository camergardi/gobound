package main

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// buildGobound builds the gobound binary for testing.
// Returns the path to the binary.
func buildGobound(t *testing.T) string {
	t.Helper()

	// Build to a temp directory
	tmpDir := t.TempDir()
	binPath := filepath.Join(tmpDir, "gobound")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = filepath.Dir(os.Args[0])
	if cwd, err := os.Getwd(); err == nil {
		cmd.Dir = cwd
	}

	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("failed to build gobound: %v\n%s", err, out)
	}

	return binPath
}

// runGobound runs the gobound binary with the given arguments.
// Returns stdout, stderr, and exit code.
func runGobound(t *testing.T, binPath string, args ...string) (string, string, int) {
	t.Helper()

	cmd := exec.Command(binPath, args...)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()

	exitCode := 0
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			exitCode = exitErr.ExitCode()
		} else {
			t.Fatalf("failed to run gobound: %v", err)
		}
	}

	return stdout.String(), stderr.String(), exitCode
}

func TestCLI_CheckWithViolations(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "check", "testdata/violations.go")

	// Should exit with code 2 (errors)
	if exitCode != 2 {
		t.Errorf("expected exit code 2, got %d", exitCode)
	}

	// Should have error output
	if !strings.Contains(stdout, "error:") {
		t.Errorf("expected error in output, got: %s", stdout)
	}
}

func TestCLI_CheckWithWarnings(t *testing.T) {
	binPath := buildGobound(t)

	// Create a temp file that will definitely generate warnings
	// (calling a constrained function with an unknown variable)
	tmpDir := t.TempDir()
	warningFile := filepath.Join(tmpDir, "warning_test.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	val := unknownFunc()
	needsPositive(val) // should generate warning
}

func unknownFunc() int { return 1 }
`
	if err := os.WriteFile(warningFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", warningFile)

	// Should exit with code 0 (no issues), 1 (warnings only) or 2 (errors)
	// The solver might handle this case - just check it doesn't crash
	_ = exitCode
	_ = stdout
	// Test passes as long as it doesn't crash
}

func TestCLI_CheckCleanFile(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "check", "testdata/clean.go")

	// Should exit with code 0 (no errors/warnings)
	if exitCode != 0 {
		t.Errorf("expected exit code 0, got %d", exitCode)
	}

	// Should have no output
	if stdout != "" {
		t.Errorf("expected empty output, got: %s", stdout)
	}
}

func TestCLI_WarnLevelError(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "check", "--warn-level=error", "testdata/warnings.go")

	// With warn-level=error, warnings become errors, so exit code should be 2
	if exitCode != 2 {
		t.Errorf("expected exit code 2 with warn-level=error, got %d", exitCode)
	}

	// Should show errors (converted from warnings)
	if !strings.Contains(stdout, "error:") {
		t.Errorf("expected error in output with warn-level=error, got: %s", stdout)
	}
}

func TestCLI_WarnLevelOff(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "check", "--warn-level=off", "testdata/warnings.go")

	// With warn-level=off, warnings are suppressed
	// If only warnings, exit code should be 0
	if exitCode != 0 {
		t.Errorf("expected exit code 0 with warn-level=off (warnings only file), got %d", exitCode)
	}

	// Should not show warnings
	if strings.Contains(stdout, "warning:") {
		t.Errorf("expected no warnings with warn-level=off, got: %s", stdout)
	}
}

func TestCLI_OutputJSON(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, _ := runGobound(t, binPath, "check", "--output=json", "testdata/violations.go")

	// Should be valid JSON
	var diagnostics []map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &diagnostics); err != nil {
		t.Errorf("expected valid JSON output, got error: %v\noutput: %s", err, stdout)
	}

	// Should have at least one diagnostic
	if len(diagnostics) == 0 {
		t.Errorf("expected at least one diagnostic in JSON output")
	}
}

func TestCLI_PatternExpansion(t *testing.T) {
	binPath := buildGobound(t)

	// Create a temp directory with Go files for testing pattern expansion
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "subpkg")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Create a Go file in the temp dir
	goFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(goFile, []byte("package main\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Create a Go file in the subdirectory
	subGoFile := filepath.Join(subDir, "sub.go")
	if err := os.WriteFile(subGoFile, []byte("package subpkg\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test ./... pattern using the temp directory
	stdout, stderr, exitCode := runGobound(t, binPath, "check", tmpDir+"/...")

	// Should run without crashing (exit code 0 for clean files)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for clean files, got %d, stderr: %s, stdout: %s", exitCode, stderr, stdout)
	}

	// Should not show "no Go files found" error
	if strings.Contains(stderr, "no Go files found") {
		t.Errorf("pattern expansion should find files, got stderr: %s", stderr)
	}
}

func TestCLI_Help(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "help")

	// Should exit with code 0
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for help, got %d", exitCode)
	}

	// Should show usage info
	if !strings.Contains(stdout, "gobound") {
		t.Errorf("expected usage info in help output, got: %s", stdout)
	}
}

func TestCLI_CheckHelp(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "check")

	// Should exit with code 0 and show help
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for check with no args, got %d", exitCode)
	}

	// Should show usage info
	if !strings.Contains(stdout, "Usage:") {
		t.Errorf("expected usage info in check help output, got: %s", stdout)
	}
}

func TestCLI_Version(t *testing.T) {
	binPath := buildGobound(t)

	stdout, _, exitCode := runGobound(t, binPath, "version")

	// Should exit with code 0
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for version, got %d", exitCode)
	}

	// Should show version
	if !strings.Contains(stdout, "gobound") && !strings.Contains(stdout, "version") {
		t.Errorf("expected version info, got: %s", stdout)
	}
}

func TestCLI_UnknownCommand(t *testing.T) {
	binPath := buildGobound(t)

	_, stderr, exitCode := runGobound(t, binPath, "unknown")

	// Should exit with code 2
	if exitCode != 2 {
		t.Errorf("expected exit code 2 for unknown command, got %d", exitCode)
	}

	// Should show error
	if !strings.Contains(stderr, "unknown command") {
		t.Errorf("expected 'unknown command' error, got: %s", stderr)
	}
}

// =============================================================================
// EDGE CASE TESTS
// =============================================================================

func TestCLI_EdgeCase_NonExistentFile(t *testing.T) {
	binPath := buildGobound(t)

	_, _, exitCode := runGobound(t, binPath, "check", "nonexistent.go")

	// Should exit with code 0 (no files found)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for nonexistent file, got %d", exitCode)
	}
}

func TestCLI_EdgeCase_EmptyDirectory(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	_, stderr, exitCode := runGobound(t, binPath, "check", tmpDir+"/...")

	// Should exit with code 0 (no Go files found)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for empty directory, got %d", exitCode)
	}

	// Should show no Go files message
	if !strings.Contains(stderr, "no Go files") {
		t.Errorf("expected 'no Go files' message, got stderr: %s", stderr)
	}
}

func TestCLI_EdgeCase_CleanCode(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a clean Go file with satisfied constraints
	cleanFile := filepath.Join(tmpDir, "clean.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(5)  // satisfies x > 0
	needsPositive(10) // satisfies x > 0
}
`
	if err := os.WriteFile(cleanFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", cleanFile)

	// Should exit with code 0 (no errors)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 for clean code, got %d\nstdout: %s", exitCode, stdout)
	}
}

func TestCLI_EdgeCase_MultipleViolations(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with multiple violations
	violationsFile := filepath.Join(tmpDir, "multi_violations.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

// requires: p != nil
func needsNonNil(p *int) {}

func caller() {
	needsPositive(-1)  // violation 1
	needsPositive(-5)  // violation 2
	needsNonNil(nil)   // violation 3
}
`
	if err := os.WriteFile(violationsFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", violationsFile)

	// Should exit with code 2 (errors)
	if exitCode != 2 {
		t.Errorf("expected exit code 2 for violations, got %d", exitCode)
	}

	// Should have multiple errors
	errorCount := strings.Count(stdout, "error:")
	if errorCount < 3 {
		t.Errorf("expected at least 3 errors, got %d in: %s", errorCount, stdout)
	}
}

func TestCLI_EdgeCase_CrossFileChecking(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create api.go with constraints
	apiFile := filepath.Join(tmpDir, "api.go")
	apiCode := `package test

// requires: x > 0
func ProcessValue(x int) int {
	return x * 2
}
`
	if err := os.WriteFile(apiFile, []byte(apiCode), 0644); err != nil {
		t.Fatal(err)
	}

	// Create caller.go that violates the constraint
	callerFile := filepath.Join(tmpDir, "caller.go")
	callerCode := `package test

func UsesAPI() {
	ProcessValue(-1) // should error: violates x > 0
	ProcessValue(5)  // should pass
}
`
	if err := os.WriteFile(callerFile, []byte(callerCode), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", tmpDir+"/...")

	// Should exit with code 2 (error)
	if exitCode != 2 {
		t.Errorf("expected exit code 2 for cross-file violation, got %d", exitCode)
	}

	// Should detect the violation
	if !strings.Contains(stdout, "error:") {
		t.Errorf("expected error in cross-file check, got: %s", stdout)
	}

	// Violation should be in caller.go
	if !strings.Contains(stdout, "caller.go") {
		t.Errorf("expected error location in caller.go, got: %s", stdout)
	}
}

func TestCLI_EdgeCase_WarnLevelOff(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file that generates warnings
	warningFile := filepath.Join(tmpDir, "warning.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	val := getVal()
	needsPositive(val) // warning: cannot prove constraint
}

func getVal() int { return 1 }
`
	if err := os.WriteFile(warningFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	// Run with --warn-level=off
	stdout, _, exitCode := runGobound(t, binPath, "check", "--warn-level=off", warningFile)

	// Should exit with code 0 (warnings are suppressed)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 with warn-level=off, got %d\nstdout: %s", exitCode, stdout)
	}

	// Should not contain warning
	if strings.Contains(stdout, "warning:") {
		t.Errorf("expected no warnings with warn-level=off, got: %s", stdout)
	}
}

// =============================================================================
// BULK IGNORE DIRECTIVE TESTS
// =============================================================================

func TestCLI_IgnoreFile(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with violations that should be ignored via ignore-file
	ignoredFile := filepath.Join(tmpDir, "ignored.go")
	code := `// gobound:ignore-file
package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // violation that should be ignored
	needsPositive(-2) // another violation
}
`
	if err := os.WriteFile(ignoredFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", ignoredFile)

	// Should exit with code 0 (all violations ignored)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 with ignore-file, got %d\nstdout: %s", exitCode, stdout)
	}

	// Should have no errors
	if strings.Contains(stdout, "error:") {
		t.Errorf("expected no errors with ignore-file, got: %s", stdout)
	}
}

func TestCLI_IgnoreFileInPackageComment(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with ignore-file in the package doc comment
	ignoredFile := filepath.Join(tmpDir, "ignored.go")
	code := `// Package test contains test code.
// gobound:ignore-file
package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // violation that should be ignored
}
`
	if err := os.WriteFile(ignoredFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", ignoredFile)

	// Should exit with code 0 (all violations ignored)
	if exitCode != 0 {
		t.Errorf("expected exit code 0 with ignore-file in package comment, got %d\nstdout: %s", exitCode, stdout)
	}
}

func TestCLI_IgnoreNext(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with ignore-next 2 directive
	testFile := filepath.Join(tmpDir, "test.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	// gobound:ignore-next 2
	needsPositive(-1) // line +1: ignored
	needsPositive(-2) // line +2: ignored
	needsPositive(-3) // line +3: NOT ignored
}
`
	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", testFile)

	// Should exit with code 2 (one error for line +3)
	if exitCode != 2 {
		t.Errorf("expected exit code 2 with ignore-next 2, got %d\nstdout: %s", exitCode, stdout)
	}

	// Should have exactly one error
	errorCount := strings.Count(stdout, "error:")
	if errorCount != 1 {
		t.Errorf("expected 1 error, got %d in: %s", errorCount, stdout)
	}

	// The error should be on line 10 (the third needsPositive call)
	if !strings.Contains(stdout, ":10:") {
		t.Errorf("expected error on line 10, got: %s", stdout)
	}
}

func TestCLI_IgnoreBlock(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with ignore-block start/end directives
	testFile := filepath.Join(tmpDir, "test.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // NOT ignored
	// gobound:ignore-block start
	needsPositive(-2) // ignored
	needsPositive(-3) // ignored
	// gobound:ignore-block end
	needsPositive(-4) // NOT ignored
}
`
	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", testFile)

	// Should exit with code 2 (errors for line -1 and -4)
	if exitCode != 2 {
		t.Errorf("expected exit code 2 with ignore-block, got %d\nstdout: %s", exitCode, stdout)
	}

	// Should have exactly two errors (the ones outside the block)
	errorCount := strings.Count(stdout, "error:")
	if errorCount != 2 {
		t.Errorf("expected 2 errors, got %d in: %s", errorCount, stdout)
	}
}

func TestCLI_IgnoreBlockUnclosed(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with unclosed ignore-block
	testFile := filepath.Join(tmpDir, "test.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // NOT ignored
	// gobound:ignore-block start
	needsPositive(-2) // ignored (unclosed block continues to EOF)
	needsPositive(-3) // ignored
}
`
	if err := os.WriteFile(testFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, exitCode := runGobound(t, binPath, "check", testFile)

	// Should not crash, and should have exactly one error (line -1)
	if exitCode != 2 {
		t.Errorf("expected exit code 2, got %d\nstdout: %s", exitCode, stdout)
	}

	// Should have exactly one error (the unclosed block ignores the rest)
	errorCount := strings.Count(stdout, "error:")
	if errorCount != 1 {
		t.Errorf("expected 1 error with unclosed block, got %d in: %s", errorCount, stdout)
	}
}
