# 021. Typst runner

**Depends on:** 005, 001  
**Read (design docs):** `docs/design/08-typst-backend.md`, `docs/design/09-cli.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Locate, verify and run Typst, and turn its errors into structured diagnostics.

## Scope

- `internal/typst/`: locate (`--typst-path`, `$PGM_HOME/bin/typst`, `PATH`), version check against the pinned version, invocation with `--root`, `--font-path`, optional flags, diagnostics parser (from task 001 samples)

## Acceptance (each item is a test or a verifiable result)

- [x] Missing Typst: `Locate` returns an `*EnvError` with code `E-TYPST-MISSING` and an install hint (exit code 3 is checked in task 022)
- [x] Version mismatch: `Verify` returns an `*EnvError` with code `E-TYPST-VERSION`; with `allowMismatch` it returns a warning with code `W-TYPST-VERSION` and no error (exit code and flags are checked in task 022)
- [x] Diagnostics parser returns file, line, column, message, hints for the saved real samples
- [x] Tests use a fake `typst` script; one integration test with real Typst is skipped when absent

## Invariants covered

INV-ARCH-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: acceptance items 1 and 2 say "gives exit code 3", but nothing maps `*typst.EnvError` to `cli.ExitEnv` and no `--typst-path` / `--allow-typst-mismatch` flag exists; the tests check only the error type. The mapping is outside this Scope (`internal/typst/`) and no command runs Typst before 022. Reword both items to "returns `*EnvError`" / "`Verify` with `allowMismatch` returns a warning", and add to the acceptance of task 022: `pgm build` exits 3 with the install hint for missing and wrong-version Typst, and both flags work (022 must also read doc 09).
- [x] (fixed) fix-now: `Verify` with `allowMismatch` returns the warning with code `E-TYPST-VERSION` (internal/typst/verify.go:24-27); docs 13 and 09 require a `W-` code for warnings. Use a `W-` code (e.g. `W-TYPST-VERSION`) and check it in `TestVerifyVersion`, which does not check the warning's code today.
- [x] (fixed) fix-now: INV-ARCH-1 (doc 01) does not hold for the PDF: Typst 0.15.1 writes the current time to CreationDate/ModDate/XMP and derives the document ID from it, so two builds of the same input differ; an inherited `SOURCE_DATE_EPOCH` also changes the output, because `withoutTypstVars` (internal/typst/compile.go:85) drops only `TYPST_*`, and `TestINV_ARCH_1` does not test either case. Doc 08 (Running Typst) must first decide the date source (a fixed `--creation-timestamp`, or `set document(date: none)`, which gave identical files) or doc 01 must state the exception; then fix the runner and extend the test.
- [x] (doc applied) later: docs omit parts of the runner (the codes and `--allow-typst-mismatch` were documented in the fix round): doc 08 (Running Typst) does not say that `TYPST_*` variables are removed, that Typst runs in the project root, or that an unusable `--typst-path` is an error without fallback.
- [x] (code: reported) later: a Typst message with a line break (`panic("a\nb")`) is printed over several lines; `ParseDiagnostics` (internal/typst/diagnostics.go:57) keeps only the first in `Message`, and a continuation line that starts with `error: ` or `= hint: ` becomes a false diagnostic or hint. The full text stays in `CompileError.Stderr`. Doc 08 (Diagnostics) describes only a one-line header; extend it, then join the lines up to the location, hint, trace or blank line.
- [x] (code: reported) later: no test covers skipping the code line after a trace frame (internal/typst/diagnostics.go:71-74): with the skip disabled all tests still pass. Add a case whose code line looks like a frame (`    while x at a.typ:1:2`).
- [x] (code: reported) later: no test covers `Verify` with `allowMismatch` on a binary whose version cannot be read (it stays an error, internal/typst/verify.go); `TestVerifyUnusableBinary` uses only `allowMismatch = false` and does not check the code. Doc 08 does not state this rule.
- [x] (doc applied) later: doc 03 (front matter keys) says `date` is used for PDF metadata, but by D-37 the author's `date` never reaches it. Task 049 already plans to rewrite that sentence; its `set document` must not set `date`.
- [x] (doc applied) later: extend the determinism check of task 035 to the PDF bytes of the examples, and let task 038 run real Typst once per allowed `pdf_standard` value (D-37 was checked by hand on Linux only, without a PDF/A validator).
- [x] (doc applied) later: `docs/user/en/cli.md` line 5 links to itself (`../en/cli.md`) as the other language; it should be `../bg/cli.md` (unrelated to this task).
