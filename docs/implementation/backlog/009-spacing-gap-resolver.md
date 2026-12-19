# 009. Spacing gap resolver

**Depends on:** 008, 039, 040  
**Read (design docs):** `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Pure function computing the gap between adjacent blocks.

## Scope

- `style.Gap(a, b)` returns the plain sum `A.after_<rel> + B.before_<rel>` at every boundary, whatever the kinds of A and B (doc 04 Spacing model, D-18); `line_gap` is never part of it
- A helper that returns the gaps for a sequence of block style names

## Acceptance (each item is a test or a verifiable result)

- [ ] `body(after_other=4pt)` then `h1(before_other=18pt)` gives exactly 22pt; `body(after_other=4pt)` then `figure(before_other=18pt)` also gives exactly 22pt (plain sum, D-18)
- [ ] A non-zero `line_gap` on A or B does not change the result of `style.Gap(a, b)`
- [ ] Same style uses `*_same`, different style uses `*_other`; identity is by style name, not property equality
- [ ] Missing values count as 0; negative values are rejected by config validation with `E-CFG-NEGATIVE` (test at config level)
- [ ] A negative `line_gap` is rejected by config validation with `E-CFG-NEGATIVE` (test at config level)
- [ ] First element of a sequence has no leading gap
- [ ] With the base template, style.Gap is greater than 0pt for every ordered pair of built-in styles (table-driven test over all pairs).

## Invariants covered

INV-STY-4, INV-STY-5 (API part)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
