# 12. Testing

- Unit tests (no Typst needed): config strictness, style flattening and cycles, spacing `Gap`, numbering pattern parsing and formatting, `{continue}` resolution, label checks, directive/attribute parsing, math capture rules, text escaping property test.
- Golden tests: Markdown + config -> generated `body.typ`/`resolved.typ` compared to files in the top-level `testdata/` (fixtures of one package: doc 02, Placement rules). Update with `make golden-update`, which passes `-update` only to the packages that define the flag; `go test ./... -update` fails in the packages that do not define it.
- Integration tests (need pinned Typst; skipped with a clear message if absent): build both examples; assert exit 0, PDF exists, fonts embedded, page count within expected range; extract text (if a text-extraction tool is available) and check numbering strings (e.g. "1.1.", "(2.1)").
- Invariant tests are named `TestINV_<AREA>_<n>` so each invariant in docs maps to a test. Missing test for a new invariant is a review blocker.
- CI matrix: Linux and macOS required; Windows optional job allowed to fail.
- Rule for agents: write the test first for resolvers (style, spacing, numbering); never weaken a test to make code pass without updating the design doc.
