# 051. Hard line breaks and raw Typst output

**Type:** change  
**Depends on:** 012, 017, 022, 025, 028  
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

- [ ] `"a  \nb"` and `"a\\\nb"` each give Text `a`, the line break node, Text `b`, with the positions of doc 03. The test fails before the change
- [ ] `"a\nb"` and `"a \nb"` give no line break node, and their IR is the same as before
- [ ] Three or more trailing spaces give one break; CRLF gives the same nodes and positions as LF, for both forms
- [ ] A break is kept inside emphasis, bold and underline, after inline code and inline math at the line end, and in a list item, a blockquote, a div and a footnote definition
- [ ] Trailing spaces and a trailing backslash on the last line of a paragraph give what doc 03 says; `"a\\\\\nb"` (two backslashes) is a literal backslash and a soft break
- [ ] A line end inside inline code, inline math or a citation gives no line break node
- [ ] `ir.Walk` visits the new node and ignores a nil one
- [ ] Golden test: both forms give the same Typst output. Text after the break that starts with `(`, `[`, `.`, `;` or `#` is still printed as text

Raw Typst:

- [ ] Golden test: the text of a raw block is in `body.typ` unchanged, not escaped, at the top level and in a list item, a blockquote and a div; an empty block is valid
- [ ] The text around a raw block is still escaped, and `#set` or `#let` inside the block affects the text after it as doc 08 says
- [ ] A Typst error on the second or a later line of a raw block is reported at that line of the Markdown file (skipped without Typst)

`--no-raw`:

- [ ] With the flag, a document with two raw blocks gives what doc 09 says for each block, at the position of its opening fence, in source order, with the exit code of doc 09; this includes blocks in containers and in a later content file
- [ ] Without the flag the same document gives no error; with the flag a document without raw blocks is not affected
- [ ] The flag works on every command that doc 09 names and is in its usage text; on `pgm check` it never runs Typst

Integration:

- [ ] A document with both break forms and a raw block builds to a PDF (skipped without Typst); the text before and after each break is on separate lines when a text-extraction tool is available
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-5, INV-BE-1, INV-BE-7, INV-CLI-1, INV-CLI-2

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Open points

- The golden test of a raw block in a blockquote also needs block quote output. No task has it yet; until then a block quote is `E-EMIT-UNSUPPORTED`.
- A heading written in raw Typst is unknown to Go, so the gap after `{toc}` can be wrong: Go chooses it from the style of the last entry it knows (doc 08 INV-BE-3).

## Follow-ups
