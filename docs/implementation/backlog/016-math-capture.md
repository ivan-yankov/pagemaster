# 016. Math capture

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/07-math-refs-bibliography.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Capture `$...$` and `$$...$$` before emphasis parsing, with labels and the no-number marker.

## Scope

- `internal/md/math.go`

## Acceptance (each item is a test or a verifiable result)

- [x] Inline and display forms with the whitespace and digit rules
- [x] `\$` is a literal dollar; `costs $5 and $6` stays text
- [x] Underscores and asterisks inside math are untouched
- [x] `$$ x $$ {#eq:a}` registers a label; `{-}` marks unnumbered
- [x] Display math on one line and across lines
- [x] Unclosed, empty or malformed display math is `E-SRC-MATH-UNCLOSED` or `E-SRC-MATH-SYNTAX`, reported at the opening `$$`
- [x] Directive, `:::` and other block-like lines inside display math are content

## Invariants covered

INV-SRC-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) later: task 020 must check the label kind against its element, for headings as well as math (`# T {#eq:a}` passes today); no error code is documented yet.
- [x] (doc applied) later: task 026 must emit a newline before the closing `$` of display math, because in Typst a trailing `// comment` swallows the delimiter.
- [x] (fixed) fix-now: doc 03, Math capture rules: "`$$` inside a line of text is literal" contradicts the inline rule and the code when the first `$` of the pair closes open math: `$x$$` gives math `x` and a literal `$`, `$a$$b$` gives two formulas, both without an error. Limit the sentence to a run of two or more `$` where inline math could open, and add both cases to `TestMathInline` (no test has them).
- [x] (fixed) fix-now: doc 03, INV-SRC-7: the list of what is not content omits the leading whitespace of continuation lines of inline math, which the inline rule and the code drop (`$x`, newline, four spaces, `y$` gives `x\ny`). Add it to the invariant.
- [x] (doc applied) later: doc 03 and D-32 say math never contains an unescaped `$`, but a display formula with one stays in the IR with `E-SRC-MATH-SYNTAX` (or `E-SRC-MATH-UNCLOSED`); say "valid math".
- [x] (doc applied) later: doc 03 should say that when anything follows the attribute set after `$$` (`$$ x $$ {#eq:a} text`), the set is dropped too and its label is not registered; then `TestMathDisplaySyntax` ("second set", "text after set") can check the tree and the label.
- [x] (doc applied) later: doc 03 says a line break in inline math is kept "as a newline", but in a CRLF file the source keeps `\r\n` (display math too); state that line endings are kept as written, and add a test for a break inside the content.
- [x] (doc applied) later: D-32 and doc 03 say Typst ends the formula at any unescaped `$`, but Typst 0.15.1 accepts one inside a string (`$ "a$b" $`); `pgm` rejects it in display math, and its hint to write `\$` prints the backslash inside a string. Document the limit and correct the hint in `internal/md/math.go`.
- [x] (code: reported) later: task 026 must also protect the closing `$` from other math sources (checked with Typst 0.15.1): a display source ending in a backslash and inline math with `//` need whitespace or a newline before the `$`; an unclosed `/*` or `"` is not helped by a newline and can silently take in text up to a later `*/` or `"`, so it needs a check that reports an error.
- [x] (doc applied) later: doc 03 does not say outright that `$$` directly after a container marker (`- $$ x $$`, `> $$ x $$`) opens display math; the code does this and tests cover it.
- [x] (code: reported) later: the open follow-up in task 015 about a `{word}` line inside `$$...$$` is covered by this task's tests and can be ticked there.
