# 020. Semantic checks and `pgm check` (document)

**Depends on:** 017, 018, 019, 009  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/07-math-refs-bibliography.md`, `docs/design/09-cli.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Validate the whole document before any rendering.

## Scope

- `internal/resolve/`: label existence and kind, citation keys against the `.bib` file (key extraction only), `{continue}` resolution with scope history, appendix state
- Wire into `pgm check`

## Acceptance (each item is a test or a verifiable result)

- [ ] Unknown label, wrong kind, duplicate label give errors with positions and did-you-mean hints
- [ ] Missing citation key is an error; unused entry is a warning
- [ ] `{continue}` continues the previous ordered list at the same depth in the same scope; without predecessor gives `E-NUM-CONTINUE`
- [ ] A heading of level <= scope level clears list history
- [ ] `--strict` turns warnings into errors
- [ ] `pgm check` parses the content files and prints their source errors as errors and front matter warnings as warnings

## Invariants covered

INV-REF-3, INV-REF-5, INV-NUM-11, INV-NUM-12

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
