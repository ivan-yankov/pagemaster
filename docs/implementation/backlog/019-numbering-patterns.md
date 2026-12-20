# 019. Numbering patterns and counters

**Depends on:** 006  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Pure logic for number formats, shared by checks, the emitter and golden expectations.

## Scope

- `internal/numbering/`: pattern parser (`{h1}..{h6}`, `{n}`, styles arabic roman roman_lower alpha alpha_upper), formatter, counter state machine with reset rules

## Acceptance (each item is a test or a verifiable result)

- [ ] Patterns from `05-numbering-and-lists.md` format correctly: `1.`, `1.1.`, `I.`, `(2.3)`, appendix numbers
- [ ] Unknown token is an error with position inside the pattern
- [ ] Level k increment resets deeper counters
- [ ] `reset_on: h1` and `never` behave as specified
- [ ] Inside appendix mode the level-1 counter switches
- [ ] Numbering lengths (indent_step, marker_min_width, gap, min_width) are validated and covered by TestINV_CFG_3.

## Invariants covered

INV-NUM-1, INV-NUM-2, INV-NUM-3, INV-NUM-4, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
