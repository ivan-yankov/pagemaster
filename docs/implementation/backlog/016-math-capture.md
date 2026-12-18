# 016. Math capture

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/07-math-refs-bibliography.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Capture `$...$` and `$$...$$` before emphasis parsing, with labels and the no-number marker.

## Scope

- `internal/md/math.go`

## Acceptance (each item is a test or a verifiable result)

- [ ] Inline and display forms with the whitespace and digit rules
- [ ] `\$` is a literal dollar; `costs $5 and $6` stays text
- [ ] Underscores and asterisks inside math are untouched
- [ ] `$$ x $$ {#eq:a}` registers a label; `{-}` marks unnumbered
- [ ] Display math on one line and across lines

## Invariants covered

INV-SRC-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
