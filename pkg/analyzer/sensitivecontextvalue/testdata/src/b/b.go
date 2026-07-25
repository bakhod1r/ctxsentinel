// Package b supplies context keys to package a, so that keys reached through
// a package qualifier are exercised.
package b

type Key struct{ name string }

var (
	PasswordKey = Key{name: "password"}
	UserIDKey   = Key{name: "user_id"}
)
