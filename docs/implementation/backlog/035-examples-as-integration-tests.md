# 035. Examples as integration tests

**Depends on:** 033, 029, 030, 031, 051, 056  
**Read (design docs):** `docs/design/11-project-layout.md`, `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Rich article and book examples that double as end-to-end tests.

## Scope

- `examples/article/`, `examples/book/` based on `pgm init` output, extended to use every feature
- Integration tests building both (skipped without Typst) and golden tests of generated Typst

## Acceptance (each item is a test or a verifiable result)

- [ ] Both examples build to PDF
- [ ] Extracted text contains expected numbering strings (e.g. `1.1.`, `(2.1)`) when a text-extraction tool is available
- [ ] Golden Typst output stable across two runs (determinism)
- [ ] Two builds of each example give byte-identical PDFs (D-37; skipped without Typst)
- [ ] Every `{...}` directive and every numbering kind appears in at least one example

## Invariants covered

INV-ARCH-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
