# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[semantic versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-07-25

First release. Four rules, a command, and a golangci-lint plugin.

### Rules

- `contexttodo` — `context.TODO()` in production code, with exemptions for
  entry points and test files.
- `typedcontextkey` — `context.WithValue` keys that are a built-in type or an
  anonymous type. Interface-typed keys are left alone.
- `sensitivecontextvalue` — credentials stored in a context, detected by a
  single key-name heuristic that deliberately excludes correlation IDs.
- `httpnodeadline` — `http.NewRequestWithContext` built on a root context that
  was created locally and never given a deadline.

### Added

- `ctxsentinel` command built on `multichecker`, with a per-rule flag for each
  analyzer and a `-version` flag.
- golangci-lint support in both forms: the module plugin system
  (`plugins.module` in `.custom-gcl.yml`) with `enable`/`disable` settings, and
  the older `-buildmode=plugin` build.
- `ctxsentinel.yaml` layer configuration, read by walking up from the working
  directory. Layer-aware rules stay silent when it is absent.
- CI enforcing gofmt, `go vet`, and 100% statement coverage.

### Notes

Rules an established linter already covers are intentionally not implemented:
`go vet`'s `lostcancel` for uncalled cancel functions and
[contextcheck](https://github.com/kkHAIKE/contextcheck) for a parent context
replaced by a new root. `typedcontextkey` overlaps staticcheck `SA1029` on
built-in key types and extends it to anonymous ones.

[Unreleased]: https://github.com/bakhod1r/ctxsentinel/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/bakhod1r/ctxsentinel/releases/tag/v0.1.0
