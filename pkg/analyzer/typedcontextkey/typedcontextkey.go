// Package typedcontextkey defines an analyzer that requires context keys to
// have a declared type.
package typedcontextkey

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

const doc = `check that context.WithValue keys have a declared type

A key whose type is a built-in — string, int, or any other basic type —
collides silently with any other package that happens to use the same value,
and an anonymous struct type collides with every identical anonymous struct.
The convention is a type declared for the purpose, typically
"type ctxKey struct{}" or a defined string type, so that only the declaring
package can produce the key.

Keys whose static type is an interface are not reported: the concrete key is
unknown at the call site, so a diagnostic there would be a guess.`

var Analyzer = &analysis.Analyzer{
	Name:     "typedcontextkey",
	Doc:      doc,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{(*ast.CallExpr)(nil)}
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if !ctxutil.IsContextFuncCall(pass.TypesInfo, call, "WithValue") {
			return
		}
		key := call.Args[1]
		reason := untypedKeyReason(pass.TypesInfo.TypeOf(key))
		if reason == "" {
			return
		}
		pass.Reportf(key.Pos(), "context key %s has %s, declare a key type such as \"type ctxKey struct{}\"",
			ctxutil.Render(pass.Fset, key), reason)
	})

	return nil, nil
}

// untypedKeyReason describes why t is unfit to be a context key, or returns ""
// when t is a declared type and therefore fine.
func untypedKeyReason(t types.Type) string {
	switch typ := types.Unalias(t).(type) {
	case *types.Named:
		// A type declared for the purpose — the whole point of the rule.
		return ""
	case *types.Basic:
		return "built-in type " + typ.Name()
	case *types.Interface:
		// The concrete key is decided elsewhere.
		return ""
	default:
		return "an unnamed type"
	}
}
