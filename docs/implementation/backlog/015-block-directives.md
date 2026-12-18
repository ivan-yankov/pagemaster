# 015. Block directives

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Parse standalone `{name args}` lines against a registry.

## Scope

- `internal/md/directives.go`: registry (name, argument schema) for pagebreak, continue, toc, lof, lot, bibliography, index, appendix, pages, layout, colbreak
- Disambiguation from attribute sets

## Acceptance (each item is a test or a verifiable result)

- [ ] Each directive parses with valid arguments
- [ ] Unknown directive gives `E-SRC-DIRECTIVE`
- [ ] `{pagebreak odd}` is an error saying 'reserved for future use'
- [ ] `{pages format=roman start=1}` validates format and start
- [ ] `{-}` and `{#a}` on their own line are not directives

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
