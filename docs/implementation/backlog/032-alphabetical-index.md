# 032. Alphabetical index (optional)

**Depends on:** 026  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Index terms marked inline and an `{index}` directive.

## Scope

- Syntax `[term]{.idx}` handled in the front end; library collects entries; sorted listing with page numbers

## Out of scope

Skip if time is short; it is SHOULD in the requirements (R-STR-6).

## Acceptance (each item is a test or a verifiable result)

- [ ] Terms collected from several files
- [ ] Sorting handles Cyrillic as far as task 004 allows
- [ ] `{index}` without terms gives a warning

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
