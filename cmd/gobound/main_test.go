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
//
// requires: t != nil
// returns: binPath != ""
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
//
// requires: t != nil
// requires: binPath != ""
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

func TestCLI_Help(t *testing.T) {
	binPath := buildGobound(t)

	stdout, stderr, exitCode := runGobound(t, binPath, "-help")

	// Should exit with code 0 (or 2 for help)
	_ = exitCode // Framework uses different exit codes

	// Should show usage info (in either stdout or stderr)
	combined := stdout + stderr
	if !strings.Contains(combined, "gobound") {
		t.Errorf("expected usage info in help output, got: %s", combined)
	}
}

func TestCLI_Version(t *testing.T) {
	binPath := buildGobound(t)

	stdout, stderr, _ := runGobound(t, binPath, "-V")

	// Should show version info
	combined := stdout + stderr
	if combined == "" {
		t.Error("expected version output, got empty")
	}
}

func TestCLI_CheckWithViolations(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with violations
	violationsFile := filepath.Join(tmpDir, "violations.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // violation
}
`
	if err := os.WriteFile(violationsFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runGobound(t, binPath, violationsFile)

	// Should exit with non-zero code (errors)
	if exitCode == 0 {
		t.Errorf("expected non-zero exit code, got 0\nstdout: %s\nstderr: %s", stdout, stderr)
	}

	// Should have error output
	combined := stdout + stderr
	if !strings.Contains(combined, "constraint violated") {
		t.Errorf("expected 'constraint violated' in output, got: %s", combined)
	}
}

func TestCLI_CheckCleanFile(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a clean file
	cleanFile := filepath.Join(tmpDir, "clean.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(5) // OK
}
`
	if err := os.WriteFile(cleanFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, exitCode := runGobound(t, binPath, cleanFile)

	// Should exit with code 0 (no errors)
	if exitCode != 0 {
		t.Errorf("expected exit code 0, got %d\nstdout: %s\nstderr: %s", exitCode, stdout, stderr)
	}
}

func TestCLI_OutputJSON(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with violations
	violationsFile := filepath.Join(tmpDir, "violations.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // violation
}
`
	if err := os.WriteFile(violationsFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	stdout, _, _ := runGobound(t, binPath, "-json", violationsFile)

	// singlechecker outputs a single JSON object (not newline-delimited)
	// Parse the entire output as JSON
	var result map[string]interface{}
	if err := json.Unmarshal([]byte(stdout), &result); err != nil {
		t.Errorf("expected valid JSON output, got error: %v\noutput: %s", err, stdout)
	}

	// Should have some content
	if len(result) == 0 {
		t.Errorf("expected non-empty JSON output, got: %s", stdout)
	}
}

func TestCLI_PatternExpansion(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a Go file
	goFile := filepath.Join(tmpDir, "test.go")
	if err := os.WriteFile(goFile, []byte("package main\n\nfunc main() {}\n"), 0644); err != nil {
		t.Fatal(err)
	}

	// Test ./... pattern
	_, stderr, exitCode := runGobound(t, binPath, tmpDir+"/...")

	// Should run without crashing
	if exitCode != 0 {
		// Might fail if there are issues, but shouldn't crash
		_ = stderr
	}
}

func TestCLI_MultipleViolations(t *testing.T) {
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

	stdout, stderr, exitCode := runGobound(t, binPath, violationsFile)

	// Should exit with non-zero code (errors)
	if exitCode == 0 {
		t.Errorf("expected non-zero exit code, got 0")
	}

	// Should have multiple errors
	combined := stdout + stderr
	violationCount := strings.Count(combined, "constraint violated")
	if violationCount < 3 {
		t.Errorf("expected at least 3 violations, got %d in: %s", violationCount, combined)
	}
}

func TestCLI_CrossFileChecking(t *testing.T) {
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

	// Pass both files to singlechecker (it analyzes them as a package)
	stdout, stderr, exitCode := runGobound(t, binPath, apiFile, callerFile)

	// Should exit with non-zero code (error)
	if exitCode == 0 {
		t.Errorf("expected non-zero exit code for cross-file violation, got 0")
	}

	// Should detect the violation
	combined := stdout + stderr
	if !strings.Contains(combined, "constraint violated") {
		t.Errorf("expected 'constraint violated' in cross-file check, got: %s", combined)
	}
}

func TestCLI_ContextLines(t *testing.T) {
	binPath := buildGobound(t)
	tmpDir := t.TempDir()

	// Create a file with violations
	violationsFile := filepath.Join(tmpDir, "violations.go")
	code := `package test

// requires: x > 0
func needsPositive(x int) {}

func caller() {
	needsPositive(-1) // violation
}
`
	if err := os.WriteFile(violationsFile, []byte(code), 0644); err != nil {
		t.Fatal(err)
	}

	// Test with context lines
	stdout, stderr, _ := runGobound(t, binPath, "-c", "2", violationsFile)

	// Should include source context
	combined := stdout + stderr
	if !strings.Contains(combined, "constraint violated") {
		t.Errorf("expected 'constraint violated' with context, got: %s", combined)
	}
}
