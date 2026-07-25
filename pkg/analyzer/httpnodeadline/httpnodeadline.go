// Package httpnodeadline defines an analyzer that reports outbound HTTP
// requests built on a root context with no deadline.
package httpnodeadline

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

const doc = `check for HTTP requests built on a context with no deadline

An outbound request whose context is context.Background() or context.TODO()
created in the same function will wait forever if the peer never answers.
Only locally created root contexts are reported: when the context comes from a
parameter, the deadline is the caller's responsibility, and when a
WithTimeout or WithDeadline is applied anywhere along the chain the request is
already bounded.`

var Analyzer = &analysis.Analyzer{
	Name:     "httpnodeadline",
	Doc:      doc,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	// Only declared functions are walked; the walk descends into their
	// closures, so visiting function literals separately would report the
	// same call twice.
	nodeFilter := []ast.Node{(*ast.FuncDecl)(nil)}
	inspect.Preorder(nodeFilter, func(n ast.Node) {
		if body := n.(*ast.FuncDecl).Body; body != nil {
			checkBody(pass, body)
		}
	})

	return nil, nil
}

// checkBody reports unbounded HTTP requests inside a single function body.
func checkBody(pass *analysis.Pass, body *ast.BlockStmt) {
	if isForwardingWrapper(body) {
		return
	}
	unbounded := unboundedContexts(pass, body)

	ast.Inspect(body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || !isRequestConstructor(pass, call) || len(call.Args) == 0 {
			return true
		}
		arg := call.Args[0]
		switch ctx := arg.(type) {
		case *ast.CallExpr:
			if ctxutil.IsRootContextCall(pass.TypesInfo, ctx) {
				pass.Reportf(call.Pos(), "http request built on %s has no deadline, derive it with context.WithTimeout",
					ctxutil.Render(pass.Fset, ctx))
			}
		case *ast.Ident:
			if obj := pass.TypesInfo.ObjectOf(ctx); obj != nil && unbounded[obj] {
				pass.Reportf(call.Pos(), "http request built on %s has no deadline, derive it with context.WithTimeout",
					ctx.Name)
			}
		}
		return true
	})
}

// isForwardingWrapper reports whether body does nothing but return the result
// of a single call, as net/http.NewRequest does. Such a wrapper hands the
// request straight back to its caller, who owns the deadline; reporting it
// would blame the wrapper for its caller's choice.
func isForwardingWrapper(body *ast.BlockStmt) bool {
	if len(body.List) != 1 {
		return false
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	_, ok = ret.Results[0].(*ast.CallExpr)
	return ok
}

// unboundedContexts returns the local variables holding a context that was
// rooted in this function and never given a deadline. A variable derived from
// such a context inherits its status, so a WithValue chain stays unbounded
// while a WithTimeout anywhere in the chain clears it.
func unboundedContexts(pass *analysis.Pass, body *ast.BlockStmt) map[types.Object]bool {
	unbounded := map[types.Object]bool{}

	ast.Inspect(body, func(n ast.Node) bool {
		assign, ok := n.(*ast.AssignStmt)
		if !ok || len(assign.Rhs) != 1 || len(assign.Lhs) == 0 {
			return true
		}
		call, ok := assign.Rhs[0].(*ast.CallExpr)
		if !ok || ctxutil.ContextFunc(pass.TypesInfo, call) == nil {
			return true
		}
		lhs, ok := assign.Lhs[0].(*ast.Ident)
		if !ok {
			return true
		}
		obj := pass.TypesInfo.ObjectOf(lhs)
		if obj == nil {
			return true
		}

		switch {
		case ctxutil.IsRootContextCall(pass.TypesInfo, call):
			unbounded[obj] = true
		case ctxutil.IsDeadlineCall(pass.TypesInfo, call):
			unbounded[obj] = false
		case ctxutil.IsContextFuncCall(pass.TypesInfo, call, "WithValue") && len(call.Args) > 0:
			unbounded[obj] = inheritsUnbounded(pass, call.Args[0], unbounded)
		case ctxutil.IsDerivingCall(pass.TypesInfo, call):
			// WithCancel and friends give the caller explicit control over
			// the request's lifetime. That is a deliberate choice, so the
			// request is not reported as unbounded.
			unbounded[obj] = false
		}
		return true
	})

	return unbounded
}

// inheritsUnbounded reports whether the parent expression is itself an
// unbounded local root context.
func inheritsUnbounded(pass *analysis.Pass, parent ast.Expr, unbounded map[types.Object]bool) bool {
	switch p := parent.(type) {
	case *ast.CallExpr:
		return ctxutil.IsRootContextCall(pass.TypesInfo, p)
	case *ast.Ident:
		obj := pass.TypesInfo.ObjectOf(p)
		return obj != nil && unbounded[obj]
	}
	return false
}

// isRequestConstructor reports whether call is http.NewRequestWithContext.
// http.NewRequest takes no context at all and is a different rule's concern.
func isRequestConstructor(pass *analysis.Pass, call *ast.CallExpr) bool {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return false
	}
	return fn.Pkg().Path() == "net/http" && fn.Name() == "NewRequestWithContext"
}
