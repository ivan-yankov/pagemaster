# 026. Equations, figures, tables, appendices, references

**Depends on:** 024, 020, 016, 017, 046, 047, 048  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/07-math-refs-bibliography.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Numbered display equations, captioned figures and tables, appendices, cross-references.

## Scope

- Display equation centred, number at the right margin, optional label, `{-}`
- Figure/table/scheme counters, captions with localized label and `caption_sep`
- `{appendix}` switch; `{@label}` references using `refs.<kind>` formats
- Heading labels attached to the native heading element (doc 08 INV-BE-4); 023 accepts them without emitting them

## Acceptance (each item is a test or a verifiable result)

- [ ] Golden and integration: `({h1}.{n})` and `({n})` equation formats
- [ ] Unnumbered equation has no number and does not advance the counter
- [ ] References show the displayed number, enclosure included once
- [ ] Labelled and unlabelled equations both numbered; only labelled ones referenceable
- [ ] Appendix numbering and dependent counters
- [ ] No element reset is emitted before an unnumbered level-1 heading
- [ ] A display equation, figure or table as the first block of a list item: the marker stands alone at `marker_x` and the block follows below at the item's `text_x` (doc 05). Replaces the display math and figure cases of `TestListItemStartsWithUnsupportedBlock`

## Invariants covered

INV-REF-1, INV-REF-2, INV-REF-4, INV-NUM-4, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
