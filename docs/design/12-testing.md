# 12. Testing

- Unit tests (no Typst needed): config strictness, style flattening and cycles, spacing `Gap`, numbering pattern parsing and formatting, `{continue}` resolution, label checks, directive/attribute parsing, math capture rules, text escaping property test.
- Golden tests: Markdown + config -> generated `body.typ`/`resolved.typ` compared to files in the top-level `testdata/` (fixtures of one package: doc 02, Placement rules). Update with `make golden-update`, which passes `-update` only to the packages that define the flag; `go test ./... -update` fails in the packages that do not define it.
- Integration tests (need pinned Typst; skipped with a clear message if absent): build both examples; assert exit 0, PDF exists, fonts embedded, page count within expected range; extract text (if a text-extraction tool is available) and check numbering strings (e.g. "1.1.", "(2.1)").
- Invariant tests are named `TestINV_<AREA>_<n>` so each invariant in docs maps to a test. Missing test for a new invariant is a review blocker.
- CI matrix: Linux and macOS required; Windows optional job allowed to fail.
- On Linux and macOS, CI must fail when a tool of the integration tests is missing, because the tests themselves only skip. `ci.yml` installs the tools and checks them in a step before the tests: the pinned Typst in `PATH`, `pdftotext`, `pdftoppm`, `xz` and the four Noto Serif files. On Windows there is no pinned Typst (doc 08), so the integration tests skip there.
- Rule for agents: write the test first for resolvers (style, spacing, numbering); never weaken a test to make code pass without updating the design doc.

## Release

A tag `v<version>`, for example `v0.1.0`, starts `.github/workflows/release.yml`. Each stage needs the one before it:

1. Test: all jobs of `ci.yml`.
2. Build: `scripts/release.sh <version>`, locally also `make release VERSION=<version>`. It cross-compiles `pgm` without cgo and writes to `dist/` (git-ignored) `pgm_<version>_<os>_<arch>.tar.gz` for linux and darwin, each amd64 and arm64, `pgm_<version>_windows_amd64.zip`, and `SHA256SUMS`. A failed Windows build is only a warning.
3. Smoke test: each `.tar.gz` runs on a new machine of its platform, where the workflow sets up neither Go nor Typst. The checksums are verified, then `scripts/release-smoke.sh <archive> <version>` runs with an empty `PGM_HOME`: `pgm version` must print the version, `pgm doctor` must exit with 3 (or 0 if `PATH` has the pinned Typst), `pgm setup typst` must succeed, and `pgm doctor` must then use the installed Typst.
4. Publish: a GitHub release with all files of `dist/`; a version with a hyphen, such as `0.1.0-rc.1`, is a pre-release.

The Windows archive has its own smoke test: `pgm version` must run and `pgm doctor` must exit with 3. It is best effort, and publishing does not wait for it.
