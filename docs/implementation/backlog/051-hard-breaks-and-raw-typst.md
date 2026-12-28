# 051. Hard line breaks and raw Typst output

**Type:** change  
**Depends on:** 012, 017, 022, 025, 028, 057  
**Read (design docs):** `docs/design/03-source-format.md` (Dialect rules, Elements, Math capture rules, Citations, Raw Typst), `docs/design/08-typst-backend.md` (Generated files, Emission rules, Diagnostics), `docs/design/09-cli.md`, `docs/design/01-architecture.md` (Dependency rules, Stages and contracts, Error policy), `docs/design/04-config-and-styles.md` (Spacing model), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Follow-ups of tasks 012 and 017. In the inputs below `\n` is a real line feed and `\\` is one backslash.

1. Hard line breaks are lost (`internal/md/parse.go`, `converter.inline`; task 012).
   - Reproduce: parse `"a  \nb"` (two trailing spaces) and `"a\\\nb"` (a backslash before the line end).
   - Expected: a hard line break between `a` and `b`, as in CommonMark.
   - Actual: both give the Text `a\nb`, the same as the soft break `"a\nb"`. There is no error.
2. Raw Typst never reaches the PDF. `internal/md` parses a `{=typst}` block to `ir.RawTypst` (task 017), but no task emits it.
3. Doc 03 (Elements) says raw Typst is "off with `--no-raw`". Doc 09 does not list the flag, no doc says what it does to a raw block, and no task implements it.

## Goal

A hard line break in the source is a line break in the PDF. A raw Typst block reaches Typst unchanged, and `--no-raw` turns raw blocks off as doc 09 says.

## Before starting

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 03, hard line breaks:
  - the two forms: two or more spaces, or one backslash, directly before a line end inside a paragraph. A single trailing space is a soft break. State what a trailing TAB does.
  - at the end of a paragraph neither form is a break (suggested, as in CommonMark: trailing spaces are dropped, a backslash is literal text)
  - inside inline code, inline math and citations the line end follows the rules of that element and is never a hard break
  - the position of the node (suggested: the first of the trailing spaces, or the backslash)
- Doc 03, Raw Typst: the effect of `--no-raw`, with a link to doc 09.
- Doc 09: the `--no-raw` flag. To decide:
  - which commands take it (suggested: `pgm build` and `pgm check`, so both give the same result)
  - its effect (suggested: every raw block is an error at its opening fence, exit code 1; leaving the block out would silently change the document)
  - the error code (suggested: a new code `E-SRC-RAW-DISABLED`, because `E-SRC-RAW` means a malformed block)
- Doc 01: the new IR node in stage 3 (suggested: `LineBreak`), and the stage that makes the `--no-raw` check. `md` and `emit` must keep their contracts.
- Doc 08, Emission rules:
  - how a hard line break is emitted. The form must not depend on the text after it: in Typst, `#linebreak()` directly followed by `[` or `(` could read that text as arguments.
  - how a raw block is emitted, and whether its `#set`, `#show` and `#let` rules reach the text after it (to decide: isolated in a scope, or in effect for the rest of the document)
  - that the source map maps every line of a raw block to its own source line
- Doc 04 or doc 08: the space around a raw block. It has no style, so `style.Gap(a, b)` is not defined for it (INV-BE-3).

## Scope

- `internal/ir/node.go`, `internal/ir/walk.go`: the line break node, with tests
- `internal/md/parse.go`: `converter.inline` returns the node for a hard break; soft breaks stay as they are
- `internal/md/*_test.go`: tests, and the dump helper in `internal/md/helpers_test.go`
- `internal/emit/` and, if needed, `assets/typst/pgm.typ`: output of the line break node and of `ir.RawTypst`, and its source map lines
- `internal/cli/`: the `--no-raw` flag on the commands that doc 09 names, with their usage text
- The `--no-raw` check, in the package that doc 01 names

If task 023 is already done, the gaps around a raw block follow the new rule in this task too. If not, only the rule is written down, and 023 applies it with the other gaps.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- The syntax and the errors of raw blocks (`E-SRC-RAW`, task 017); inline raw Typst
- The error for an unclosed ordinary code fence (task 044) and CRLF in inline code (task 045)
- Emitting code blocks and inline code (task 031)
- A key in `pgm.yml` that turns raw blocks off
- User documentation (task 037) and the examples (task 035)

## Acceptance (each item is a test or a verifiable result)

Hard line breaks:

- [x] `"a  \nb"` and `"a\\\nb"` each give Text `a`, the line break node, Text `b`, with the positions of doc 03. The test fails before the change
- [x] `"a\nb"` and `"a \nb"` give no line break node, and their IR is the same as before
- [x] Three or more trailing spaces give one break; CRLF gives the same nodes and positions as LF, for both forms
- [x] A break is kept inside emphasis, bold and underline, after inline code and inline math at the line end, and in a list item, a blockquote, a div and a footnote definition
- [x] Trailing spaces and a trailing backslash on the last line of a paragraph give what doc 03 says; `"a\\\\\nb"` (two backslashes) is a literal backslash and a soft break
- [x] A line end inside inline code, inline math or a citation gives no line break node
- [x] `ir.Walk` visits the new node and ignores a nil one
- [x] Golden test: both forms give the same Typst output. Text after the break that starts with `(`, `[`, `.`, `;` or `#` is still printed as text

Raw Typst:

- [x] Golden test: the text of a raw block is in `body.typ` unchanged, not escaped, at the top level and in a list item, a blockquote and a div; an empty block is valid
- [x] The text around a raw block is still escaped, and `#set` or `#let` inside the block affects the text after it as doc 08 says
- [x] A Typst error on the second or a later line of a raw block is reported at that line of the Markdown file (skipped without Typst)

`--no-raw`:

- [x] With the flag, a document with two raw blocks gives what doc 09 says for each block, at the position of its opening fence, in source order, with the exit code of doc 09; this includes blocks in containers and in a later content file
- [x] Without the flag the same document gives no error; with the flag a document without raw blocks is not affected
- [x] The flag works on every command that doc 09 names and is in its usage text; on `pgm check` it never runs Typst

Integration:

- [x] A document with both break forms and a raw block builds to a PDF (skipped without Typst); the text before and after each break is on separate lines when a text-extraction tool is available
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-5, INV-BE-1, INV-BE-7, INV-CLI-1, INV-CLI-2

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Open points

- The golden test of a raw block in a blockquote also needs block quote output (task 057); until then a block quote is `E-EMIT-UNSUPPORTED`.
- A heading written in raw Typst is unknown to Go, so the gap after `{toc}` can be wrong: Go chooses it from the style of the last entry it knows (doc 08 INV-BE-3).

## Follow-ups

- [x] (fixed) fix-now: docs 03 (Raw Typst: "in source order over all content files") and 09 ("All blocks are reported, in source order") contradict the output of `pgm check` and `pgm build`. `resolve.Check` returns document order, but `SortDiagnostics` (`internal/cli/diag.go:97`) sorts by file name: with `content: [z.md, a.md]` the error in `a.md` is printed before the one in `z.md`. `TestNoRaw` in `internal/cli/raw_test.go` avoids the case with file names in ascending order. Correct the docs (all messages of the checks are sorted by file name, line and column), or change the sort for all messages; then test content files that are not in name order
- [x] (fixed) fix-now: doc 06 INV-PAGE-3 and Page layouts say that `{pages}` and `{layout}` give no blank page at the start of the document, but a raw block that prints nothing makes the page count as used (`rawTypst` in `internal/emit/emit.go` calls `boundary`/`ended`, which set `pageUsed`). A document that starts with a raw block `#counter(page).update(1)`, then `{pages format=arabic start=1}` and text, has 2 pages, the first one blank. Go cannot know what the block prints, so doc 06 needs the exception (a raw block always counts as content of the page), with a test
- [ ] later: docs 04 and 08 do not say that a raw block has no keep flags: the block after it is not "directly after a block with `keep_with_next`", also when `body` sets that flag (`b.afterKept = false` in `rawTypst`, `internal/emit/emit.go`). The behaviour is reasonable, because the raw block is not sticky, but no test fails without that line. Write the rule down and add a case. Known limit to mention there: a heading keeps with the raw block, so if the block prints nothing, the heading can stay alone at the bottom of a page (seen with a following paragraph that has a footnote)
- [ ] later: doc 04 (Spacing model) does not say what is printed around a raw block that prints nothing: the two weak `v` collapse to the larger one, not to their sum (Typst 0.15.1: 6pt and 20pt give 20pt). Docs 04 and 08 do not claim the sum, but "it is a neighbour" can be read that way. Add one sentence
- [ ] later: doc 03 (Hard line breaks) does not say what happens to a TAB before the line end. The code drops it, before a hard break (`a`, TAB, two spaces) and before a soft break; `TestHardBreak` pins this. Add it to the doc
- [ ] later: no test runs the path of an emit error through `pgm build` any more, because `TestBuildUnsupportedContent` was removed (no Markdown input gives `E-EMIT-UNSUPPORTED` now). The error itself is still tested by `TestINV_BE_8` and `TestNotEmittedYet` in `internal/emit`; not tested are exit code 1, the printed messages in document order, and that the build stops before it locates Typst (doc 08 INV-BE-8; the `emit.Typst` error branch in `internal/cli/build.go:68` has no coverage). A test needs a way to put an unknown node into the checked document
- [ ] new-task: `firstStyle` (`internal/emit/div.go`) has no case for `ir.CodeBlock`, so the gap before a `.columns` div that starts with a code block uses the style of the paragraphs instead of `code` (6pt instead of 12pt with the default styles), against doc 04, Spacing model (D-55). Older than this task. Add the case and a test that goes through every block type
- [ ] later: doc 03 (Context checks) says "Errors are reported in the order of their positions in the document". This is true for the result of `resolve.Check`, but `pgm` prints them sorted by file name (doc 09, Error format). Refer to doc 09 there. The acceptance item for `--no-raw` in this file also says "in source order", which holds for the printed output only inside one file
- [ ] later: a `.titlepage` div after a raw block that prints nothing also starts a new page (`freshPage` in `internal/emit/div.go`), as doc 06 (Title page) now says. `TestINV_PAGE_3_RawTypst` covers only `{pages}` and `{layout}`; add this case
