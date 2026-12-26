# 033. Templates and `pgm init`

**Depends on:** 022, 020, 025, 028, 029, 030, 031, 049, 056, 058, 059  
**Read (design docs):** `docs/design/11-project-layout.md`, `docs/design/09-cli.md`, `docs/design/02-repository-structure.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Create document projects from embedded templates.

## Scope

- `assets/templates/article`, `assets/templates/book` with `layout.yml`, `styles.yml`, `scaffold/` directories
- `internal/scaffold/`, `pgm init <type> [dir]` with flags from design doc 11
- The sample title page has the document title as a paragraph with its own style, not as `# Title`, because a heading in `.titlepage` is numbered and has a TOC entry (D-54)

## Acceptance (each item is a test or a verifiable result)

- [ ] INV-INIT-1..7 each tested
- [ ] A fresh `article` and a fresh `book` project pass `pgm check` and build without edits (build test skipped without Typst)
- [ ] `--dry-run` lists files and writes nothing
- [ ] Same arguments give byte-identical output
- [ ] No file list is hard-coded in Go
- [ ] `internal/config` exports a loader for the built-in template layer (`layout.yml`, `styles.yml`), and `pgm check` works with `template: article` and `template: book`

## Invariants covered

INV-INIT-1 to INV-INIT-7, INV-CLI-4

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
