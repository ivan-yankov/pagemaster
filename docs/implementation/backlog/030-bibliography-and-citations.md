# 030. Bibliography and citations

**Depends on:** 026, 004, 020, 050  
**Read (design docs):** `docs/design/07-math-refs-bibliography.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Citations and the bibliography list.

## Scope

- Emit `[@key]` citations and `{bibliography}`; BibTeX input; one or two citation styles (use Typst built-in style names where possible; if files must be bundled, add `assets/csl/` and update docs 02 first)

## Acceptance (each item is a test or a verifiable result)

- [ ] Citations with several keys render
- [ ] Bibliography appears with localized title and style `bibliography`
- [ ] Cyrillic entries sort acceptably (as found in task 004)
- [ ] Missing key is caught earlier by `check`

## Invariants covered

INV-REF-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
