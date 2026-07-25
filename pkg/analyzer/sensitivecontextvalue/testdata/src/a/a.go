package a

import (
	"context"

	"b"
)

type passwordKey struct{}

type userIDKey struct{}

type ctxKey string

const apiKeyKey ctxKey = "api_key"

const userIDName = "user_id"

func literalKey(ctx context.Context, pw string) context.Context {
	return context.WithValue(ctx, "password", pw) // want `sensitive value stored in context under key "password"`
}

func separatedKey(ctx context.Context, k string) context.Context {
	return context.WithValue(ctx, "api-key", k) // want `sensitive value stored in context under key "api-key"`
}

func typedConstKey(ctx context.Context, k string) context.Context {
	return context.WithValue(ctx, apiKeyKey, k) // want `sensitive value stored in context under key apiKeyKey`
}

func structKeyType(ctx context.Context, pw string) context.Context {
	return context.WithValue(ctx, passwordKey{}, pw) // want `sensitive value stored in context under key passwordKey\{\}`
}

func bearerToken(ctx context.Context, t string) context.Context {
	return context.WithValue(ctx, "Authorization", t) // want `sensitive value stored in context under key "Authorization"`
}

// Identifiers and keys that name no credential are left alone.
func userID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIDKey{}, id)
}

func userIDConst(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, userIDName, id)
}

func traceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, "trace_id", id)
}

// A sensitive-looking name in the value position is not a context key.
func secretAsValue(ctx context.Context, secret string) context.Context {
	return context.WithValue(ctx, userIDKey{}, secret)
}

var tokenVarKey any = passwordKey{}

// A key held in a variable is judged by the variable's name.
func variableKey(ctx context.Context, t string) context.Context {
	return context.WithValue(ctx, tokenVarKey, t) // want `sensitive value stored in context under key tokenVarKey`
}

// A key from another package is judged by the selected name.
func importedKey(ctx context.Context, pw string) context.Context {
	return context.WithValue(ctx, b.PasswordKey, pw) // want `sensitive value stored in context under key b.PasswordKey`
}

func importedSafeKey(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, b.UserIDKey, id)
}

// An anonymous key type carries no name to judge.
func anonymousKeyType(ctx context.Context, pw string) context.Context {
	return context.WithValue(ctx, struct{ password string }{}, pw)
}

// Neither does a key built at run time.
func computedKey(ctx context.Context, pw string) context.Context {
	return context.WithValue(ctx, newKey(), pw)
}

func newKey() any { return passwordKey{} }

// An opaque key expression yields no name, so the rule stays silent rather
// than guessing.
func opaqueKey(ctx context.Context, keys map[string]any, pw string) context.Context {
	return context.WithValue(ctx, keys["password"], pw)
}
