# 011. Document IR and label table

**Depends on:** 005  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/01-architecture.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Renderer-independent tree for documents with source positions, and the label table.

## Scope

- `internal/ir/`: node types (document, heading, paragraph, inline text/emphasis/strong/underline, list and item, math inline/display, figure, table, caption, footnote, citation, ref, div, directive, code block, raw Typst), positions, walker
- Label table: add, lookup, kinds `sec eq fig tbl sch app lst`, duplicate detection

## Acceptance (each item is a test or a verifiable result)

- [ ] Trees can be built and walked in tests
- [ ] Every node carries file, line, column
- [ ] Duplicate label returns an error naming both positions
- [ ] Label names outside `[a-z0-9_-]+` are rejected

## Invariants covered

INV-SRC-6 (data structure)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
