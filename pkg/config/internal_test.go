package config

import (
	"errors"
	"testing"
)

func TestLoadUnresolvablePath(t *testing.T) {
	// filepath.Abs fails when the process has no working directory to resolve
	// a relative path against.
	want := errors.New("no working directory")
	original := absPath
	absPath = func(string) (string, error) { return "", want }
	t.Cleanup(func() { absPath = original })

	if _, err := Load("relative/dir"); !errors.Is(err, want) {
		t.Fatalf("Load: err = %v, want %v", err, want)
	}
}
