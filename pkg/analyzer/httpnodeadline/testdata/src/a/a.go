package a

import (
	"context"
	"net/http"
	"time"
)

type key struct{}

func inline() {
	_, _ = http.NewRequestWithContext(context.Background(), "GET", "http://x", nil) // want `http request built on context.Background\(\) has no deadline`
}

func inlineTODO() {
	_, _ = http.NewRequestWithContext(context.TODO(), "GET", "http://x", nil) // want `http request built on context.TODO\(\) has no deadline`
}

func viaVariable() {
	ctx := context.Background()
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil) // want `http request built on ctx has no deadline`
}

// A WithValue chain does not add a deadline.
func derivedWithoutDeadline() {
	root := context.Background()
	ctx := context.WithValue(root, key{}, 1)
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil) // want `http request built on ctx has no deadline`
}

// A timeout anywhere in the chain bounds the request.
func withTimeout() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

func withDeadlineThenValue() {
	bounded, cancel := context.WithDeadline(context.Background(), time.Now().Add(time.Second))
	defer cancel()
	ctx := context.WithValue(bounded, key{}, 1)
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

type server struct {
	ctx context.Context
}

// A root context derived inline is still unbounded.
func inlineParent() {
	ctx := context.WithValue(context.Background(), key{}, 1)
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil) // want `http request built on ctx has no deadline`
}

// A context stored in a field is not traced back to its root.
func fieldTarget(s *server) {
	s.ctx = context.Background()
	_, _ = http.NewRequestWithContext(s.ctx, "GET", "http://x", nil)
}

// Neither is one derived from an expression the analyzer cannot resolve.
func derivedFromField(s *server) {
	ctx := context.WithValue(s.ctx, key{}, 1)
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

// A discarded root context introduces no variable to trace.
func discardedRoot(ctx context.Context) {
	_ = context.Background()
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

// An explicitly cancellable context is a deliberate lifetime choice.
func withCancel() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

// The caller owns the deadline of a context parameter.
func fromParam(ctx context.Context) {
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

// A context received from a channel or any other opaque source is not traced.
func opaque(ch chan context.Context) {
	ctx := <-ch
	_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil)
}

// Closures are reported once, not twice.
func inClosure() {
	ctx := context.Background()
	go func() {
		_, _ = http.NewRequestWithContext(ctx, "GET", "http://x", nil) // want `http request built on ctx has no deadline`
	}()
}

// A wrapper that returns the request unchanged leaves the deadline to its
// caller, exactly as net/http.NewRequest does.
func forwardingWrapper(method, url string) (*http.Request, error) {
	return http.NewRequestWithContext(context.Background(), method, url, nil)
}

// http.NewRequest carries no context at all; a different rule covers it.
func noContextConstructor() {
	_, _ = http.NewRequest("GET", "http://x", nil)
}
