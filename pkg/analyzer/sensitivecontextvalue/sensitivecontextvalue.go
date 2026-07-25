// Package sensitivecontextvalue defines an analyzer that reports credentials
// stored in a context.
package sensitivecontextvalue

import (
	"go/ast"
	"go/constant"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

const doc = `check for credentials stored in a context

Values in a context travel with every downstream call and commonly end up in
logs, traces and error reports. Passwords, tokens and secrets should be passed
explicitly to the code that needs them instead. Detection is a name heuristic
over the context key: see ctxutil.SensitiveKeyNames.`

var Analyzer = &analysis.Analyzer{
	Name:     "sensitivecontextvalue",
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
		name := keyName(pass, key)
		if name == "" || !ctxutil.IsSensitiveKey(name) {
			return
		}
		pass.Reportf(call.Pos(), "sensitive value stored in context under key %s, pass it explicitly instead",
			ctxutil.Render(pass.Fset, key))
	})

	return nil, nil
}

// keyName extracts the text a context key is named by: the value of a string
// constant, the identifier of a key variable or constant, or the name of the
// key's type for the struct{}{} convention. It returns "" when nothing
// name-like can be recovered, in which case the rule stays silent.
func keyName(pass *analysis.Pass, key ast.Expr) string {
	if tv, ok := pass.TypesInfo.Types[key]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return constant.StringVal(tv.Value)
	}

	switch k := key.(type) {
	case *ast.Ident:
		return k.Name
	case *ast.SelectorExpr:
		return k.Sel.Name
	case *ast.CompositeLit:
		return typeName(pass.TypesInfo.TypeOf(k))
	}
	// Anything else — an index expression, the result of a call — carries no
	// name to judge, so the rule stays silent rather than guessing.
	return ""
}

// typeName returns the declared name of t, or "" when t has no name, as an
// anonymous struct type does.
func typeName(t types.Type) string {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return ""
	}
	return named.Obj().Name()
}
