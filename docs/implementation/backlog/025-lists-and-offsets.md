# 025. Lists and offsets

**Depends on:** 024, 020, 003, 046  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Ordered and bullet lists with the normative offsets and hanging indent.

## Scope

- `pm-item`: marker, `marker_min_width`, `gap`, `indent_step`, `scope_indent`, tab first-line indent
- Bullet cycle, ordered patterns per level, `{continue}` from checks

## Acceptance (each item is a test or a verifiable result)

- [ ] Golden output for the normative example in `requirements.en.md` section 4, from both source variants (indented and not): identical output
- [ ] Body text under a numbered scope starts at the scope offset; a leading TAB adds `tab_size`
- [ ] All offsets in length units; same result with a monospace font style
- [ ] Widest marker in a level aligns the level's texts; a marker wider than `marker_min_width` widens the whole level (no warning, D-19)
- [ ] An item whose body starts with a block (display equation, nested list, figure): the marker stands alone on its own line at `marker_x` and the block follows below at the item's `text_x` (a nested list keeps its own `marker_x`); not verified in spike 003
- [ ] `{continue}` continues numbering across intermediate text

## Invariants covered

INV-BE-5, INV-NUM-6 to INV-NUM-12

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
