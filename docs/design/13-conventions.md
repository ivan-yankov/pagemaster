# 13. Code conventions
- Go: standard layout, `gofmt`, `go vet`. Errors are values with codes (`E-...`) and source positions; wrap with context.
- No global state; pass dependencies explicitly. Stages are pure functions (see doc 01).
- Table-driven tests; golden files under `testdata/`; `-update` flag regenerates.
- Comments: English, explain why, not what. Public functions have doc comments.
- Config keys: `snake_case`. Error codes: `E-<AREA>-<NAME>`, warnings `W-...`.
- Files stay short; split by responsibility. Avoid duplicating design text in code comments, link to the doc ID instead.
