package ctxutil_test

import (
	"go/ast"
	"go/token"
	"go/types"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

func TestIsContextTypeRejectsUniverseTypes(t *testing.T) {
	// error is a named type whose object has no package: the package check
	// must not dereference nil.
	errType := types.Universe.Lookup("error").Type()
	if ctxutil.IsContextType(errType) {
		t.Error("IsContextType(error) = true, want false")
	}
	if ctxutil.IsContextType(nil) {
		t.Error("IsContextType(nil) = true, want false")
	}
}

func TestCtxParamWithoutParams(t *testing.T) {
	if got := ctxutil.CtxParam(nil, nil); got != nil {
		t.Errorf("CtxParam(nil, nil) = %v, want nil", got)
	}
	if got := ctxutil.CtxParam(nil, &ast.FuncType{}); got != nil {
		t.Errorf("CtxParam with no parameter list = %v, want nil", got)
	}
}

func TestIsExemptFile(t *testing.T) {
	fset := token.NewFileSet()
	prod := fset.AddFile("service.go", -1, 10).Pos(0)
	test := fset.AddFile("service_test.go", -1, 10).Pos(0)
	pass := &analysis.Pass{Fset: fset}

	if ctxutil.IsExemptFile(pass, prod) {
		t.Error("IsExemptFile(service.go) = true, want false")
	}
	if !ctxutil.IsExemptFile(pass, test) {
		t.Error("IsExemptFile(service_test.go) = false, want true")
	}
}

func TestIsExempt(t *testing.T) {
	fset := token.NewFileSet()
	prod := fset.AddFile("service.go", -1, 10).Pos(0)
	test := fset.AddFile("service_test.go", -1, 10).Pos(0)
	pass := &analysis.Pass{Fset: fset}
	ordinary := &ast.FuncDecl{Name: ast.NewIdent("handle")}

	// No enclosing function: a package-level initializer has no parent
	// context to inherit.
	if !ctxutil.IsExempt(pass, prod, nil) {
		t.Error("IsExempt outside a function = false, want true")
	}
	if !ctxutil.IsExempt(pass, test, ordinary) {
		t.Error("IsExempt in a test file = false, want true")
	}
	if !ctxutil.IsExempt(pass, prod, &ast.FuncDecl{Name: ast.NewIdent("main")}) {
		t.Error("IsExempt in main = false, want true")
	}
	if ctxutil.IsExempt(pass, prod, ordinary) {
		t.Error("IsExempt in an ordinary function = true, want false")
	}
}

func TestRender(t *testing.T) {
	fset := token.NewFileSet()
	call := &ast.CallExpr{Fun: &ast.SelectorExpr{
		X:   ast.NewIdent("context"),
		Sel: ast.NewIdent("Background"),
	}}
	if got := ctxutil.Render(fset, call); got != "context.Background()" {
		t.Errorf("Render = %q, want \"context.Background()\"", got)
	}
}
