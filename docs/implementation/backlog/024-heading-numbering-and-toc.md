# 024. Heading numbering and table of contents

**Depends on:** 023, 019, 002, 003, 046, 047, 052  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/06-page-layout.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Numbered headings with hanging layout and `{toc}`.

Until this task is done, a numbered heading prints no number (023), so no release may be made between 023 and 024.

## Scope

- Native headings with numbering functions generated from patterns (or the fallback decided in task 002)
- Number, gap, title layout with measured width; multi-line hanging
- `{toc}` with depth, entry styles `toc_1..3`, title from locale

## Acceptance (each item is a test or a verifiable result)

- [ ] Golden: all heading formats from `05` (flat roman, flat arabic, hierarchical)
- [ ] Level-1 headings have no indent; deeper levels offset by `indent_step`
- [ ] TOC entries show the same numbers as headings (integration test with text extraction when available)
- [ ] TOC title comes from the locale file
- [ ] An unnumbered heading shows no number and does not advance the counters
- [ ] The title of an unnumbered heading starts at the `marker_x` of its level (`gap` and `min_width` do not apply), continuation lines start at the same x, and text under it starts at the `base` of its level

## Invariants covered

INV-BE-4, INV-NUM-6, INV-NUM-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
