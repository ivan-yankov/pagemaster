# 036. `pgm fonts`, `pgm doctor`, `pgm setup typst`

**Depends on:** 021  
**Read (design docs):** `docs/design/10-fonts-and-i18n.md`, `docs/design/09-cli.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Environment commands.

## Scope

- `internal/fonts/` font listing via `typst fonts --variants` with the same `--font-path` and `--ignore-system-fonts` flags as the build (no own scan of OS font directories), and `pgm fonts [dir]` report
- `pgm doctor`: Typst presence and version, fonts dirs, platform
- `pgm setup typst`: download the pinned release and verify its checksum

## Acceptance (each item is a test or a verifiable result)

- [x] `fonts` lists families available to the build and flags missing families used in styles
- [x] `doctor` output is stable and gives exit code 3 on problems
- [x] `setup typst` verifies checksum; mismatch aborts without installing (tested with a local test server)
- [x] Platform-specific code only in `internal/fonts` and `internal/typst`

## Invariants covered

INV-FONT-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: Ctrl-C (SIGINT) during `pgm setup typst` leaves `<home>/bin/.setup-*` behind, and later runs do not remove it (internal/typst/setup.go, `install`: the cleanup is only a `defer`). Doc 08 (Installing Typst) says "The temporary directory is always removed". Reproduced with a stalled download; the old binary is safe. Handle the signal, or limit the sentence in doc 08 to failures that `pgm` reports.
- [x] (doc applied) later: doc 10 (Fonts) does not describe variable fonts. `pgm fonts` prints ranges (`normal 400-700 100% <path>`), sorts by the start of the range, and shows a font with an italic or slant axis once, under the style of the axis default, so its italic is not visible in the list (internal/fonts/parse.go, `styleOf`). Add this to doc 10.
- [x] (code: reported) later: `pgm setup typst` prints nothing until the download ends, and a stalled download fails only after 15 minutes (`downloadTimeout`, internal/typst/setup.go). Print a line before the download or use a shorter limit for a stalled connection; doc 08 does not mention the limit.
- [x] (doc applied) later: docs/implementation/workflow.bg.md, line 37, tells the owner to install the pinned Typst by hand or with cargo; it does not mention `pgm setup typst` or the default home `~/.pgm`.
- [x] (code: reported) later: closing the terminal (SIGHUP) or `kill -9` during `pgm setup typst` still leaves `<home>/bin/.setup-*` behind, and later runs do not remove it. Handle SIGHUP like SIGINT, and remove old `.setup-*` directories at the next start (internal/cli/setup.go, internal/typst/setup.go).
- [x] (code: reported) later: the "tar with a child" case of `TestSetupInterrupted` leaves one `sleep 60` process per run, which ends by itself within a minute (internal/cli/setup_interrupt_test.go).
