// Package all is the single registry of ctxsentinel analyzers. Both the
// command and the golangci-lint plugin import it, so registering a new rule is
// a one-line change here.
//
// Rules already covered by an established linter are deliberately absent:
// cancel functions that are never called belong to go vet's lostcancel, and
// root contexts replacing a parent to contextcheck. typedcontextkey overlaps
// staticcheck SA1029 on built-in key types and goes beyond it on anonymous
// ones.
package all

import (
	"golang.org/x/tools/go/analysis"

	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/contexttodo"
	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/httpnodeadline"
	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/sensitivecontextvalue"
	"github.com/bakhod1r/ctxsentinel/pkg/analyzer/typedcontextkey"
)

// Analyzers lists every rule ctxsentinel ships.
var Analyzers = []*analysis.Analyzer{
	contexttodo.Analyzer,
	typedcontextkey.Analyzer,
	sensitivecontextvalue.Analyzer,
	httpnodeadline.Analyzer,
}
