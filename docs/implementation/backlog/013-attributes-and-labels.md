# 013. Attributes and labels

**Depends on:** 012  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Attribute sets `{#id .class key=value -}` on the same line as headings, images, display math and table captions.

## Scope

- `internal/md/attrs.go` and attachment to IR nodes; labels registered in the label table

## Acceptance (each item is a test or a verifiable result)

- [ ] Valid and invalid attribute strings table-tested
- [ ] `# Title {#sec:intro}` registers the label with position
- [ ] `-` is recorded as 'unnumbered'
- [ ] Duplicate label is reported with both positions
- [ ] Attributes not at the end of the line are not treated as attributes

## Invariants covered

INV-SRC-6

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
