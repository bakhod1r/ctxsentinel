package ctxutil_test

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"

	"github.com/bakhod1r/ctxsentinel/pkg/ctxutil"
)

const src = `package a

import (
	ctximport "context"
)

type fake struct{}

func withCtx(ctx ctximport.Context, n int) {}
func noCtx(n int)                          {}

func f(ctx ctximport.Context) {
	_ = ctximport.Background()
	_ = ctximport.TODO()
	c, cancel := ctximport.WithCancel(ctx)
	_, _ = c, cancel
	d, cancel2 := ctximport.WithTimeout(ctx, 0)
	_, _ = d, cancel2
	_ = ctximport.WithValue(ctx, "k", 1)
	withCtx(ctx, 1)
	noCtx(1)
}

func g(_ ctximport.Context, s string) {}
`

// load type-checks src and returns the file, the type info, and the package.
func load(t *testing.T) (*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "a.go", src, 0)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	if _, err := conf.Check("a", fset, []*ast.File{file}, info); err != nil {
		t.Fatalf("type check: %v", err)
	}
	return file, info
}

// funcDecl returns the named top-level function of file.
func funcDecl(t *testing.T, file *ast.File, name string) *ast.FuncDecl {
	t.Helper()
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok && fn.Name.Name == name {
			return fn
		}
	}
	t.Fatalf("func %s not found", name)
	return nil
}

func TestCtxParam(t *testing.T) {
	file, info := load(t)

	if got := ctxutil.CtxParam(info, funcDecl(t, file, "f").Type); got == nil {
		t.Error("CtxParam(f) = nil, want the ctx parameter")
	} else if got.Name() != "ctx" {
		t.Errorf("CtxParam(f).Name() = %q, want \"ctx\"", got.Name())
	}
	if got := ctxutil.CtxParam(info, funcDecl(t, file, "noCtx").Type); got != nil {
		t.Errorf("CtxParam(noCtx) = %v, want nil", got)
	}
	// A blank-named context parameter cannot be propagated, so it must not be
	// reported as available.
	if got := ctxutil.CtxParam(info, funcDecl(t, file, "g").Type); got != nil {
		t.Errorf("CtxParam(g) = %v, want nil for blank parameter", got)
	}
}

func TestIsContextType(t *testing.T) {
	file, info := load(t)

	ctxParam := ctxutil.CtxParam(info, funcDecl(t, file, "f").Type)
	if !ctxutil.IsContextType(ctxParam.Type()) {
		t.Error("IsContextType(context.Context) = false, want true")
	}
	if ctxutil.IsContextType(types.Typ[types.String]) {
		t.Error("IsContextType(string) = true, want false")
	}
}

func TestCallClassification(t *testing.T) {
	file, info := load(t)
	body := funcDecl(t, file, "f").Body

	// calls collects every call expression in f, keyed by the context function
	// it invokes, so an aliased import is exercised throughout.
	var calls []*ast.CallExpr
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			calls = append(calls, call)
		}
		return true
	})

	type want struct {
		root, deriving, deadline bool
		name                     string
	}
	wants := []want{
		{root: true, name: "Background"},
		{root: true, name: "TODO"},
		{deriving: true, name: "WithCancel"},
		{deriving: true, deadline: true, name: "WithTimeout"},
		{deriving: true, name: "WithValue"},
		{name: "withCtx"},
		{name: "noCtx"},
	}
	if len(calls) != len(wants) {
		t.Fatalf("found %d calls, want %d", len(calls), len(wants))
	}
	for i, w := range wants {
		call := calls[i]
		if got := ctxutil.IsRootContextCall(info, call); got != w.root {
			t.Errorf("%s: IsRootContextCall = %v, want %v", w.name, got, w.root)
		}
		if got := ctxutil.IsDerivingCall(info, call); got != w.deriving {
			t.Errorf("%s: IsDerivingCall = %v, want %v", w.name, got, w.deriving)
		}
		if got := ctxutil.IsDeadlineCall(info, call); got != w.deadline {
			t.Errorf("%s: IsDeadlineCall = %v, want %v", w.name, got, w.deadline)
		}
	}

	// The user-defined call must not be mistaken for a context constructor.
	if ctxutil.IsContextFuncCall(info, calls[5], "Background") {
		t.Error("IsContextFuncCall(withCtx, \"Background\") = true, want false")
	}
}

func TestIsExemptFunc(t *testing.T) {
	file, info := load(t)
	_ = info

	if ctxutil.IsExemptFunc(funcDecl(t, file, "f")) {
		t.Error("IsExemptFunc(f) = true, want false")
	}
	mainFn := &ast.FuncDecl{Name: ast.NewIdent("main")}
	if !ctxutil.IsExemptFunc(mainFn) {
		t.Error("IsExemptFunc(main) = false, want true")
	}
	initFn := &ast.FuncDecl{Name: ast.NewIdent("init")}
	if !ctxutil.IsExemptFunc(initFn) {
		t.Error("IsExemptFunc(init) = false, want true")
	}
	testFn := &ast.FuncDecl{Name: ast.NewIdent("TestThing")}
	if !ctxutil.IsExemptFunc(testFn) {
		t.Error("IsExemptFunc(TestThing) = false, want true")
	}
	// A method named main is an ordinary method, not an entry point.
	method := &ast.FuncDecl{
		Name: ast.NewIdent("main"),
		Recv: &ast.FieldList{List: []*ast.Field{{}}},
	}
	if ctxutil.IsExemptFunc(method) {
		t.Error("IsExemptFunc((T).main) = true, want false")
	}
	if ctxutil.IsExemptFunc(nil) {
		t.Error("IsExemptFunc(nil) = true, want false")
	}
}

func TestSensitiveKeys(t *testing.T) {
	sensitive := []string{
		"password", "Password", "user_password", "API_KEY", "apiKey",
		"authorization", "Bearer", "privateKey", "secret",
	}
	for _, s := range sensitive {
		if !ctxutil.IsSensitiveKey(s) {
			t.Errorf("IsSensitiveKey(%q) = false, want true", s)
		}
	}
	// Correlation identifiers belong in a context and must stay silent.
	safe := []string{"", "userID", "requestID", "traceID", "session-id", "tenant", "locale"}
	for _, s := range safe {
		if ctxutil.IsSensitiveKey(s) {
			t.Errorf("IsSensitiveKey(%q) = true, want false", s)
		}
	}
	if got := ctxutil.NormalizeKey("API_KEY"); got != "apikey" {
		t.Errorf("NormalizeKey(\"API_KEY\") = %q, want \"apikey\"", got)
	}
}
