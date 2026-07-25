package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"testing"
)

// TestMain lets the test binary stand in for the command: re-executing itself
// with ctxsentinelRunMain set runs main, so the real entry point — flag
// parsing, analyzer registration, exit codes — is covered.
func TestMain(m *testing.M) {
	if os.Getenv("ctxsentinelRunMain") == "1" {
		main()
		return
	}
	os.Exit(m.Run())
}

// runMain re-executes the test binary as the ctxsentinel command and returns
// its combined output and exit code.
func runMain(t *testing.T, dir string, args ...string) (string, int) {
	t.Helper()
	cmd := exec.Command(os.Args[0], args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "ctxsentinelRunMain=1")
	out, err := cmd.CombinedOutput()

	code := 0
	var exitErr *exec.ExitError
	if err != nil {
		if !asExitError(err, &exitErr) {
			t.Fatalf("running command: %v\n%s", err, out)
		}
		code = exitErr.ExitCode()
	}
	return string(out), code
}

// asExitError reports whether err is an *exec.ExitError, storing it in target.
func asExitError(err error, target **exec.ExitError) bool {
	exitErr, ok := err.(*exec.ExitError)
	if ok {
		*target = exitErr
	}
	return ok
}

// writeModule creates a throwaway module holding a single file with the given
// source, and returns its directory.
func writeModule(t *testing.T, source string) string {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/sample\n\ngo 1.26\n",
		"a.go":   source,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestReportsDiagnostics(t *testing.T) {
	dir := writeModule(t, `package sample

import "context"

func Handle(ctx context.Context) context.Context {
	return context.WithValue(ctx, "password", "hunter2")
}
`)

	out, code := runMain(t, dir, "./...")
	if code == 0 {
		t.Errorf("exit code = 0, want non-zero when a diagnostic is reported\n%s", out)
	}
	if !strings.Contains(out, "sensitive value stored in context") {
		t.Errorf("output does not mention the sensitivecontextvalue diagnostic:\n%s", out)
	}
}

func TestVersionRequest(t *testing.T) {
	for _, arg := range []string{"version", "-version", "--version"} {
		out, code := runMain(t, t.TempDir(), arg)
		if code != 0 {
			t.Errorf("%s: exit code = %d, want 0\n%s", arg, code, out)
		}
		if !strings.HasPrefix(out, "ctxsentinel ") {
			t.Errorf("%s: output = %q, want it to start with the program name", arg, out)
		}
	}
}

func TestIsVersionRequest(t *testing.T) {
	// A version request stands alone; the same word alongside packages is a
	// package pattern.
	if isVersionRequest([]string{"version", "./..."}) {
		t.Error("isVersionRequest with extra arguments = true, want false")
	}
	if isVersionRequest([]string{"./..."}) {
		t.Error("isVersionRequest(./...) = true, want false")
	}
}

func TestVersionString(t *testing.T) {
	// A release build stamps all three values in.
	version, commit, date = "v1.2.3", "abc1234", "2026-07-25"
	t.Cleanup(func() { version, commit, date = "", "", "" })
	if got, want := versionString(), "ctxsentinel v1.2.3 (abc1234, 2026-07-25)"; got != want {
		t.Errorf("versionString() = %q, want %q", got, want)
	}

	// A build without a date still names the commit.
	date = ""
	if got, want := versionString(), "ctxsentinel v1.2.3 (abc1234)"; got != want {
		t.Errorf("versionString() = %q, want %q", got, want)
	}

	// Without stamped values the module's own version is used.
	version, commit = "", ""
	if got := versionString(); got != "ctxsentinel "+moduleVersion() {
		t.Errorf("versionString() = %q, want the module version", got)
	}
}

func TestCleanPackageExitsZero(t *testing.T) {
	dir := writeModule(t, `package sample

import "context"

type ctxKey struct{}

func Handle(ctx context.Context) context.Context {
	return context.WithValue(ctx, ctxKey{}, 1)
}
`)

	out, code := runMain(t, dir, "./...")
	if code != 0 {
		t.Errorf("exit code = %d, want 0 for a clean package\n%s", code, out)
	}
}

func TestSingleRuleFlag(t *testing.T) {
	dir := writeModule(t, `package sample

import "context"

func Handle(ctx context.Context) context.Context {
	return context.WithValue(ctx, "token", context.TODO())
}
`)

	// Selecting one rule must silence the others.
	out, _ := runMain(t, dir, "-contexttodo", "./...")
	if !strings.Contains(out, "context.TODO()") {
		t.Errorf("output does not mention the contexttodo diagnostic:\n%s", out)
	}
	if strings.Contains(out, "sensitive value") {
		t.Errorf("output includes a rule that was not selected:\n%s", out)
	}
}

func TestModuleVersionWithoutBuildInfo(t *testing.T) {
	original := readBuildInfo
	readBuildInfo = func() (*debug.BuildInfo, bool) { return nil, false }
	t.Cleanup(func() { readBuildInfo = original })

	if got := moduleVersion(); got != "devel" {
		t.Errorf("moduleVersion() = %q, want \"devel\"", got)
	}
}
