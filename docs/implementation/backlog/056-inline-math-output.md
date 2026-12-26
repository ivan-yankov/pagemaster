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

### Step 2: to decide

The suggestions are not decisions; the owner decides.

1. Point b, if such a formula becomes display math (suggested: the emitter prevents it and the source stays as written, for example with an empty comment `/**/` after the opening `$`; check that this works). Alternative: an error in `internal/md`, which changes doc 03 and the Scope.
2. Tall formulas (suggested: the line grows as Typst does it, and a possible overlap at a gap of 0pt is a known limit).
3. Bold, italic and underline (suggested: accept what Typst does and state it as a limit).
4. Point g (suggested: count line ends as Typst does in `bodyWriter.write`, which also corrects display math).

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

- [ ] `$x$` in a paragraph gives the form of doc 08, without `E-EMIT-UNSUPPORTED`. The test fails before the change
- [ ] The source is in `body.typ` unchanged and not escaped (INV-SRC-7), also with `\$`, `#`, `*`, `_`, `<`, `@`, an unpaired `[` or `]`, and a line break in the formula
- [ ] Golden test of `body.typ` with inline math in a paragraph, a heading, a list item, the caption of a figure and of a table, a header cell, a body cell, and nested emphasis
- [ ] Spaces around a formula are kept, and none is added in `2$x$`, `$n$th`, `($x$, $y$).` and `$a$$b$`
- [ ] Text directly after a formula is printed as text, also when it starts with `(`, `[`, `.`, `;`, `#` or a literal `$` (`$x$$`)
- [ ] The end of the formula cannot swallow the closing `$`: a source with `//`, with `//` in a string, and with a backslash at the end
- [ ] An unsupported node next to a formula, such as inline code, is still `E-EMIT-UNSUPPORTED` at its own position

Source map:

- [ ] Every line of a paragraph with a formula over a line break, or with a line end added before the closing `$`, maps to the first source line of the paragraph (INV-BE-7)
- [ ] After a formula with each character of point g, later blocks give what doc 08 says

Integration (skipped without Typst):

- [ ] One document with inline math in every place of the golden test and `{toc}` builds to a PDF. When a text-extraction tool is available, each formula is on the line of its text, and the TOC entry shows the formula of the heading
- [ ] `{chapter}` in a header, for a level-1 heading with a formula, prints the formula as in the heading (doc 06, Placeholders)
- [ ] The entries of `{lof}` and `{lot}` for captions with a formula print the formula
- [ ] No inline formula becomes display math: also with `// note` at the end, and with the white space of point b at the start and the end
- [ ] The text after a formula with `//` or a final backslash is printed as normal text
- [ ] Inline formulas between numbered display equations do not change the equation numbers or the references to them
- [ ] The baseline distance of lines with a formula of normal height, and with a tall one, is what doc 04 says
- [ ] A Typst error in an inline formula (an unknown variable) is reported at the Markdown file and at the first source line of its block
- [ ] The integration tests of display math from task 026 still pass
- [ ] `go vet ./... && go test ./...` is green

## Manual check (owner)

Look at a PDF with formulas of normal height and tall ones in paragraphs, a bold heading, a list and a table: baseline, size and line distance look right.

## Invariants covered

INV-SRC-5, INV-SRC-7, INV-BE-1, INV-BE-7, INV-BE-8, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
