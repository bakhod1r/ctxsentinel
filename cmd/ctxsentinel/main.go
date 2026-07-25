// Command ctxsentinel runs the ctxsentinel context.Context analyzers over the
// packages named on the command line.
//
// Usage:
//
//	ctxsentinel ./...
//	ctxsentinel -contexttodo ./...   # run a single rule
//	ctxsentinel -version             # print the build version
package main

import (
	"fmt"
	"os"
	"runtime/debug"

	"golang.org/x/tools/go/analysis/multichecker"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/all"
)

// Build information, filled in by the release build. In a build produced by
// "go install" these stay empty and the version is read from the module's own
// build info instead.
var (
	version = ""
	commit  = ""
	date    = ""
)

func main() {
	// The version request is handled before multichecker sees the arguments:
	// its flag set only knows the analyzer flags and would reject -version.
	if isVersionRequest(os.Args[1:]) {
		fmt.Println(versionString())
		return
	}
	multichecker.Main(all.Analyzers...)
}

// isVersionRequest reports whether args ask for the version rather than a run.
func isVersionRequest(args []string) bool {
	if len(args) != 1 {
		return false
	}
	switch args[0] {
	case "version", "-version", "--version":
		return true
	}
	return false
}

// versionString describes the build: the version stamped in at release time,
// or the module version recorded by the go command.
func versionString() string {
	v := version
	if v == "" {
		v = moduleVersion()
	}
	s := "ctxsentinel " + v
	if commit != "" {
		s += " (" + commit
		if date != "" {
			s += ", " + date
		}
		s += ")"
	}
	return s
}

// readBuildInfo is a variable so tests can exercise a build that carries no
// version information.
var readBuildInfo = debug.ReadBuildInfo

// moduleVersion returns the version the binary was built from, or "devel" when
// the build carries no version information.
func moduleVersion() string {
	info, ok := readBuildInfo()
	if !ok || info.Main.Version == "" {
		return "devel"
	}
	return info.Main.Version
}
