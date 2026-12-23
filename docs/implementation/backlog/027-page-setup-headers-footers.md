# 027. Page setup, headers, footers, page numbering

**Depends on:** 023, 004, 048, 049  
**Read (design docs):** `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Page size, margins, header and footer templates, page numbering sections, `{pagebreak}`.

## Scope

- Layout application in library; placeholders `{page} {pages} {title} {author} {date} {chapter}` (`{chapter}` per D-22, doc 06)
- `{pages format=... start=...}` sections
- `{pagebreak}`

## Acceptance (each item is a test or a verifiable result)

- [ ] Named sizes and custom sizes; four margins
- [ ] Unknown placeholder is an error at check time
- [ ] Roman then arabic sections with restart
- [ ] `{pagebreak}` on an already empty page still breaks
- [ ] First page header/footer option

## Invariants covered

INV-PAGE-1, INV-PAGE-2, INV-PAGE-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
