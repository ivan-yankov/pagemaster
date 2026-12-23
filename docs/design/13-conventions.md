# 13. Code conventions
- Go: standard layout, `gofmt`, `go vet`. Errors are values with codes (`E-...`) and source positions; wrap with context.
- No global state; pass dependencies explicitly. Stages are pure functions (see doc 01).
- Table-driven tests; golden `.typ` files under the top-level `testdata/`, fixtures of one package may be package-local (doc 02, Placement rules); `-update` flag regenerates.
- Comments: English, explain why, not what. Public functions have doc comments.
- Config keys: `snake_case`. Error codes: `E-<AREA>-<NAME>`, warnings `W-...`.
- Files stay short; split by responsibility. Avoid duplicating design text in code comments, link to the doc ID instead.
