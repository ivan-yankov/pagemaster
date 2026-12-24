# 028. Title page, boxes, vertical alignment

**Depends on:** 027, 048  
**Read (design docs):** `docs/design/04-config-and-styles.md`, `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Title page and boxes with valign; abstract; table cell styles.

## Scope

- `.titlepage` box using page body height; no header/footer; counts or not
- `kind: box` styles with border, padding, background, valign
- `abstract` and table header/cell styles with valign

## Acceptance (each item is a test or a verifiable result)

- [ ] Title page content centred vertically when `valign: center`
- [ ] Title page does not consume page 1 unless configured
- [ ] `valign` on a paragraph style is rejected with `E-CFG-VALIGN` (config test)
- [ ] Box padding and border appear in output
- [ ] The gap after `{toc}` is tested with headings inside containers (`lastTOCStyle`, `internal/emit/emit.go`)
- [ ] A test shows which `base` a heading inside a container leaves for the text after the container (doc 05, Layout model)

## Invariants covered

INV-PAGE-4, INV-PAGE-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Open points

- Does a heading inside `.titlepage` get a TOC entry? Doc 06 gives an entry to every heading of the document up to `layout.toc.depth`.
