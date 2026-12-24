# 029. Page layouts, columns, keep rules, lists of figures and tables

**Depends on:** 027, 026, 004, 048  
**Read (design docs):** `docs/design/06-page-layout.md`, `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Remaining layout features.

## Scope

- `{layout name}` named page layouts (landscape), columns for whole document and `.columns`, `{colbreak}`
- `keep_with_next`, `keep_together` from styles: already implemented by 023 in `pm-draw` (now in `pm-block`, which it calls); only the integration test is left, including the keep flags of a heading
- `{lof}`, `{lot}`

## Acceptance (each item is a test or a verifiable result)

- [ ] Landscape layout starts a new page with new size
- [ ] Two columns; figure and display equation behave as decided in task 004
- [ ] A heading with `keep_with_next` never ends a page alone (integration on a crafted document)
- [ ] LOF/LOT entries list captions with numbers

## Invariants covered

INV-PAGE-6, INV-PAGE-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
