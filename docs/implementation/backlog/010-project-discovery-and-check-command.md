# 010. Project discovery and `pgm check` (config)

**Depends on:** 007, 009  
**Read (design docs):** `docs/design/09-cli.md`, `docs/design/11-project-layout.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Find and load a document project and validate it from the command line.

## Scope

- `internal/project/`: locate `pgm.yml`, content order, template, language, bibliography path
- `pgm check [dir]` validates config and that referenced files exist
- `internal/cli/diag.go`: standard error format and exit codes

## Acceptance (each item is a test or a verifiable result)

- [ ] Fixture projects: valid (exit 0), config errors (exit 1), wrong usage (exit 2)
- [ ] Messages follow `file:line:col: error CODE: text` and are deterministic in content and order
- [ ] `check` never invokes Typst
- [ ] Missing content file is reported with the line of `content:` in `pgm.yml`

## Invariants covered

INV-CLI-1, INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
