---
description: Scaffold a new ctxsentinel analyzer rule with tests
---

Scaffold a new analyzer rule for ctxsentinel: **$ARGUMENTS**

Steps:

1. Find the matching unchecked checkbox in `README.md`. If the argument does not map to one, ask which rule is meant before writing anything.
2. Pick the rule slug: lowercase, no underscores, derived from the rule text (e.g. `contexttodo`, `missingcancel`, `stringcontextkey`).
3. Create `pkg/analyzer/<slug>/<slug>.go` exposing `var Analyzer = &analysis.Analyzer{...}` with:
   - `Name` = slug
   - `Doc` = one-line description plus a short "what triggers this" paragraph
   - `Requires: []*analysis.Analyzer{inspect.Analyzer}`
   - a `run(pass *analysis.Pass) (any, error)` using `inspector.Inspector`
4. Detect `context.Context` and friends via `pass.TypesInfo` — never by identifier name alone.
5. Create `pkg/analyzer/<slug>/<slug>_test.go` using `analysistest.Run(t, analysistest.TestData(), <slug>.Analyzer, "a")`.
6. Create `pkg/analyzer/<slug>/testdata/src/a/a.go` with both positive cases (`// want "..."`) and negative cases that must NOT fire.
7. Register the analyzer wherever the other analyzers are registered (the multichecker / cmd entrypoint). Create it if it does not exist yet.
8. Run `go test ./...` and iterate until green.
9. Check the box in `README.md`.

Bias hard against false positives: if a case is ambiguous, do not report it — narrow the rule and add the ambiguous case to testdata as a negative.
