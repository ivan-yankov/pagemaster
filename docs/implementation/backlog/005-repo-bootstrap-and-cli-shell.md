# 005. Repository bootstrap and CLI shell

**Depends on:** 001  
**Read (design docs):** `docs/design/01-architecture.md`, `docs/design/02-repository-structure.md`, `docs/design/09-cli.md`, `docs/design/12-testing.md`, `docs/design/13-conventions.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

A building Go module with the `pgm` entry point, a command dispatcher, and CI.

## Scope

- `go.mod` (final module path), `cmd/pgm/main.go`, `internal/cli/` (dispatcher, `version`, usage errors)
- `Makefile`, `.github/workflows/ci.yml` (go vet, go test on Linux and macOS)
- `internal/typst/pinned.go` with the pinned Typst version from task 001

## Out of scope

Subcommands other than `version`.

## Acceptance (each item is a test or a verifiable result)

- [x] `go build ./...` and `go vet ./...` pass
- [x] `pgm version` prints tool version and pinned Typst version
- [x] Unknown command prints usage and exits with code 2; no command prints usage
- [x] CI file runs vet and tests on Linux and macOS
- [x] Dispatcher has table-driven unit tests

## Invariants covered

INV-CLI-2

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
