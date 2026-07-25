# ctxsentinel

[![CI](https://github.com/bakhod1r/ctxsentinel/actions/workflows/ci.yml/badge.svg)](https://github.com/bakhod1r/ctxsentinel/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/bakhod1r/ctxsentinel.svg)](https://pkg.go.dev/github.com/bakhod1r/ctxsentinel)
[![Go Report Card](https://goreportcard.com/badge/github.com/bakhod1r/ctxsentinel)](https://goreportcard.com/report/github.com/bakhod1r/ctxsentinel)

A Go static analysis linter for `context.Context` misuse.

## Install

```sh
go install github.com/bakhod1r/ctxsentinel/cmd/ctxsentinel@latest
```

Or download a binary from the [releases page](https://github.com/bakhod1r/ctxsentinel/releases).

## Usage

```sh
ctxsentinel ./...              # every rule
ctxsentinel -contexttodo ./... # a single rule
ctxsentinel help contexttodo   # what a rule checks
ctxsentinel -version           # build version
```

The command exits non-zero when it reports a diagnostic, so it drops into CI
as-is.

## golangci-lint

The module plugin system is the recommended route: ctxsentinel is compiled into
a golangci-lint binary, so Go and dependency versions never have to match.

```sh
cp .custom-gcl.example.yml .custom-gcl.yml   # names the module and version
golangci-lint custom                          # builds ./bin/custom-gcl
```

Then enable it, optionally selecting rules — see `.golangci.example.yml`:

```yaml
linters:
  enable:
    - ctxsentinel
  settings:
    custom:
      ctxsentinel:
        type: module
        description: context.Context misuse checks
        settings:
          disable: [contexttodo]   # or: enable: [httpnodeadline]
```

`enable` and `disable` are mutually exclusive, and an unknown rule name is an
error rather than a silent no-op.

The older shared-object plugin is still supported:

```sh
go build -buildmode=plugin -o ctxsentinel.so github.com/bakhod1r/ctxsentinel/plugin
```

## Configuration

Layer-aware rules need to know which packages form which architectural layer.
Drop a `ctxsentinel.yaml` at the repository root:

```yaml
layers:
  handler:    ["internal/http/**"]
  service:    ["internal/service/**"]
  repository: ["internal/repo/**", "internal/store/**"]
```

Without this file every layer resolves to unknown and the boundary rules stay
silent, so they can never fire on a project that has not opted in.

## Rules

Shipped rules are named by their flag; unchecked entries are the roadmap.

Rules an established linter already covers are deliberately not implemented
here — running two linters that report the same defect only produces duplicate
output. Those entries name the tool to use instead.

### Context Propagation

- [ ] Detect lost context propagation — covered by [contextcheck](https://github.com/kkHAIKE/contextcheck)
- [ ] Detect `context.Background()` replacing parent context — covered by [contextcheck](https://github.com/kkHAIKE/contextcheck)
- [x] Detect `context.TODO()` in production code — `contexttodo`
- [ ] Ensure request context is propagated across service boundaries

### Context Cancellation

- [ ] Detect missing `cancel()` calls — covered by `go vet`'s `lostcancel`
- [ ] Detect goroutines that ignore context cancellation
- [ ] Detect contexts that outlive their parent request

### Context Deadlines

- [x] Detect HTTP requests without context deadlines — `httpnodeadline`
- [ ] Detect database queries without context deadlines
- [ ] Validate timeout hierarchy between parent and child contexts

### Context Values

- [x] Detect string keys in `context.WithValue` — folded into `typedcontextkey` (overlaps staticcheck `SA1029`)
- [x] Enforce typed context keys — `typedcontextkey`
- [ ] Detect large objects stored in context
- [x] Detect sensitive values (passwords, tokens, secrets) stored in context — `sensitivecontextvalue`
- [ ] Detect duplicate context keys
- [ ] Warn when business data is stored in context instead of function parameters

### Service Boundaries

- [ ] Ensure incoming request context is passed to service methods
- [ ] Ensure service context is propagated to repository methods
- [ ] Ensure repository context is propagated to database calls
- [ ] Ensure context is propagated to HTTP/gRPC/Kafka clients
- [ ] Detect creation of a new root context inside service layers

### Observability

- [ ] Ensure Trace ID is propagated
- [ ] Ensure Request ID is propagated
- [ ] Detect logger calls without context
- [ ] Detect OpenTelemetry spans without proper context

## Contributing

Every rule is one `*analysis.Analyzer` under `pkg/analyzer/<rulename>/`, tested
with `analysistest` against `testdata/src/a/`. CI enforces gofmt, `go vet`, and
100% statement coverage.

False positives are the failure mode for a linter: when a case is ambiguous the
rule is narrowed and the case is added to testdata as a negative.

## License

MIT — see [LICENSE](LICENSE).
