# 017. Figures, tables, footnotes, citations, cross-references

**Depends on:** 013, 016  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/07-math-refs-bibliography.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Remaining inline and block syntax.

## Scope

- Image figures with attributes (width), pipe tables with column alignment and caption line `: Caption {#tbl:x}`
- Footnotes `[^id]`, citations `[@a; @b]`, cross-references `{@label}`
- Raw Typst fenced block with info string `{=typst}`
- Re-enable goldmark link/image parsing only for `![Caption](path){attrs}` as a figure; links stay disabled; an image inside running text is an error (code named in doc 03)

## Acceptance (each item is a test or a verifiable result)

- [ ] Each construct parses into the right IR node with positions
- [ ] Table without caption is valid
- [ ] Citation list with several keys
- [ ] `{@eq:energy}` parsed as a reference node, not text
- [ ] Raw Typst block is kept verbatim

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
