# 021. Typst runner

**Depends on:** 005, 001  
**Read (design docs):** `docs/design/08-typst-backend.md`, `docs/design/09-cli.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Locate, verify and run Typst, and turn its errors into structured diagnostics.

## Scope

- `internal/typst/`: locate (`--typst-path`, `$PGM_HOME/bin/typst`, `PATH`), version check against the pinned version, invocation with `--root`, `--font-path`, optional flags, diagnostics parser (from task 001 samples)

## Acceptance (each item is a test or a verifiable result)

- [ ] Missing Typst gives exit code 3 with an install hint
- [ ] Version mismatch gives exit code 3; `--allow-typst-mismatch` downgrades to a warning
- [ ] Diagnostics parser returns file, line, column, message, hints for the saved real samples
- [ ] Tests use a fake `typst` script; one integration test with real Typst is skipped when absent

## Invariants covered

INV-ARCH-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
