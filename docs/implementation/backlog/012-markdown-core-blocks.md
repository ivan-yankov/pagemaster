# 012. Markdown core blocks

**Depends on:** 011  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/05-numbering-and-lists.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Parse base Markdown into the IR with the dialect rules.

## Scope

- `internal/md/parse.go`: goldmark setup with the indented-code parser removed
- Paragraphs, headings 1-6, emphasis (`__x__` is underline), nested lists, fenced code, blockquote, positions
- Leading TAB at paragraph start recorded as a flag
- Ordered list start number kept, source delimiter ignored

## Acceptance (each item is a test or a verifiable result)

- [ ] Leading spaces or a tab never create a code block
- [ ] A single leading TAB sets the first-line-indent flag; spaces do not
- [ ] List nesting is read from structure; whitespace indentation does not change the IR
- [ ] `1.` and `1)` give identical IR
- [ ] Positions are correct on a multi-paragraph fixture

## Invariants covered

INV-SRC-1, INV-SRC-2, INV-SRC-3, INV-SRC-4

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
