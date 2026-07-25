package a

import "context"

type structKey struct{}

type namedStringKey string

type intKey int

const userKey = "user"

const typedUserKey namedStringKey = "user"

// Declared key types are the point of the rule.
func structKeyOK(ctx context.Context) context.Context {
	return context.WithValue(ctx, structKey{}, 1)
}

func namedStringKeyOK(ctx context.Context) context.Context {
	return context.WithValue(ctx, typedUserKey, 1)
}

func namedIntKeyOK(ctx context.Context) context.Context {
	return context.WithValue(ctx, intKey(1), "v")
}

// Built-in types collide across packages.
func stringLiteral(ctx context.Context) context.Context {
	return context.WithValue(ctx, "user", 1) // want `context key "user" has built-in type string`
}

func untypedConst(ctx context.Context) context.Context {
	return context.WithValue(ctx, userKey, 1) // want `context key userKey has built-in type string`
}

func stringParam(ctx context.Context, k string) context.Context {
	return context.WithValue(ctx, k, 1) // want `context key k has built-in type string`
}

func intLiteral(ctx context.Context) context.Context {
	return context.WithValue(ctx, 1, "v") // want `context key 1 has built-in type int`
}

func boolKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, true, "v") // want `context key true has built-in type bool`
}

// An anonymous struct collides with every identical anonymous struct.
func anonymousStruct(ctx context.Context) context.Context {
	return context.WithValue(ctx, struct{ name string }{"user"}, 1) // want `context key struct\{ name string \}\{"user"\} has an unnamed type`
}

func pointerToAnonymous(ctx context.Context) context.Context {
	return context.WithValue(ctx, &struct{}{}, 1) // want `context key &struct\{\}\{\} has an unnamed type`
}

// An interface-typed key hides the concrete key, so the rule stays silent.
var opaqueKey any = structKey{}

func interfaceKey(ctx context.Context) context.Context {
	return context.WithValue(ctx, opaqueKey, 1)
}

func interfaceParam(ctx context.Context, k any) context.Context {
	return context.WithValue(ctx, k, 1)
}

// A user-defined WithValue must not be matched.
type fake struct{}

func (fake) WithValue(ctx context.Context, k string, v any) context.Context { return ctx }

func notContext(ctx context.Context, f fake) context.Context {
	return f.WithValue(ctx, "user", 1)
}
