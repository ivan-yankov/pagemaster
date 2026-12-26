# 056. Inline math output

**Type:** change  
**Depends on:** 026  
**Read (design docs):** `docs/design/03-source-format.md` (Dialect rules, Math capture rules), `docs/design/07-math-refs-bibliography.md` (Math), `docs/design/08-typst-backend.md` (Generated files, Emission rules), `docs/design/04-config-and-styles.md` (Spacing model), `docs/design/05-numbering-and-lists.md` (INV-NUM-5), `docs/design/10-fonts-and-i18n.md` (Fonts), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Follow-ups of tasks 022 and 026. Affected component: `bodyWriter.inline` in `internal/emit/emit.go`.

- Reproduce: a content file with `The value $x$ is small.`; run `pgm build`.
- Expected: the formula is printed in the line of text (R-MATH-1, doc 07).
- Actual: `E-EMIT-UNSUPPORTED` ("cannot output inline math"), exit code 1, no PDF. `pgm check` reports nothing.

`internal/md` already parses and checks inline math (`ir.MathInline`). Display math is printed since 026 (`displayMath` in `internal/emit/math.go`).

## Goal

`$x$` is printed as an inline Typst formula, without a number, wherever this version prints inline content.

## Before starting

Order of the steps in `/task 056`:

1. Run the Typst check below.
2. The owner decides the open points.
3. `doc-keeper` changes the design docs.
4. Only then start the tests and the code.

### Step 1: check with Typst 0.15.1

These points are assumptions, not verified for this task:

- a. A formula is display math only when there is white space after the opening `$` **and** before the closing one. So the line end that doc 08 adds before the closing `$` does not make `$x // note$` display math, and it adds no visible space.
- b. Typst counts more characters as white space in math than doc 03 does. `mathSpace` in `internal/md/math.go` is only space, TAB, CR and LF, so a formula can start or end with, for example, U+00A0, U+000B or U+2028. Find out whether `$<U+00A0>x<U+00A0>$`, and the same start with a `// note` at the end, become display math.
- c. Line height: how a formula of normal height and a tall one (a fraction, a sum with limits) change the line, with the measured text edges and `line_gap` of `pgm.typ`. Also whether a tall formula in the first or last line of a block reaches over the edge of the block, so that it can touch its neighbour at a gap of 0pt.
- d. Inside bold, italic and underlined text, and in a bold heading: which of the three properties change the formula.
- e. A heading with a formula: its TOC entry, and the title of its PDF bookmark.
- f. Inline formulas do not step the equation counter.
- g. A lone CR, U+000B, U+000C, U+0085, U+2028 and U+2029 in a formula count as line ends when Typst reports a line. `bodyWriter.write` counts only `\n`, so later blocks would map to the wrong source line (INV-BE-7).

### Results of step 1 (Typst 0.15.1, Libertinus Serif 11pt)

- a. Confirmed. `$x // note\n$` and `$x \\n$` are inline (`block: false`), and the text after them starts at the same x position as after `$x$`.
- b. Typst counts every Unicode `White_Space` character as white space here. Tested: TAB, U+000B, U+000C, CR, U+0085, U+00A0, U+1680, U+2003, U+2009, U+2028, U+2029, U+202F, U+205F, U+3000. Both `$<c>x<c>$` and `$<c>x // note\n$` become display math. With `/**/` after the opening `$` none of them does. U+200B, U+2060 and U+FEFF are not white space.
- c. A formula inside the text edges does not change the line. A higher one may reach over each edge by up to 0.7 x `line_gap` without effect; what is above that makes the line grow. Height of one line, text alone 12.06pt:

  | `line_gap` | `x`, `x^2` | `a/b` | `sum_(i=0)^n i` | the same in `display()` | `mat(a;b;c)` |
  |---|---|---|---|---|---|
  | 0pt | 12.06 | 13.31 | 14.54 | 28.18 | 32.89 |
  | 1.87pt (default) | 12.06 | 12.06 | 13.23 | 25.56 | 30.27 |
  | 10pt | 12.06 | 12.06 | 12.06 | 14.49 | 18.89 |

  So in the first or last line of a block a tall formula reaches over the edge of the block by up to 0.7 x `line_gap` (1.31pt by default) and can touch or overlap the neighbour at a gap of 0pt. Two tall formulas directly above each other in one paragraph can overlap by up to 0.4 x `line_gap`.
- d. None of the three changes the formula. In bold and italic text it stays regular; the underline is interrupted at the formula. The size follows the text, also in a heading.
- e. The TOC entry and the `{chapter}` text show the formula as in the heading. The PDF bookmark has its characters in a row, without structure: `# Heading $x^2 + alpha$ end` gives `1. Heading x2 + α end`.
- f. Confirmed: the counter does not change.
- g. Confirmed for all six characters, also inside a string in math. CRLF is one line end.
- Font: New Computer Modern Math (`NewCMMath-Book`), embedded in Typst.

### Step 2: to decide

The suggestions are not decisions; the owner decides.

1. Point b, if such a formula becomes display math (suggested: the emitter prevents it and the source stays as written, for example with an empty comment `/**/` after the opening `$`; check that this works). Alternative: an error in `internal/md`, which changes doc 03 and the Scope.
2. Tall formulas (suggested: the line grows as Typst does it, and a possible overlap at a gap of 0pt is a known limit).
3. Bold, italic and underline (suggested: accept what Typst does and state it as a limit).
4. Point g (suggested: count line ends as Typst does in `bodyWriter.write`, which also corrects display math).

Decided by the owner (2026-12-26): the suggestion of all four points.

1. The emitter writes `/**/` after the opening `$`, only when the source starts with a white-space character of point b. The source is not changed.
2. The line grows as Typst does it; the overlap of point c is a known limit.
3. What Typst does (point d) is accepted and stated as a limit.
4. `bodyWriter.write` counts line ends as Typst does, with CRLF as one.

### Step 3: what the design docs must say

- Doc 08, Emission rules: the emitted form of inline math, and that it is never display math. The rule for the closing `$` exists ("whitespace or a newline"); state one form (suggested: a line end when the source contains `//` or ends in a backslash, otherwise nothing).
- Doc 07, Math: inline math has no number and does not change the equation counter; decision 3; the math font. No doc names the font of formulas today: `pgm.typ` sets none, so Typst uses its default, expected to be the embedded New Computer Modern Math (doc 10). Suggested: state this for inline and display math; no new config key.
- Doc 04, Spacing model: "line height is the same for any content of a line" must agree with the result of point c. Decision 2 belongs next to "Known limitation".
- Doc 08, Generated files, if decision 4 changes how lines are counted.

Rules that need no change, unless step 1 contradicts them: doc 03, Math capture rules (INV-SRC-7), and doc 08, INV-BE-1 and INV-BE-8.

## Scope

- `internal/emit/math.go`: the form of inline math, next to `displayMath`. It stays the only place that handles the text of formulas (doc 07)
- `internal/emit/emit.go`: the case in `inline`; `describe` loses its `ir.MathInline` case; line counting, if decision 4 says so
- `internal/emit/escape.go`: `markupWriter` needs a way to write a formula. Its `call` adds `#` and `;`, which do not fit
- `assets/typst/pgm.typ`: only if doc 08 or doc 04 asks for it
- `internal/emit/*_test.go`: `TestUnsupportedInsideEmphasis` loses its case "inline math in nested"; its other cases stay. `TestReadMarkup` must still reject `$x$`, because the reader checks that text is escaped
- `internal/cli`: integration tests

`internal/md` needs no change with the suggested decisions.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the tests and the code)
- Unclosed raw text in math (task 055), and any other check of math syntax
- Containers and elements that are not printed yet: fenced divs (task 028), footnotes (task 031), block quotes (no task). Inline math in them works when they are printed, because they use the same inline writer; their tasks test it
- Config keys for the math font or for the look of inline math
- A LaTeX converter (FW-06)
- User documentation (task 037) and the examples (task 035)

## Acceptance (each item is a test or a verifiable result)

Output:

- [x] `$x$` in a paragraph gives the form of doc 08, without `E-EMIT-UNSUPPORTED`. The test fails before the change
- [x] The source is in `body.typ` unchanged and not escaped (INV-SRC-7), also with `\$`, `#`, `*`, `_`, `<`, `@`, an unpaired `[` or `]`, and a line break in the formula
- [x] Golden test of `body.typ` with inline math in a paragraph, a heading, a list item, the caption of a figure and of a table, a header cell, a body cell, and nested emphasis
- [x] Spaces around a formula are kept, and none is added in `2$x$`, `$n$th`, `($x$, $y$).` and `$a$$b$`
- [x] Text directly after a formula is printed as text, also when it starts with `(`, `[`, `.`, `;`, `#` or a literal `$` (`$x$$`)
- [x] The end of the formula cannot swallow the closing `$`: a source with `//`, with `//` in a string, and with a backslash at the end
- [x] An unsupported node next to a formula, such as inline code, is still `E-EMIT-UNSUPPORTED` at its own position

Source map:

- [x] Every line of a paragraph with a formula over a line break, or with a line end added before the closing `$`, maps to the first source line of the paragraph (INV-BE-7)
- [x] After a formula with each character of point g, later blocks give what doc 08 says

Integration (skipped without Typst):

- [x] One document with inline math in every place of the golden test and `{toc}` builds to a PDF. When a text-extraction tool is available, each formula is on the line of its text, and the TOC entry shows the formula of the heading
- [x] `{chapter}` in a header, for a level-1 heading with a formula, prints the formula as in the heading (doc 06, Placeholders)
- [x] The entries of `{lof}` and `{lot}` for captions with a formula print the formula
- [x] No inline formula becomes display math: also with `// note` at the end, and with the white space of point b at the start and the end
- [x] The text after a formula with `//` or a final backslash is printed as normal text
- [x] Inline formulas between numbered display equations do not change the equation numbers or the references to them
- [x] The baseline distance of lines with a formula of normal height, and with a tall one, is what doc 04 says
- [x] A Typst error in an inline formula (an unknown variable) is reported at the Markdown file and at the first source line of its block
- [x] The integration tests of display math from task 026 still pass
- [x] `go vet ./... && go test ./...` is green

## Manual check (owner)

Look at a PDF with formulas of normal height and tall ones in paragraphs, a bold heading, a list and a table: baseline, size and line distance look right.

## Invariants covered

INV-SRC-5, INV-SRC-7, INV-BE-1, INV-BE-7, INV-BE-8, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: owner to confirm: two tall formulas (`mat(a;b;c)`) at the end and start of neighbouring list items overlap slightly also at the default 2pt gap (rendered in step 1; stated in doc 04 as a known limitation). Decision 2 named only the 0pt gap.
- [ ] later: doc 03, Math capture rules, does not say that "whitespace" next to the `$` means only space, TAB, CR and LF; doc 08 now does.
- [x] (fixed) a formula that ends in `#` changes the text after it, with exit code 0: Typst reads `#$` as the start of a nested formula. `# H $x #$ and $y$ z` prints "x ∧ y z" and `a $#$ b $c$ d` prints "a bc d"; expected an error, as for display math, where the line end before the closing `$` gives `expected expression`. `inlineMath` (`internal/emit/math.go`) adds the line end only for `//` and a final backslash; with it also for a final `#`, Typst 0.15.1 reports the error. Doc 08, Emission rules (Inline math, first exception) needs the same case, and `TestInlineMathEnd` a test.
- [ ] new-task: an unclosed `(`, `[` or `{` after `#` in one inline formula, closed in a later one of the same block, takes in the text between them with exit code 0: `$a #[$ b $] c$` prints "abc" as one formula, also `$a #($, $) c$` and `$a #{$, $} c$`. A line end before the closing `$` does not help, so it needs a check in `internal/md`. Task 055 (step 1, point f, and decision 4) says such a case goes to the owner, who decides between 055 and a new task.
- [ ] later: `docs/implementation/backlog/055-*.md`, Problem, says that inline math "has no task yet (`E-EMIT-UNSUPPORTED`)"; this is out of date after 056.
