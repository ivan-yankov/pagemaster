# 044. Source front end cleanup

**Type:** change  
**Depends on:** 006, 011, 012, 014, 017, 020  
**Read (design docs):** `docs/design/03-source-format.md` (Dialect rules, Elements, Fenced divs, Labels, Raw Typst), `docs/design/01-architecture.md` (Error policy), `docs/design/04-config-and-styles.md` (INV-CFG-1)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Open follow-ups of milestone C (tasks 012, 014, 017, 020):

1. Duplicate-label message (`internal/ir/labels.go`, `Labels.Add`; task 011). The message repeats the position that the error already carries.
   - Reproduce: `# A {#sec:x}` on line 1 and `# B {#sec:x}` on line 3 of `a.md`.
   - Expected: `a.md:3:1: error E-SRC-LABEL-DUPLICATE: duplicate label "sec:x", first defined at a.md:1:1 ...`
   - Actual: `... duplicate label "sec:x" at a.md:3:1, first defined at a.md:1:1 ...`
2. Whitespace around `:::` fences (`internal/md/divs.go`; task 014). After the colons any Unicode whitespace is trimmed (`bytes.TrimSpace`, `strings.TrimSpace`); before them only spaces and tabs count.
   - Reproduce: an open div followed by the line `:::` + U+00A0.
   - Expected: only spaces and tabs are whitespace on both sides, so U+00A0 is "anything else after the colons": `E-SRC-DIV-SYNTAX`.
   - Actual: the line closes the div without an error.
3. Unclosed ordinary code fence (`internal/md/fences.go`, `converter.fenced`; tasks 012, 017). It silently takes in the rest of its container or file, while an unclosed raw block is `E-SRC-RAW`.
   - Reproduce: a file with the lines "```" and `a`, and no closing fence.
   - Expected: an error at the opening fence.
   - Actual: no error. `TestRawTypstUnclosed`, case "plain code may stay open", pins this.
4. `config.Suggest` (`internal/config/suggest.go`; task 006). It allows two edits however short the word is, and measures the word in bytes, so a Cyrillic word counts double.
   - Reproduce: `Suggest("no", []string{"p"})`.
   - Expected: `""`.
   - Actual: `"p"`.
5. Parser behaviour listed as untested in the Follow-ups of tasks 012 and 014 still has no tests.

## Goal

Remove these inconsistencies from the source front end before the emitter (task 022) builds on it, and pin the untested parser behaviour with tests.

## Before starting

`doc-keeper` must change doc 03 first. Do not start the task until doc 03 says:
- Fenced divs: only spaces and tabs are whitespace before and after the colons and after the attribute set. Any other character, for example U+00A0, after the colons is `E-SRC-DIV-SYNTAX`; before the colons it makes the line ordinary text. The line end (LF or CRLF) is not part of the line.
- Elements or a section on code blocks: a code block still open at the end of its container or content file is an error at its opening fence, with its code (suggested: `E-SRC-CODE-UNCLOSED`) and what stays in the IR (suggested: the code block with its content).
- Whether an unclosed block with an invalid info string (`{=latex}`) gives only `E-SRC-RAW` (today's behaviour, pinned by `TestRawTypstInfo`) or also the new error.

## Scope

- `internal/ir/labels.go`: message of `CodeLabelDuplicate` and the doc comment of `Add`; `internal/ir/labels_test.go`
- `internal/md/divs.go`: trimming in `divParser.Open` and `parseDivAttrs`; `internal/md/divs_test.go`
- `internal/md/fences.go`: new error code and the check in `converter.fenced`; `internal/md/raw_test.go` (replace the case "plain code may stay open"), `internal/md/parse_test.go`
- `internal/config/suggest.go`: the limit; new `internal/config/suggest_test.go`. Limit by the length of the unknown word in characters (runes): 1-2 characters no edits, 3-5 one edit, 6-8 two, 9 or more a third of the length (as today)
- `internal/md/*_test.go`: the parser tests listed under Acceptance

If a listed parser test fails on the current code, compare it with doc 03. Fix a small fault in `internal/md`; report anything larger as a follow-up. Do not change the expected result to fit the code.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Other open follow-ups of milestone C, which need their own decision or task: hard line breaks, setext headings, `* * *` as nested lists (012); the CRLF panic with empty list markers, the TAB-indented code fence that does not strip its TAB, div class validation, repeated attribute keys (014); CRLF in inline code (017)
- Tests that would pin the behaviour of those open items
- The definition of whitespace for elements other than div fences

## Acceptance (each item is a test or a verifiable result)

Changes:

- [x] The `Message` of `E-SRC-LABEL-DUPLICATE` names the label and the first definition, and does not contain the position of the repeat; the error still carries that position (`File`, `Line`, `Col`). The test fails before the change
- [x] `:::` + U+00A0 and `::: {.a}` + U+00A0 are `E-SRC-DIV-SYNTAX` at the fence; U+00A0 + `::: {.a}` stays paragraph text. Spaces, tabs and a CRLF line end around a fence are still accepted
- [x] An unclosed ordinary code fence is the doc 03 error at its opening fence: at the end of the file, of a list item, of a blockquote, with only the opening line, and with a closing line that is too short or uses the other fence character. The IR is as doc 03 says
- [x] An unclosed raw block still gives only `E-SRC-RAW`; an unclosed block with an invalid info string gives what doc 03 says; a closed code block gives no error
- [x] `config.Suggest`: table test with words just below and at each length limit; `no` does not suggest `p`; a Cyrillic word is measured in characters; `titel` still suggests `title`. Existing did-you-mean tests stay green

Parser tests from the Follow-ups of task 012:

- [x] `\t- a\n\tmore`: one item with one paragraph (lazy continuation)
- [x] `    > a\n    > b`: one blockquote with one paragraph
- [x] `- a\n\n\t- b\n\n\tText`: `b` is a nested list in item `a`, and `Text` is a paragraph of item `a` with the indent flag
- [x] `> - a\n>\n> \tText`: `Text` is a paragraph of the item inside the blockquote, with the indent flag
- [x] Content of an ordinary code fence indented by spaces loses the fence's own indentation and keeps the rest
- [x] `>\tx`: a blockquote paragraph with the indent flag, like `> \tx` (INV-SRC-2)
- [x] `para\n    - a`: a paragraph and a list, no lazy continuation (INV-SRC-8)
- [x] An indented closing line (four spaces, and a TAB), at least as long as the opening fence, closes an unindented code block (INV-SRC-8)
- [x] A tight list followed by a loose list of the same kind is one list (INV-SRC-4)

Parser tests from the Follow-ups of task 014:

- [x] Error order: `ParseWithLabels` returns errors by position when a label error stands before a div error in the source. The test compares the unsorted result (the helper `divErrors` sorts) and fails if the sort in `internal/md/attrs.go` is removed
- [x] CRLF sources with divs: valid, nested, unclosed and unopened divs give the same tree, errors and positions as with LF
- [x] A `---` or `===` line directly after an opening or a closing fence is paragraph text and makes no heading
- [x] An unclosed code fence inside a div: the `:::` after it is code, so both the div and the code block are reported, each at its opening fence
- [x] A div inside a list inside a blockquote: correct tree, no errors
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-2, INV-SRC-4, INV-SRC-6, INV-SRC-8, INV-CFG-1 (did-you-mean hint)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] new-task: whitespace after a closing code fence is not defined, and the code contradicts doc 03. `fence.closedBy` (`internal/md/fences.go:56`) uses `util.IsBlank`, so "```\na\n```" + a lone CR at the end of the file, or a closing line ending in CR CR LF, closes the block without an error (raw Typst blocks too). Doc 03 calls a lone CR an ordinary character, and INV-SRC-8 says a closing line has "only backticks or tildes", which does not even allow the accepted trailing spaces. Pre-existing and out of scope here (whitespace of elements other than div fences). Decide the rule in doc 03, also for the other uses of `util.IsBlank` (`math.go:107`, `parse.go:288`, `footnotes.go:55`), then fix and test
- [ ] later: `parseDivAttrs` (`internal/md/divs.go:178`) prints the source text with `%s` in "is not a valid attribute set", so a control character reaches the terminal (`::: {a` + ESC + `[31m}` prints a raw ESC). Use `%q` like the neighbouring messages. Pre-existing
- [ ] later: no test pins the `divSpace` trimming in `parseDivAttrs` (`internal/md/divs.go:174`): with `strings.TrimSpace` put back, all tests pass. Only the message changes (`::: {.a}` + U+00A0 is then "not a valid attribute set" instead of "unexpected "\u00a0" after the attribute set"); the code and position stay right. Check the message in `TestDivWhitespace`
- [ ] later: doc 03 (Footnotes) has no example of a code fence on a definition line. "[^a]: ```" gives `E-SRC-FOOTNOTE` at the `[` and `E-SRC-CODE-UNCLOSED` at the fence, which follows from "A block opened on a definition line ends with that line" and "Errors inside the content of a definition are reported", but a reader may take "At most one error is reported per definition" to exclude it. Add a sentence; `TestFootnoteNotParagraph` already pins the behaviour
