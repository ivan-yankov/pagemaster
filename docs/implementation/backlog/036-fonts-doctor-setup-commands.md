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

- [ ] `fonts` lists families available to the build and flags missing families used in styles
- [ ] `doctor` output is stable and gives exit code 3 on problems
- [ ] `setup typst` verifies checksum; mismatch aborts without installing (tested with a local test server)
- [ ] Platform-specific code only in `internal/fonts` and `internal/typst`

## Invariants covered

INV-FONT-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
