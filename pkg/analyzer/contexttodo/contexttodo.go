// Package contexttodo defines an analyzer that reports context.TODO() in
// production code.
package contexttodo

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

const doc = `check for context.TODO() in production code

context.TODO() marks a place where the correct context has not been decided
yet. Left in production code it silently detaches the call from cancellation
and deadlines. This check reports every context.TODO() call except those in
test files, testdata, and entry points such as main and init, where no parent
context exists.`

var Analyzer = &analysis.Analyzer{
	Name:     "contexttodo",
	Doc:      doc,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{(*ast.CallExpr)(nil)}
	inspect.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		call := n.(*ast.CallExpr)
		if !ctxutil.IsContextFuncCall(pass.TypesInfo, call, "TODO") {
			return true
		}
		if ctxutil.IsExempt(pass, call.Pos(), enclosingFunc(stack)) {
			return true
		}
		pass.Reportf(call.Pos(), "context.TODO() in production code, pass the caller's context instead")
		return true
	})

	return nil, nil
}

// enclosingFunc returns the innermost function declaration containing the node
// at the top of stack, or nil if the node sits outside any declared function.
func enclosingFunc(stack []ast.Node) *ast.FuncDecl {
	for i := len(stack) - 1; i >= 0; i-- {
		if fn, ok := stack[i].(*ast.FuncDecl); ok {
			return fn
		}
	}
	return nil
}
