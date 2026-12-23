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

- [x] Leading spaces or a tab never create a code block
- [x] A single leading TAB sets the first-line-indent flag; spaces do not
- [x] List nesting is read from structure; whitespace indentation does not change the IR
- [x] `1.` and `1)` give identical IR
- [x] Positions are correct on a multi-paragraph fixture

## Invariants covered

INV-SRC-1, INV-SRC-2, INV-SRC-3, INV-SRC-4

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: INV-SRC-4 broken for mixed delimiters: `1. a\n1) b` gives two `ir.List` nodes, each start=1, so the second item renders `1)` instead of `2)`; the source delimiter changes the rendering without any error (CommonMark list splitting, `internal/md/parse.go` newParser/ListParser). No test covers it. Decide in doc 03 (merge into one list, or report an error) and add a TestINV_SRC_4 case; the same question applies to `-` vs `*` bullets
- [x] (fixed) fix-now: INV-SRC-2/INV-SRC-3 broken for top-level blocks indented by a TAB or 4+ spaces: `\t- a`, `    - a\n    - b`, `\t1. a`, `\t# H`, `\t> q` become a Paragraph with the literal text `- a` / `# H` (with Indent=true for the tab cases) instead of a list, heading or blockquote. Whitespace changes the IR without an error, which contradicts "leading whitespace is not significant" (doc 03, Dialect rules). Untested (the TestINV_SRC_3 "top-level indent" group stops at 3 spaces). Doc 03 must say what happens; then fix `trackingParser.CanAcceptIndentedLine` in `internal/md/parse.go` and add tests
- [x] (fixed) fix-now: doc 03 does not settle how a leading TAB interacts with list continuation. `- item\n\n\tText` makes `Text` a second paragraph of the list item with Indent=false (the list item consumes the tab), so an author who wants an indented paragraph after a list silently gets neither. Meanwhile `> \tx` does set Indent inside a blockquote. Doc 03 INV-SRC-2 and doc 05 INV-NUM-9 need a rule (is a tab paragraph after a list item still in the item? does a tab inside an item set Indent?), followed by tests in `internal/md/inv_test.go`
- [x] (fixed) fix-now: the design docs contradict each other about inline code, and the code follows neither. Docs 04 (Text edges) and 08 (INV-BE-2) style "inline code", while doc 03 Elements has no inline-code row and still says "Base: CommonMark". `internal/md/parse.go` removes the code span parser, so in `` `*x*` `` the `*x*` becomes Emphasis between literal backticks. Decide in doc 03 whether code spans exist (then they need an IR node, a parser and emit support); if they do, it is a new task
- [x] (fixed) fix-now: doc 03 says "Base: CommonMark" but `internal/md/parse.go` newParser also turns off thematic breaks, HTML blocks, raw HTML, links, autolinks and link reference definitions (their source stays literal text). Doc 03 must list the disabled CommonMark constructs and their literal-text behaviour; link/image parsing must come back in task 017 (figures `![..](..)`), and task 017's scope should say so
- [x] (code: reported) new-task: soft and hard line breaks produce the same IR: `a  \nb`, `a\\\nb` and `a\nb` all give Text "a\nb" (`internal/md/parse.go` converter.inline). A hard line break is lost without an error. Needs an IR node (e.g. `ir.LineBreak`), a doc 03 line, and emit support
- [x] (doc applied) later: the position rules (1-based line, byte column, block at its first non-blank char or marker, emphasis at its opening delimiter, a tab paragraph at col 2) exist only in the comment on `TestPositions` (`internal/md/parse_test.go`). Write them into doc 01 (Error policy) or doc 03, including whether columns count bytes or characters (relevant for Cyrillic sources)
- [x] (code: reported) later: setext headings (`text\n===`, `text\n---`) are enabled, but doc 03 Elements lists only `#`..`######`. Either document them or remove `NewSetextHeadingParser` from `internal/md/parse.go`
- [x] (code: reported) later: with the thematic break parser removed, `* * *` and `- - -` parse as three nested empty lists (empty ListItems), not as literal text. Treat them as text or report an error, and add a test
- [x] (doc applied) later: TestINV_SRC_2 has no case for two leading tabs or for space+tab (the code sets no Indent flag for either). Add the cases and state in doc 03 that only exactly one TAB counts
- [x] (doc applied) later: `md.Parse(src, file)` differs from doc 01 stage 3 `md.Parse(files, Resolved)`. Task 018 should align the signature with doc 01, or doc 01 should be updated
- [x] (doc applied) later: fixtures sit in `internal/md/testdata/`, while doc 02 (tree, Placement rules) and docs 12/13 name a top-level `testdata/` (`md/`, `golden/`). `internal/cli` and `internal/project` already set the package-local precedent; update doc 02 to allow package-local testdata
- [x] (doc applied) later: the task changes `internal/ir` (`List.Start`, `ir.Blockquote`) outside its stated Scope (only `internal/md/parse.go` is listed). The change is needed and consistent, but the IR node list in task 011 and the design should record both
- [x] (doc applied) later: the earlier later line asking to state "only exactly one TAB counts" is superseded by D-29 / new INV-SRC-2 (whitespace ending in a TAB sets the flag; two tabs and space+tab are now tested in TestINV_SRC_2); close it without action
- [x] (doc applied) later: doc 03 does not say whether a TAB directly after `>` (`>\tx`) counts as the one optional space of the blockquote marker; untested
- [x] (doc applied) later: doc 03 INV-SRC-8 should state explicitly that an indented list marker interrupts a paragraph (`para\n    - a` opens a list, no lazy continuation) and that an indented line of only backticks/tildes at least as long as the opening fence closes a code block; both now behave so in `internal/md/parse.go` but are untested
- [x] (doc applied) later: doc 03 says inline code is "verbatim" but does not state the normalisation used (CommonMark: one space stripped at each end when both present, line endings become spaces, no escapes or entities decoded); write it down
- [x] (doc applied) later: by INV-SRC-2 a TAB paragraph after a list item always lands inside the item, so an author cannot write a top-level indented paragraph directly after a list; consider documenting this in the user docs (task 037)
- [x] (doc applied) later: the IR does not record tight vs loose lists, so merging a tight and a loose list (INV-SRC-4) is untested and its rendering undefined
- [x] (code: reported) later: untested but verified by a throwaway probe: `\t- a\n\tmore` (lazy continuation), `    > a\n    > b` (one blockquote), `- a\n\n\t- b\n\n\tText`, `> - a\n>\n> \tText`, indented fence content stripping; add them as tests
- [x] (doc applied) later: `internal/ir/walk_test.go` and `internal/ir/node_test.go` were changed outside the stated Scope to cover the new `ir.Blockquote` and `ir.Code`; record `ir.Code` with the other IR additions in task 011 / the design
