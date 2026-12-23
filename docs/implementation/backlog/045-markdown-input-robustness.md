# 045. Markdown input robustness

**Type:** bug  
**Depends on:** 012, 016, 017  
**Read (design docs):** `docs/design/03-source-format.md` (Dialect rules, CommonMark constructs not in the dialect, Elements, Math capture rules, Footnotes, Raw Typst), `docs/design/07-math-refs-bibliography.md` (Math), `docs/design/08-typst-backend.md` (Emission rules, closing `$` of math)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Affected component: `internal/md` (code of tasks 012, 016, 017; found in the Follow-ups of tasks 012, 014, 016, 017 and 018). In the inputs below `\r`, `\n` and `\t` stand for real CR, LF and TAB characters. In part (c) `\$` is a backslash followed by a dollar sign.

(a) CRLF and TAB:

1. `"    - # H\r\n    -\r\n    y\r\n"`
   - Expected: parses like the same input with LF.
   - Actual: `md.Parse` panics in goldmark `parser/list.go`.
   - Related (task 014): after a blank line, `-\r\n` at column 1 stays literal text, while `-\n` is an empty item.
2. Inline code `` "`a\r\nb`" ``
   - Expected: Code text `a b`.
   - Actual: `a\r b`. A line end next to the backticks is not stripped as it is with LF.
3. `` "\t```\n\tx\n\t```\n" ``
   - Expected: CodeBlock text `x\n`.
   - Actual: `   x\n` (three extra spaces).

(b) Constructs outside the dialect change the document silently:

1. `"T\n---"` and `"T\n==="`
   - Expected: one paragraph; the second line is literal text.
   - Actual: a level-2 and a level-1 heading.
2. `"* * *"` and `"- - -"`
   - Expected: a paragraph with that literal text.
   - Actual: three nested lists with empty items.

(c) Math that is not closed inside:

1. A formula with an unclosed `/*` or `"`, for example `$a /* b$` or `$$ "a $$`
   - Expected: an error at the formula.
   - Actual: no error. In Typst the comment or string can swallow the closing `$` and the text after the formula.
2. The hint for a `$` inside a string, for example `$$ "a$b" $$` (`internal/md/math.go`, `converter.mathDisplay`)
   - Expected: a hint that gives the intended output.
   - Actual: it says to write `\$`, but inside a Typst string that prints the backslash too.

## Goal

Every input above parses as doc 03 says or gives an error: no panic, and no silent change of the document.

## Before starting

`doc-keeper` must change doc 03 first. Do not start the task until doc 03 says:

- INV-SRC-8 (code fences): the stripping rule for the content of a fenced block. Suggested, as raw Typst blocks already work: remove from each content line up to as many columns of leading whitespace as the opening fence has inside its container; a TAB counts to the next tab stop, a partly removed TAB leaves spaces, and a line with less indentation loses all of it.
- CommonMark constructs not in the dialect: setext headings (a `===` or `---` line under text) are listed as not recognised.
- The same section and INV-SRC-8: a line of three or more `*` or three or more `-` separated by spaces or tabs is literal text, not list markers. This is an exception to INV-SRC-8. State also:
  - whether such a line continues an open paragraph (suggested: yes, like a `---` line);
  - what it is directly after a list marker (`- * * *`; suggested: the literal text of that item).
- Math capture rules, for an unclosed `/*` or `"` in inline or display math:
  - the error code (suggested: a new code `E-SRC-MATH-DELIMITER`), its position (suggested: the opening `$` or `$$`), its rank against the other math errors (at most one per formula), and what stays in the IR (suggested: the formula as written);
  - how strings and comments are read, as in Typst 0.15.1: escapes inside and outside strings, `//` comments, nested `/* */`, and `"` or `/*` inside a comment or string;
  - that `pgm` ends math at an unescaped `$` also inside a string, so `$"a$b"$` starts with the formula `"a`, which is now this error.
- Math capture rules: how to write a dollar sign next to a string (suggested: outside the string, `"a" \$ "b"`), for the corrected hint.

## Scope

- `internal/md/parse.go`: list wrappers with CRLF; code span line ends; removal of `NewSetextHeadingParser`, `kindPlain` and the setext branch of `converter.block`; spaced `* * *` and `- - -` lines
- `internal/md/fences.go`: content of ordinary code blocks under a TAB-indented fence
- `internal/md/math.go`: check for an unclosed `/*` or `"`, its error code, the hint
- `internal/md/*_test.go`: regression tests

Do not normalise CRLF for the whole source: math and raw Typst keep their line ends (doc 03), and positions must not move.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Everything in task 044: the `:::` whitespace rule, the error for an unclosed code fence, the label message, `config.Suggest`, and its list of parser tests
- Hard line breaks, div class validation, repeated attribute keys
- Protecting the closing `$` from `//` or a trailing backslash: the emitter does it (doc 08)
- Any other check of Typst math syntax

## Acceptance (each item is a test or a verifiable result)

Regression tests; each fails before the fix and passes after:

- [ ] (a) `"    - # H\r\n    -\r\n    y\r\n"` does not panic and gives the same tree and positions as with LF
- [ ] (a) `` "`a\r\nb`" `` gives Code text `a b`
- [ ] (a) `` "\t```\n\tx\n\t```\n" `` gives CodeBlock text `x\n`
- [ ] (b) `"T\n---"` and `"T\n==="` give one paragraph with both lines as text, and no heading
- [ ] (b) `"* * *"` and `"- - -"` give one paragraph with that literal text, and no list
- [ ] (c) An unclosed `/*` and an unclosed `"`, each in inline and in display math, give the doc 03 error at the doc 03 position
- [ ] (c) The hint for `$$ "a$b" $$` does not suggest `\$` inside the string and gives the form from doc 03

Further cases:

- [ ] CRLF gives the same tree and positions as LF for: an empty item after a blank line (`-\r\n`), an empty item after an item that ends with a closed div (the second input in the Follow-ups of task 014), and inline code with a line end next to a backtick. A lone CR inside inline code is kept
- [ ] Fence stripping as doc 03 says: a TAB-indented fence with deeper, less indented and space-indented content, and a TAB-indented fence in a list item and in a div. Raw Typst blocks give the same text as before
- [ ] `---` and `===` after a footnote definition: after `[^1]: a` the line is text of the footnote's paragraph, as for any paragraph; after an empty definition (`[^1]:`) and after `[^1]: - x` it is a separate paragraph. No case gives a heading
- [ ] `* * *` and `- - -` after a paragraph line, after a list item, directly after a list marker and in a blockquote are as doc 03 says. `- - a` and `* a` are still lists
- [ ] Math without the new error: closed strings and comments, `\"` outside a string, `/*` inside a string, `"` inside a comment. An unclosed `/*` or `"` together with another math fault gives one error
- [ ] The comments that call these cases open are updated (`TestDisabledConstructs`, `kindPlain`)
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-7, INV-SRC-8

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
