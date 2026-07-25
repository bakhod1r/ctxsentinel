// Package ctxutil holds the type-resolution and exemption helpers shared by
// every ctxsentinel analyzer. Detection is always based on go/types
// information, never on identifier names, so aliased imports and shadowed
// identifiers cannot produce false positives.
package ctxutil

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// contextPkgPath is the import path of the standard library context package.
const contextPkgPath = "context"

// IsContextType reports whether t is context.Context.
func IsContextType(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == contextPkgPath && obj.Name() == "Context"
}

// ContextFunc returns the *types.Func for call if it resolves to a function
// declared in package context, and nil otherwise.
func ContextFunc(info *types.Info, call *ast.CallExpr) *types.Func {
	fn, ok := typeutil.Callee(info, call).(*types.Func)
	if !ok || fn.Pkg() == nil || fn.Pkg().Path() != contextPkgPath {
		return nil
	}
	return fn
}

// IsContextFuncCall reports whether call invokes context.<name>, e.g.
// IsContextFuncCall(info, call, "Background").
func IsContextFuncCall(info *types.Info, call *ast.CallExpr, name string) bool {
	fn := ContextFunc(info, call)
	return fn != nil && fn.Name() == name
}

// IsRootContextCall reports whether call is context.Background() or
// context.TODO() — the two ways to create a context with no parent.
func IsRootContextCall(info *types.Info, call *ast.CallExpr) bool {
	fn := ContextFunc(info, call)
	if fn == nil {
		return false
	}
	return fn.Name() == "Background" || fn.Name() == "TODO"
}

// IsDerivingCall reports whether call derives a child context from a parent,
// i.e. context.WithCancel/WithTimeout/WithDeadline/WithValue and their
// Cause variants.
func IsDerivingCall(info *types.Info, call *ast.CallExpr) bool {
	fn := ContextFunc(info, call)
	return fn != nil && strings.HasPrefix(fn.Name(), "With")
}

// IsDeadlineCall reports whether call bounds a context in time, i.e.
// context.WithTimeout/WithDeadline and their Cause variants.
func IsDeadlineCall(info *types.Info, call *ast.CallExpr) bool {
	fn := ContextFunc(info, call)
	if fn == nil {
		return false
	}
	return strings.HasPrefix(fn.Name(), "WithTimeout") || strings.HasPrefix(fn.Name(), "WithDeadline")
}

// CtxParam returns the first context.Context parameter of ft, or nil if the
// signature takes none. Unnamed and blank-named parameters are ignored: they
// cannot be propagated, so a rule must not demand that they are.
func CtxParam(info *types.Info, ft *ast.FuncType) *types.Var {
	if ft == nil || ft.Params == nil {
		return nil
	}
	for _, field := range ft.Params.List {
		for _, name := range field.Names {
			if name.Name == "_" {
				continue
			}
			obj, _ := info.Defs[name].(*types.Var)
			if obj != nil && IsContextType(obj.Type()) {
				return obj
			}
		}
	}
	return nil
}

// IsExemptFile reports whether pos lies in a file where creating a root
// context is legitimate: test files. Directories named testdata need no check
// here — the go command never includes them in a build.
func IsExemptFile(pass *analysis.Pass, pos token.Pos) bool {
	return strings.HasSuffix(pass.Fset.Position(pos).Filename, "_test.go")
}

// IsExemptFunc reports whether fn is a function where creating a root context
// is legitimate: main, init, and Test/Benchmark/Fuzz/Example entry points.
func IsExemptFunc(fn *ast.FuncDecl) bool {
	if fn == nil || fn.Name == nil {
		return false
	}
	switch fn.Name.Name {
	case "main", "init":
		return fn.Recv == nil
	}
	for _, prefix := range []string{"Test", "Benchmark", "Fuzz", "Example"} {
		if strings.HasPrefix(fn.Name.Name, prefix) {
			return fn.Recv == nil
		}
	}
	return false
}

// IsExempt reports whether a root context created at pos inside fn should be
// left alone. fn may be nil when the position is not inside a declared
// function, e.g. a package-level variable initializer, which is also exempt:
// there is no parent context available at that point.
func IsExempt(pass *analysis.Pass, pos token.Pos, fn *ast.FuncDecl) bool {
	return fn == nil || IsExemptFile(pass, pos) || IsExemptFunc(fn)
}

// Render formats expr the way it appeared in the source, for use in
// diagnostic messages that name the offending expression.
func Render(fset *token.FileSet, expr ast.Expr) string {
	var buf bytes.Buffer
	// Printing to a bytes.Buffer fails only on a malformed node, which cannot
	// come out of a parsed file.
	_ = printer.Fprint(&buf, fset, expr)
	return buf.String()
}

// SensitiveKeyNames is the single heuristic word list used to decide whether a
// context key names credential-bearing data. Entries are compared against a
// normalized key (see NormalizeKey); keep every sensitive-value heuristic in
// this list rather than spreading string matching across analyzers.
//
// Correlation identifiers — request, trace, session and user IDs — are
// deliberately absent: carrying them in a context is the normal pattern, so
// flagging them would drown the real findings.
var SensitiveKeyNames = []string{
	"password",
	"passwd",
	"secret",
	"token",
	"apikey",
	"credential",
	"authorization",
	"bearer",
	"privatekey",
}

// NormalizeKey lowercases s and strips the separators that distinguish
// spellings like "api_key", "API-KEY" and "apiKey".
func NormalizeKey(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, "_", "")
	s = strings.ReplaceAll(s, "-", "")
	s = strings.ReplaceAll(s, ".", "")
	return s
}

// IsSensitiveKey reports whether the normalized form of s contains any entry
// of SensitiveKeyNames.
func IsSensitiveKey(s string) bool {
	norm := NormalizeKey(s)
	if norm == "" {
		return false
	}
	for _, word := range SensitiveKeyNames {
		if strings.Contains(norm, word) {
			return true
		}
	}
	return false
}
