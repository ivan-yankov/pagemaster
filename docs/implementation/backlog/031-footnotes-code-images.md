# 031. Footnotes, code blocks, images

**Depends on:** 026, 054  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Footnotes, highlighted code blocks, images.

## Scope

- Footnote emission and `footnote` style
- Code blocks with language highlighting in style `code`
- Images: a missing file is an error with a source position; images outside the project directory (possible through D-28). Path resolution and `width` are in 026
- Emit `ir.Code` (inline code span) as inline raw text in the inline code style; decide whether that style is a new built-in text-only style or the text properties of `code`, and record it in doc 04

## Acceptance (each item is a test or a verifiable result)

- [ ] Footnote text appears at page bottom in the footnote style (integration)
- [ ] A footnote in a heading is printed once, at the page of the heading; its TOC entry shows the heading text without the footnote, and the footnote numbers do not shift (doc 06, D-22)
- [ ] Unknown code language falls back to plain with a warning
- [ ] Missing image file is an error with position
- [ ] A content file outside the project that points to an image inside it gives an error, never a wrong image
- [ ] An image path that leads into `build/` gives `E-PRJ-BUILD-PATH`, using the same function as task 054
- [ ] A code block as the first block of a list item: the marker stands alone at `marker_x` and the block follows below at the item's `text_x` (doc 05). Replaces the code case of `TestListItemStartsWithUnsupportedBlock`

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
