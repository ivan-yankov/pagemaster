# 038. CI hardening and release

**Depends on:** 035, 036, 004, 061, 062, 063  
**Read (design docs):** `docs/design/12-testing.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Reliable CI and releasable binaries.

## Scope

- CI matrix with pinned Typst for integration tests; optional Windows job allowed to fail
- Release build for Linux and macOS (and Windows best effort)
- `output.pdf_standard` option (R-OUT-2, doc 04): `null` (default) or one of `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`, validated at config load and passed to Typst `--pdf-standard` (doc 08)
- Final pass over `requirements.en.md`: each MUST item mapped to a test or example

## Acceptance (each item is a test or a verifiable result)

- [ ] CI green on Linux and macOS
- [x] A written checklist (in the task's Results) mapping every MUST requirement to the test or example that covers it
- [ ] Release artifacts run `pgm version` and `pgm doctor` on a clean machine
- [x] Test: each allowed `output.pdf_standard` value (`null`, `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`) is accepted and reaches the Typst invocation (`--pdf-standard` only when not `null`)
- [x] Integration test: real Typst runs once per allowed `output.pdf_standard` value and writes a PDF (skipped without Typst)
- [x] Test: a value outside the list (e.g. `a-1a`, `ua-1`) is rejected with `E-CFG-VALUE`
- [x] The PDF/A output of a document with `keep_together` blocks in grid cells (doc 08, How blocks are drawn) is checked with a PDF/A validator, and the result is recorded in Results

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Results

### PDF/A validation

Checked on 2026-12-30 with veraPDF 1.30.4 (Docker image `verapdf/cli`) and Typst 0.15.1 on Linux. Repeat with `scripts/visual-038.sh`.

- `keep`: a document with `keep_together` blocks in grid cells: a box, paragraphs, a list item, a block quote, a code block and a table, after a heading and inside `.columns`. Its `body.typ` has 10 calls with `cell: true`.
- `article`, `book`: the projects of `examples/`.

| `output.pdf_standard` | veraPDF flavour | `keep` | `article` | `book` |
|---|---|---|---|---|
| `a-2b` | 2b | PASS | PASS | PASS |
| `a-2u` | 2u | PASS | PASS | PASS |
| `a-3b` | 3b | PASS | PASS | PASS |
| `a-3u` | 3u | PASS | PASS | PASS |
| `a-4` | 4 | PASS | PASS | PASS |

Control: `keep` built with `null`, checked as 2b, is FAIL, as it must be. The two extra `Div` levels of the grid cell do not break these standards. PDF/UA was not checked (FW-10).

### Release artifacts

Built with `scripts/release.sh 0.1.0-rc.1` on Linux. The workflows use Go 1.27, whose macOS binaries have `LC_UUID` (checked in both `darwin` archives); those of Go 1.22 have none. The `linux_amd64` archive passed `scripts/release-smoke.sh` in a clean `debian:stable-slim` container (with `ca-certificates` and `xz-utils`): `pgm version` is right, `pgm doctor` gives exit code 3 before `pgm setup typst` and 0 after it. The other archives were only built, not run. The workflows `ci.yml` and `release.yml` have not run on GitHub yet (see GitHub remote and version below).

### Re-verification after 061-063

On 2026-12-30, on commit `da0e00e`: `go vet` and `go test ./...` green, `scripts/visual-038.sh` gives the same table, and the archives of `scripts/release.sh 0.1.0-rc.1` build; the `linux_amd64` one passed `scripts/release-smoke.sh` in the same clean container.

### GitHub remote and version

On 2027-01-01, after the remote was created. Nothing has run on GitHub yet, so two Acceptance boxes stay open.

- Version: `pgm --version` is new and prints the same as `pgm version` (doc 09). `make build` and `make release` inject `git describe --tags --always --dirty` without the leading `v`; `release.yml` passes the tag name without the `v` to `scripts/release.sh`, which refuses one with a `v`. A plain `go build` prints `dev`. Tests: `TestVersionOfTheBuild` (builds `pgm` with and without ldflags), `TestVersionUsesInjectedToolVersion`, `TestDispatch`. No version number of `pgm` is written by hand; the numbers left (`0.1.0`, `0.1.0-rc.1`, `0.1.2`) are examples in comments, docs and tests.
- `ci.yml`: runs on a push to `main` or `master` (the branch is `master` today) and on pull requests, no longer on every branch. Tests run with `-count=1`. Linux installs `fonts-noto-core`. macOS keeps the four static files of the pinned Noto archive: the Homebrew cask installs only the variable fonts, and the tests would skip.
- Go in both workflows comes from `go.mod`, which now has `toolchain go1.27.5`. With `go 1.22` alone the macOS binaries would have no `LC_UUID` (see Follow-ups).
- `release.yml`: only the Go version changed. Triggers, platforms, generated notes and `SHA256SUMS` were right. `scripts/release.sh 0.1.0-rc.1` built all five archives; they contain only the binary, no Typst. The checksums match, and the `linux_amd64` archive passed `scripts/release-smoke.sh` on the development machine.
- `actionlint` 1.7.12 reports nothing for both workflows.
- Tests, on Linux with Go 1.27.5: `go vet ./...` and all tests green, `internal/cli` and `internal/emit` split into parallel parts. They are also green with Noto Serif hidden from the system and only the static files given, as on the macOS runner; there `TestIntegrationExamplesUnchanged` skips its two cases with Noto Serif, because the font version differs from the recorded one.
- Licenses of the dependencies: `github.com/yuin/goldmark` MIT, `go.yaml.in/yaml/v3` MIT and Apache-2.0. There are no others.
- No secrets, tokens or personal documents were found. Absolute home paths are in `spike/040-measured-edges/out/evidence-residual.txt` and `fonts.txt`; they were left as they are.

### Requirement coverage

Every MUST requirement of `requirements.en.md`. Test names are Go tests in `internal/`; "file" means that the requirement is about documents and is met by the named files, not by a test.

| ID | Covered by |
|---|---|
| R-GEN-1 | `TestINV_INIT_4`, `TestIntegrationExamples` |
| R-GEN-2 | `TestINV_CFG_2`, `TestDivClass`; `examples/*/layout.yml` and `styles.yml` apart from the content. Exception by design: raw Typst blocks (D-63) |
| R-GEN-3 | no test can prove it; `TestInitTemplateChoice` (own templates), `TestStyleApplied` (own styles), `docs/design/01-architecture.md` |
| R-GEN-4 | `TestDispatch`, `TestExitCodes`, `TestHelpMatchesDoc` |
| R-GEN-5 | `TestINV_SRC_1`, `TestINV_SRC_2`, `TestIntegrationExamples` |
| R-GEN-6 | Linux: the whole test suite. macOS: `.github/workflows/ci.yml`, not run yet (first Acceptance item) |
| R-GEN-7 | `TestIntegrationRealTypst`, `TestLoadValidFixtures` |
| R-GEN-8 | `TestINV_INIT_4`, `TestINV_CLI_4`, `TestInitTemplateChoice` |
| R-PAGE-1 | `TestIntegrationPageSizeAndMargins`, `TestNamedPageSizes` |
| R-PAGE-2 | `TestIntegrationPageSizeAndMargins` |
| R-PAGE-3 | `TestIntegrationMetadataPlaceholders`, `TestIntegrationChapter`, `TestIntegrationHeaderFooterPlaces`, `TestIntegrationChapterOfDirectives` |
| R-PAGE-4 | `TestINV_PAGE_3` |
| R-PAGE-5 | `TestINV_PAGE_2` |
| R-PAGE-6 | `TestINV_PAGE_5` |
| R-PAGE-7 | `TestINV_PAGE_3`; `examples/book` |
| R-NUM-1 | `TestPatternFormat`, `TestIntegrationTOCNumbers` |
| R-NUM-2 | `TestGoldenHeadings`, `TestIntegrationExamplesNumbers` |
| R-NUM-3 | `TestIntegrationEquationFormats`, `TestINV_NUM_4` |
| R-NUM-4 | `TestIntegrationCaptions`, `TestINV_NUM_5_Elements` |
| R-NUM-5 | `TestINV_NUM_3`; `examples/book` |
| R-NUM-6 | `TestINV_NUM_12_Lists`, `TestContinue` |
| R-NUM-7 | `TestIntegrationListMarkers` |
| R-NUM-8 | `TestINV_NUM_6`, `TestINV_NUM_6_Lists` |
| R-NUM-9 | `TestINV_SRC_3`, `TestINV_NUM_6`, `TestIntegrationNormativeExample` |
| R-NUM-10 | `TestINV_NUM_7`, `TestINV_NUM_7_Lists`, `TestINV_NUM_7_ListAlign`, `TestHeadingAlign`, `TestIntegrationTOCAlign`, `TestIntegrationLOFAlign` |
| R-STR-1 | `TestIntegrationTOCNumbers` |
| R-STR-2 | `TestIntegrationBibliographyStyle`, `TestIntegrationCitations` |
| R-STR-3 | `TestIntegrationReferenceFormats`, `TestIntegrationReferencePlaces` |
| R-STR-4 | `TestIntegrationFootnote` |
| R-STR-7 | `TestINV_PAGE_5`, `TestIntegrationAbstractMovedToDiv`, `TestIntegrationPDFMetadata`; `examples/article` |
| R-STR-8 | `TestIntegrationImages` |
| R-STR-10 | `TestIntegrationTableCells`, `TestIntegrationTableLook` |
| R-STY-1 | `TestStyleApplied`, `TestINV_PAGE_5` (vertical alignment), `TestINV_NUM_9` (tab size) |
| R-STY-2 | `TestINV_STY_6`, `TestINV_BE_3`, `TestGapSameVersusOther`, `TestGapMissingValuesAreZero`, `TestGapIgnoresLineGap` |
| R-STY-3 | `TestINV_STY_4`, `TestNegativeSpacingRejected` |
| R-STY-4 | `TestINV_STY_1`, `TestINV_STY_2` |
| R-STY-5 | `TestDivKeys` (a div takes no style property). Exception by design: raw Typst blocks (D-63) |
| R-STY-6 | `TestStyleValign`, `TestINV_PAGE_5_TableCells` |
| R-STY-7 | `TestInitTemplateChoice`, `TestInitEveryTemplate` |
| R-MATH-1 | `TestInlineMath`, `TestInlineMathIsNotDisplay` |
| R-MATH-2 | `TestINV_REF_2`, `TestIntegrationEquationFormats` |
| R-MATH-3 | `TestINV_REF_1` |
| R-MATH-4 | `TestINV_NUM_5` |
| R-MATH-5 | `TestINV_SRC_7`, `TestINV_SRC_7_InlineMath` |
| R-OUT-1 | `TestINV_FONT_1`, `TestIntegrationExamples` (embedded fonts) |
| R-TOOL-1 | `TestPinnedTypstVersion`, `TestVerifyVersion`, `TestIntegrationReproducibleBuild` |
| R-TOOL-2 | `TestCheckPositionsGolden`, `TestIntegrationTypstErrorPosition` |
| R-TOOL-3 | `TestINV_CFG_1` |
| R-TOOL-4 | `TestINV_REF_3`, `TestINV_SRC_6` |
| R-I18N-1 | `TestINV_I18N_1`, `TestLocaleProjectOverride` |
| R-I18N-2 | `TestINV_BE_6`, `TestIntegrationPlainBulgarianDocument` |
| R-I18N-3 | `TestINV_BE_6`, `TestIntegrationSmartQuotes` |
| R-I18N-4 | `TestHyphenation`, `TestINV_BE_6` |
| R-I18N-5 | `TestIntegrationBundledFont` (a font in the project), `TestBuildInvocation`, `TestINV_FONT_1` |
| R-DEL-1 | file: `docs/requirements/` (four files) |
| R-DEL-2 | file: `docs/design/00-overview.md` to `13-conventions.md` |
| R-DEL-3 | file: `README.md` |
| R-DEL-4 | file: `CLAUDE.md`, `.claude/agents/` |
| R-DEL-5 | file: `docs/implementation/README.md`, `docs/implementation/backlog/` |
| R-DEL-6 | file: design docs, agent files and code comments; no test |
| R-DEL-7 | file: `docs/design/02-repository-structure.md` |
| R-DEL-8 | file: `docs/README.md` |
| R-DEL-9 | `TestUserDocsSameStructure`, `TestUserDocsSnippets`; `assets/templates/` |


## Follow-ups

- [x] (fixed) fix-now: `docs/design/08-typst-backend.md`, How blocks are drawn (line 51), still says "no PDF/A or PDF/UA validator was run on this", but the Results of this task record a veraPDF PASS for `keep_together` blocks in grid cells with all five values. State the PDF/A result there and keep "PDF/UA not checked"; FW-10 in `future-work.en.md` and `future-work.bg.md` ("conformance was not checked by an independent validator") is out of date in the same way
- [x] (fixed) fix-now: `.github/workflows/ci.yml` and `release.yml` take Go from `go.mod` (`go 1.22`), so CI and the release binaries use Go 1.22. That linker writes no `LC_UUID` into macOS binaries (checked: `darwin/arm64` built with 1.22.12 has none, with 1.24.0 it has one). `macos-latest` is now macOS 26, where dyld is reported to abort such programs with "missing LC_UUID load command" (golang/go#78012), so the macOS jobs and the published darwin archives are likely to fail; not verified on a Mac. Go 1.22 also gets no security fixes any more. Use a supported Go (1.24 or newer) in both workflows, e.g. with a `toolchain` line in `go.mod`; `scripts/release.sh` run by hand uses the local Go
- [x] (fixed) fix-now: Results, Requirement coverage, R-I18N-5 "fonts can be bundled with a project": no cited test uses a bundled font. `TestIntegrationFonts` (`internal/cli/fonts_test.go:253`) says it lists "the fonts of the project", but its `fonts/` is empty; `TestINV_FONT_1` uses only fonts embedded in Typst; `TestBuildInvocation` checks only the flag with a fake Typst. Add a test with a font file in `fonts/` of a project (the Noto files of `PGM_TEST_NOTO_SERIF_DIR`) that real Typst finds and embeds, and cite it
- [ ] later: Results, Requirement coverage, R-GEN-2: `TestINV_CFG_2` checks that flattened styles are complete, not that layout is apart from content. `TestInitEveryTemplate` (the same content passes `pgm check` with each template) fits better
- [x] (doc applied) later: `docs/design/02-repository-structure.md`: the tree has no `scripts/` (now with the release scripts that `release.yml` runs), and the `Makefile` line does not name the new target `release`. Doc 12 does not say how a release is built and smoke-tested, or that CI must fail when a tool of the integration tests is missing
- [x] (doc applied) later: `docs/user/en/configuration.md:64` and `docs/user/bg/configuration.md:64` name only `a-2b` for `pdf_standard`; list all allowed values (`null`, `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`)
- [ ] later: `docs/user/en/getting-started.md` and `docs/user/bg/getting-started.md`, Installation, say that there are no ready-made packages. This becomes wrong with the first published release; then describe the archives, `SHA256SUMS` and `pgm setup typst`
- [x] (code: reported) later: the search for the Noto Serif files is in two test helpers, `notoSerifPaths` (`internal/emit/render_test.go`) and `notoSerifRegular` (`internal/cli/fonts_test.go`); sharing them needs a helper package
- [x] (code: reported) later: the repository has no `LICENSE` file, so the release archives contain only the binary; the owner decides on a license before the first public release. Since 2027-01-01 there is a `LICENSE` (MIT); the archives are in a new line below
- [x] (code: reported) later: set to `done` by decision of the owner with two Acceptance boxes open, because they need GitHub: a green run of `ci.yml` on Linux and macOS, and the smoke test of the macOS and arm64 archives by `release.yml`. Tick them after the first runs
- [x] (doc applied) later: Results, Requirement coverage, R-GEN-8: the requirement now also says "A local template can be used too", but the cited `TestINV_INIT_4` and `TestINV_CLI_4` use only the built-in types. Cite `TestInitTemplateChoice` (`internal/cli/init_test.go`) too: it runs `pgm init` with a local type and a local `--template`, and `pgm check` on the project of the local type
- [x] (doc applied) later: Results, Requirement coverage, R-NUM-10: no cited test covers the exception for entries of the table of contents and of the lists of figures and tables (`TestHeadingAlign` covers only headings). Cite `TestIntegrationTOCAlign` (`internal/cli/toc_layout_test.go`) and `TestIntegrationLOFAlign` (`internal/cli/lof_test.go`)
- [x] (doc applied) later: Results, Requirement coverage, R-PAGE-3: since task 062 the titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` also set `{chapter}` (doc 06, Placeholders; D-69), and the cited `TestIntegrationChapter` covers only headings. Cite `TestIntegrationChapterOfDirectives` (`internal/cli/chapter_titles_test.go`) too
- [ ] later: the release archives contain only the binary. The MIT license of `pgm` and the licenses of goldmark and yaml ask for their notices in copies: add `LICENSE` and the third-party notices in `scripts/release.sh`, best before the first public release
- [ ] later: `spike/040-measured-edges/out/evidence-residual.txt` and `fonts.txt` contain absolute paths of the home directory of the owner
