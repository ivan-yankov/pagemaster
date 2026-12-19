# 009. Spacing gap resolver

**Depends on:** 008, 039  
**Read (design docs):** `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Pure function computing the gap between adjacent blocks.

## Scope

- `style.Gap(a, b)` and a helper that returns the gaps for a sequence of block style names

## Acceptance (each item is a test or a verifiable result)

- [ ] `body(after_other=4pt)` then `h1(before_other=18pt)` gives 22pt + `h1.line_gap` (both text blocks); a text block followed by a non-text block gets the plain sum (D-18)
- [ ] Same style uses `*_same`, different style uses `*_other`; identity is by style name, not property equality
- [ ] Missing values count as 0; negative values are rejected by config validation (test at config level)
- [ ] First element of a sequence has no leading gap
- [ ] `line_gap` is added only between two text blocks, once, and it is B's `line_gap`

## Invariants covered

INV-STY-4, INV-STY-5 (API part)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
