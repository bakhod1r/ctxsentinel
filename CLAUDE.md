# CLAUDE.md

## What this is

`ctxsentinel` — Go static analysis linter for `context.Context` misuse. Greenfield: repo currently holds only `README.md` (planned rule list) and `LICENSE` (MIT). No Go code, no `go.mod` yet.

`README.md` is the spec. Rule checkboxes there are the roadmap — check one off when its analyzer lands with tests.

## Rule categories (from README)

Context propagation, cancellation, deadlines, values, service boundaries, observability. Each rule is one analyzer.

## Conventions to follow once code exists

- Build on `golang.org/x/tools/go/analysis`. One `*analysis.Analyzer` per rule, each in its own package under `pkg/analyzer/<rulename>/`.
- Analyzer `Name` is the rule slug (lowercase, no underscores) — it becomes the user-facing `-<name>` flag.
- Diagnostics: `pass.Reportf(pos, ...)` with a short message naming the offending expression. No trailing period, lowercase start — Go lint convention.
- Test each analyzer with `analysistest.Run` against `testdata/src/<pkg>/`, marking expectations with `// want "..."` comments. Testdata files are not part of the build — no `go.mod` inside `testdata`.
- Prefer `inspect.Analyzer` (`passes/inspect`) over hand-rolled AST walks.
- Rules that need type info must declare `Requires` / use `pass.TypesInfo` rather than matching on identifier names alone. `context.Context` detection is a type check, not a string compare.

## Commands

Nothing runnable yet. Once `go.mod` exists, expect standard: `go build ./...`, `go test ./...`, `go vet ./...`.

## Gotchas

- False positives are the failure mode for a linter. When a rule is ambiguous, do not report — narrow the rule instead.
- `context.TODO()` / `context.Background()` are legitimate in `main`, tests, and init code. Any rule flagging them needs an exemption path for those.
- README says "sensitive values in context" — detect by key name heuristics only, and keep the heuristic list in one place.
