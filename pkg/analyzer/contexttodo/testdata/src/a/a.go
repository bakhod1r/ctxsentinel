package a

import (
	"context"
	aliased "context"
)

// Package-level initializers have no parent context available.
var rootCtx = context.TODO()

func init() {
	_ = context.TODO()
}

func main() {
	_ = context.TODO()
}

func handle(ctx context.Context) {
	_ = context.TODO() // want `context.TODO\(\) in production code`
	_ = ctx
}

func noCtxInScope() {
	_ = context.TODO() // want `context.TODO\(\) in production code`
}

// An aliased import must be detected the same way.
func aliasedImport() {
	_ = aliased.TODO() // want `context.TODO\(\) in production code`
}

// Closures report against the innermost enclosing declaration.
func closure() {
	go func() {
		_ = context.TODO() // want `context.TODO\(\) in production code`
	}()
}

func mainHelper() {
	// A helper called by main is not itself an entry point.
	_ = context.TODO() // want `context.TODO\(\) in production code`
}

// context.Background is a different rule's business.
func background() {
	_ = context.Background()
}

// A local function named TODO must not be mistaken for context.TODO.
type todoer struct{}

func (todoer) TODO() context.Context { return context.Background() }

func shadowed(t todoer) {
	_ = t.TODO()
}

func TestLike(t *todoer) {
	// Not a real test function (this is not a _test.go file), so the Test
	// prefix still exempts it: entry-point naming is the signal.
	_ = context.TODO()
}
