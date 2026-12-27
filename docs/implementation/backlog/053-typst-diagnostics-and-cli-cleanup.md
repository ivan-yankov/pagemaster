# 053. Typst diagnostics and CLI cleanup

**Type:** change  
**Depends on:** 021, 022, 023, 036  
**Read (design docs):** `docs/design/08-typst-backend.md` (Running Typst, Diagnostics, INV-BE-7), `docs/design/09-cli.md`, `docs/design/10-fonts-and-i18n.md` (Fonts), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of tasks 021, 022 and 023. They were compared with the current code by reading only; reproduce each one before changing it.

| # | Component | Expected | Actual |
|---|---|---|---|
| 1 | `ParseDiagnostics` (`internal/typst/diagnostics.go`) | a message with a line break (`panic("a\nb")`) is one diagnostic with the whole text | only the first line is in `Message`; a later line that starts with `error: ` or `= hint: ` becomes a false diagnostic or hint |
| 2 | `typstDiagnostics` (`internal/cli/typstdiag.go`) | `pgm build` gives one `W-FONT-MISSING` per missing family, without a position in `build/pgm.typ` | the family is reported once for each place in `pgm.typ` that uses it (`pm-measure-edges` and `pm-draw`), at that place |
| 3 | `--typst-path` of `pgm build`, `pgm fonts` and `pgm doctor` | `--typst-path ""` (for example from an unset shell variable) is an unusable path: exit code 3 | the same as no flag, so another Typst is used silently: `Locate` (`internal/typst/locate.go`) reads an empty argument as "not set" |
| 4 | `make golden-update` | updates all golden files and exits with 0 | runs `go test ./... -update`, which fails in every package whose tests do not define `-update`. Defined in `internal/cli`, `internal/emit`, `internal/fonts` and `internal/md` |
| 5 | Tests | the behaviours below are pinned | no test fails when they break |

Missing tests (5):

- a. `ParseDiagnostics` skips the code line after a trace frame. With the skip disabled all tests pass.
- b. `Verify` with `allowMismatch` on a binary whose version cannot be read stays an error. `TestVerifyUnusableBinary` uses only `false` and does not check the code.
- c. A real Typst error goes through the source map. The comment of `TestBuildMapsTypstMessages` says that no plain text gives a Typst error; by task 022, U+12000 does with `output.pdf_standard: a-2b` and `fonts.ignore_system: true`.
- d. The emitter replaces U+000B, U+000C, U+0085, U+2028 and U+2029 (`markupSpace` in `internal/emit/escape.go`). Typst counts them as line ends, so without this every later position is wrong. The case "heading after a line separator" of `TestINV_SRC_5` has U+2028, but it checks only the text: its `=` is always escaped and its comparison treats U+2028 as a space. The line count is still not tested.

## Goal

Typst messages are complete and printed once, an empty `--typst-path` never selects another binary, `make golden-update` works, and tests pin the listed behaviours.

## Before starting

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 08, Diagnostics, human format: a message can continue on more lines, up to the location, hint, trace or blank line. Also:
  - the joining text (suggested: one space, because doc 09 prints one line per message);
  - how a continuation line that starts with `error: `, `warning: ` or `= hint: ` is told from a real one (suggested: a header is only the first line of the output or a line after a blank line; a real hint is indented). Check this against real Typst 0.15.1 output;
  - whether hints can continue in the same way;
  - the limit: a message that itself contains a blank line, or a line that looks exactly like a location, hint or trace line, cannot be told apart.
- Doc 08, Diagnostics, Font warnings: `pgm build` reports each family once, never at `build/pgm.typ`. Also:
  - the position (decided by the owner: the first one that maps to a content file, otherwise the prefix `pgm` without a position);
  - the place in the output (suggested: that of the first warning about the family).
- Doc 08, Running Typst, Locate: an empty `--typst-path` counts as given and is unusable (`E-TYPST-MISSING`, no fallback).
- Doc 08, Running Typst, version check: a binary whose version cannot be read is always `E-TYPST-VERSION`, also with `--allow-typst-mismatch`. The code already does this.
- Doc 12, Golden tests: the update command. `go test ./... -update` cannot work while only some packages define the flag (suggested: `make golden-update`).

## Scope

- `internal/typst/diagnostics.go`: joining of message lines
- `internal/cli/typstdiag.go`: one `W-FONT-MISSING` per family
- `internal/typst/locate.go`, `internal/cli/build.go`, `internal/cli/fonts.go`, `internal/cli/doctor.go`: tell an empty `--typst-path` from a missing flag, for all three commands
- `Makefile`: `golden-update`
- Tests in `internal/typst`, `internal/cli` and `internal/emit`; the comment of `TestBuildMapsTypstMessages`
- `spike/001-environment/errors/`: a source file and a recorded sample of a real multi-line message. `TestParseDiagnosticsSamples` needs a case for each `*.human.txt`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- The output of `pgm fonts`, which already gives one warning per family (doc 10)
- Naming the fallback font in `W-FONT-MISSING` (doc 10 says why it is not named)
- Merging repeated messages other than `W-FONT-MISSING`
- Changes to `assets/typst/pgm.typ`
- Other follow-ups of 021, 022 and 023

## Acceptance (each item is a test or a verifiable result)

Multi-line messages:

- [x] The recorded sample of a real multi-line message gives one diagnostic with the whole message, joined as doc 08 says, and the right position. The test fails before the change
- [x] Continuation lines that start with `error: `, `warning: ` and `= hint: ` give what doc 08 says, with no false diagnostic or hint
- [x] A multi-line message is joined correctly when it is followed by a location, by a hint without a location, by a trace frame, by a blank line and by the end of the output; also with CRLF line ends
- [x] Two diagnostics in one output stay two, and all existing samples give the same result as before
- [x] `pgm build` prints a multi-line Typst message on one line

`W-FONT-MISSING`:

- [x] A family reported at two places in `build/pgm.typ` gives one warning, without a position in `build/pgm.typ`. The test fails before the change
- [x] Two missing families give two warnings, in the same order on every run
- [x] A family reported both in `build/pgm.typ` and at a place that maps to a content file gives one warning, at the position doc 08 names
- [x] Other repeated Typst warnings are not merged
- [x] `TestIntegrationMissingFont` checks that real Typst gives exactly one such warning for the family (skipped without Typst)

Empty `--typst-path`:

- [x] `--typst-path ""` and `--typst-path=` give exit code 3 and `E-TYPST-MISSING` with the install hint in `pgm build` and `pgm fonts`, also when a good Typst is in `PATH` and in `$PGM_HOME/bin`; that Typst is not run. The test fails before the change
- [x] `pgm doctor --typst-path ""` prints `typst: not usable` and the remaining lines, and exits with 3
- [x] Without the flag, the search order of all three commands does not change

Golden files:

- [x] `make golden-update` exits with 0 and, on a clean tree, changes no file
- [x] After one golden file of each package that defines `-update` is changed by hand, `make golden-update` restores all of them

Missing tests:

- [x] A trace frame whose code line looks like a frame (`    while x at a.typ:1:2`) gives one trace entry; the test fails with the skip disabled
- [x] `TestVerifyUnusableBinary` runs every case with `allowMismatch` false and true, and checks for `E-TYPST-VERSION` and no warning
- [x] Integration: a character without a glyph (U+12000, `pdf_standard: a-2b`, `ignore_system: true`) gives `E-TYPST-COMPILE` at its Markdown file and line, also when U+2028 stands in an earlier paragraph (skipped without Typst). The comment of `TestBuildMapsTypstMessages` is corrected
- [x] `TestINV_BE_7` covers text with U+000B, U+000C, U+0085, U+2028 and U+2029: with the lines of `body.typ` counted as Typst counts them, later blocks still map to their source line. Without Typst, the test fails when any one of the five is removed from `markupSpace`
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-BE-7, INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: doc 08 (Diagnostics, Multi-line messages) does not say what a blank line is. `ParseDiagnostics` ends a message only at an empty line and keeps a line with only spaces as message text, which matches real Typst 0.15.1 (`panic("a\n   \nb")`). No test pins this: with `strings.TrimSpace(line) == ""` in `internal/typst/diagnostics.go` all tests of `internal/typst` pass. Add the definition and a test case
- [ ] later: `golden-update` in `Makefile` lists the four packages by hand. A new package that defines `-update` is left out without a message, although doc 12 says the target covers the packages that define the flag. Derive the list from the test files, or add a test that compares them
