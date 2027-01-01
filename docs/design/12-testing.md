# 12. Testing

- Unit tests (no Typst needed): config strictness, style flattening and cycles, spacing `Gap`, numbering pattern parsing and formatting, `{continue}` resolution, label checks, directive/attribute parsing, math capture rules, text escaping property test.
- Golden tests: Markdown + config -> generated `body.typ`/`resolved.typ` compared to files in the top-level `testdata/` (fixtures of one package: doc 02, Placement rules). Update with `make golden-update`, which passes `-update` only to the packages that define the flag; `go test ./... -update` fails in the packages that do not define it.
- Integration tests (need pinned Typst; skipped with a clear message if absent): build all examples; assert exit 0, PDF exists, fonts embedded, page count within expected range; extract text (if a text-extraction tool is available) and check numbering strings (e.g. "1.1.", "(2.1)").
  - Captions: `examples/article` and `examples/book` have at least one numbered caption of every kind (figure, table, scheme). `examples/presentation` has at least one figure and one table, and needs no scheme. Its headings have no numbers, so none is expected.
  - Fonts: every test that builds `examples/presentation` works on a copy in a temporary directory. It copies `NotoSans` and `NotoSansMono` from `assets/fonts` into `fonts/` of the copy, sets `fonts.ignore_system: true` in its `pgm.yml`, and allows no message, also no `W-FONT-MISSING`. So the result does not depend on the fonts of the computer (doc 11, Examples shipped in the code repository).
- Invariant tests are named `TestINV_<AREA>_<n>` so each invariant in docs maps to a test. Missing test for a new invariant is a review blocker.
- CI matrix: Linux and macOS, the supported platforms (D-06).
- `ci.yml` runs on a push to the main branch (`main`, or `master` as it is called today), on pull requests, and for a tag through `release.yml`. Tests run with `-count=1`, so no cached result is used.
- Go version: `go 1.22` in `go.mod` is the oldest version that builds `pgm`. The line `toolchain go1.27.5` is the version that CI and the release binaries use, through `go-version-file: go.mod`. Reason: Go 1.22 writes no `LC_UUID` into macOS binaries, which new macOS versions may refuse to start, and it gets no security fixes.
- CI must fail when a tool of the integration tests is missing, because the tests themselves only skip. `ci.yml` installs the tools and checks them in a step before the tests: the pinned Typst in `PATH`, `pdftotext`, `pdftoppm`, `xz` and the four Noto Serif files.
- Rule for agents: write the test first for resolvers (style, spacing, numbering); never weaken a test to make code pass without updating the design doc.

## Release

A tag `v<version>`, for example `v0.1.0`, starts `.github/workflows/release.yml`.

The version of `pgm` is never written by hand. It is the tag name without the leading `v`, injected at build time with `-ldflags "-X main.version=<version>"`. `release.yml` takes it from the pushed tag; `make build` and `make release` take it from `git describe --tags --always --dirty`, unless `VERSION=<version>` is given. A plain `go build` without these flags prints `dev`.

Each stage needs the one before it:

1. Test: all jobs of `ci.yml`.
2. Build: `scripts/release.sh <version>`, locally also `make release`. It cross-compiles `pgm` without cgo and writes to `dist/` (git-ignored) `pgm_<version>_<os>_<arch>.tar.gz` for linux and darwin, each amd64 and arm64, and `SHA256SUMS`. Each archive has one directory with `pgm`, `LICENSE`, `THIRD-PARTY.md` and the licence files of the embedded font families, as `licenses/<Family>/<licence file>` (D-73).
3. Smoke test: each `.tar.gz` runs on a new machine of its platform, where the workflow sets up neither Go nor Typst. The checksums are verified, then `scripts/release-smoke.sh <archive> <version>` runs with an empty `PGM_HOME`: `pgm version` must print the version, `pgm doctor` must exit with 3 (or 0 if `PATH` has the pinned Typst), `pgm setup typst` must succeed, and `pgm doctor` must then use the installed Typst.
4. Publish: a GitHub release with all files of `dist/`; a version with a hyphen, such as `0.1.0-rc.1`, is a pre-release.
