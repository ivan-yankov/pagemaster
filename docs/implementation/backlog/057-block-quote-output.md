# 057. Block quote output

**Type:** change  
**Depends on:** 025, 026  
**Read (design docs):** `docs/design/03-source-format.md` (INV-SRC-2, Block directives, Context checks), `docs/design/04-config-and-styles.md` (Built-in style names, Markdown element to style, Spacing model), `docs/design/05-numbering-and-lists.md` (Layout model, Typst primitives, Ordered lists and `{continue}`), `docs/design/06-page-layout.md` (INV-PAGE-6, Open point, TOC), `docs/design/08-typst-backend.md` (Generated files, Library responsibilities, Emission rules, Diagnostics), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Follow-up of task 022. Affected component: `bodyWriter.blocks` in `internal/emit/emit.go`.

- Reproduce: a content file with `> A quote.`; run `pgm build`.
- Expected: the text is printed in style `quote` (doc 04, Markdown element to style).
- Actual: `E-EMIT-UNSUPPORTED` ("cannot output a block quote"), exit code 1, no PDF. `pgm check` reports nothing.

`internal/md` already parses block quotes with their nested blocks (`ir.Blockquote`), and `internal/resolve` already checks and numbers the blocks in them.

## Goal

A block quote is printed in style `quote`, with every nested block that this version can print: paragraphs, headings, lists, display equations, figures, tables, `{toc}` and further quotes.

## Before starting

Order of the steps in `/task 057`:

1. Run the Typst checks below, at most 15 minutes. If the results change decision 1 (mechanism), stop and ask the owner.
2. `doc-keeper` changes the design docs.
3. Only then start the tests and the code.

### What the design docs say today

- Doc 04: a block quote has the style `quote` (in base: `based_on: body`, italic, `before_other: 6pt`). There is no style property for a left or right indent. Gaps are between sibling blocks "in one flow"; the first block of a flow has no leading gap (INV-STY-5), but the list of flows there does not name a quote. No contextual cascade (R-STY-4).
- Doc 05: `base` and scopes know headings and list items, not quotes. A list in a quote has its own `{continue}` history, and a heading in any container clears the history (INV-NUM-11).
- Doc 06, INV-PAGE-6: a block quote is one of the blocks that `keep_together` counts for, by the style `quote`.
- Doc 08: native quote spacing is zero (INV-BE-2), one weak `v` between siblings (INV-BE-3), every block is in the source map (INV-BE-7), nothing is dropped (INV-BE-8). `pm-*` has no function for a quote.

### Step 1: check with Typst 0.15.1 (at most 15 minutes)

These points are assumptions, not verified for this task. They concern a container: one library call around the nested blocks, drawn by a show rule in `pm-setup` like the other blocks.

- a. The show rules for the nested blocks (`<pm-p>`, `<pm-item>`, `heading`, `<pm-equation>`, ...) work inside the container, also two levels deep.
- b. A native heading, a numbered equation, a figure and a table inside it keep their counters, labels, references, TOC entry and PDF bookmark, and are counted once.
- c. A weak `v` at the start of the container is dropped, and the weak `v` before and after the container keep their length (backlog 003 checked other containers).
- d. The container breaks across pages. With `breakable: false` it stays together. `sticky` works on it, and on blocks inside it: a heading near the end of a page, and a sticky last block of the container.
- e. `pm-figure-content` reads the free height with `layout`. Find out what it gets inside a breakable and an unbreakable container, and whether a tall image is still reduced to one page.
- f. An error in the content of a nested block is reported at the line of that block, not at the start of the container.

### Decisions of the owner

The owner approved all 14 choices marked "decided". Decision 1 is open again only if step 1 contradicts it.

1. Mechanism (decided: a container, `pm-quote`). The alternative is flat output with absolute offsets, as for lists. Flat output cannot keep a whole quote together (INV-PAGE-6), leaves stripes in a `font.background` between the blocks, and cannot place a paragraph at the `text_x` of a list item, which only Typst can measure.
2. Left and right edge (decided: the left edge is one `indent_step` to the right of `base`; the right edge is the right margin; no new config key). Alternatives: no indent, so only the style shows the quote; an indent on both sides; a new style property, which changes doc 04 and the Scope and probably needs a task of its own.
3. Offsets inside (decided: a quote starts a new area. `base` is 0 at its left edge, and headings, list levels and `text_x` are counted from there). So a level-2 heading in a quote is one `indent_step` to the right of the left edge of the quote. Without this rule, headings would stand to the left of it.
4. After the quote (decided: the `base` from before the quote applies again, also when a heading is inside it, as for list items).
5. With `scope_indent: false` (decided: the indent of decision 2 stays, like the nesting offsets of items).
6. Styles inside (decided: a paragraph has the style `quote`; every other block keeps its own style). Consequence: in the base template a list in a quote is not italic. A paragraph of a list item after its first one is `body` today; when the list is in a quote, its style changes (decided: `quote`, the innermost quote around it).
7. Gaps (decided: the quote is one block of style `quote` for its neighbours; inside, its blocks are a flow of their own, without a gap at the start and the end). Consequence: two separate quotes in a row have the same gap (`quote` to `quote`) as two paragraphs in one quote.
8. Nested quotes (decided: a block of style `quote` in the outer flow, one more `indent_step`; the gap to a paragraph next to it is the `same` one).
9. List nesting (decided: a list in a quote starts at level 1 again, for its offset, pattern and bullet, also when the quote is in a list item). Doc 05 now counts all list items that contain an item.
10. A quote in a list item (decided: placed like an equation or figure, from `base`, and from `text_x` as the first block, below the marker alone on its line).
11. Headings and `{toc}` inside (decided: nothing special. A heading is numbered, has a TOC entry and clears the list history, as doc 05 and doc 06 already say for every heading. `{toc}` is laid out from the left edge of the quote).
12. Page breaks (decided: `keep_together` and `keep_with_next` of `quote` apply to the whole quote. Without `keep_together` it breaks between and inside its blocks, by the styles of those blocks). The paragraphs inside do not use the two flags (decided). A quote with `keep_together` that is higher than a page is cut, which is the known limit of doc 06.
13. Background (decided: `font.background` of `quote` fills the area of the whole quote once; the paragraphs inside do not draw it again, because a transparent colour would be drawn twice).
14. An empty quote (`>` alone) (decided: it prints nothing and has no gap).

### Step 2: what the design docs must say

- Doc 05, Layout model: decisions 2 to 5 and 9 to 11, with the definitions of nesting level, scope, `base` and `list_base`; Typst primitives: the method of the container.
- Doc 04: the table Markdown element to style (decision 6); Spacing model and INV-STY-5: a quote as a flow (7, 8, 14); the background (13).
- Doc 06, INV-PAGE-6 and TOC: decisions 11 and 12, and the result of point e.
- Doc 08: the library function and its arguments; INV-BE-3 and INV-BE-7 for a container, with the source line of its opening and closing lines in `body.typ`.
- Doc 00: an entry in the decision log. The requirements do not mention block quotes and stay as they are (decided).

Doc 03 needs no change with these decisions.

## Shared with task 028

Task 028 needs a container for fenced divs too: a new flow, `base` after the container, the source map, page breaks. Suggested: write the emitter part (enter and leave a container, with `prev`, `base`, `listBase` and `listDepth` saved and restored) so that 028 can use it for divs, but add nothing that only divs need.

## Scope

- `internal/emit/emit.go`: the case in `blocks`; the state of the flow inside and after a quote; the paragraph style; the import line of `body.typ`; `describe` loses its `ir.Blockquote` case
- `internal/emit/div.go`: `isEmptyDiv` also skips an empty quote, so a div that holds only `>` is empty (decision 14)
- `assets/typst/pgm.typ`: the function for a quote and its show rule. The `markers` argument of the elements (`pm-draw-element`) is the model for a quote as first block of an item
- `internal/emit/*_test.go`, `internal/cli/*_test.go`: new tests, and the tests that use a block quote as an unsupported node:
  - `TestBuildUnsupportedContent` (`internal/cli/build_test.go`): replace `> quote` in `a.md` by another node without output, for example a raw Typst block (task 051), and correct the comment. Fenced divs, `.columns` divs and code blocks are printed now
  - `TestNotEmittedYet` (`internal/emit/unsupported_test.go`): the case "blockquote with an unsupported node inside" is the only one there that shows that only the outermost node is reported. Fenced divs are printed now, so this check needs another unsupported node that has children, for example a node type of the test. Add a quote with an unsupported node inside, which is now reported at the inner node

`internal/md`, `internal/resolve` and `assets/templates/base/styles.yml` need no change with these decisions.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the tests and the code)
- Fenced divs and box properties (task 028), also `border`, `padding` and `valign` of a project that makes `quote` a box
- Code blocks, inline code and footnotes (task 031), `{colbreak}`, `{lof}` and `{lot}` (task 029), raw Typst (task 051): in a quote they stay `E-EMIT-UNSUPPORTED`, and their tasks test them there
- An attribution line or quotation marks
- A warning for a `keep_together` block higher than a page (doc 06, Open point)
- User documentation (task 037) and the examples (task 035)

## Acceptance (each item is a test or a verifiable result)

"As decided" means: as the design docs say after step 2.

Output:

- [x] `> A quote.` gives the form of doc 08 in style `quote`, without `E-EMIT-UNSUPPORTED`. The test fails before the change
- [x] Golden test of `body.typ` with a quote that holds two paragraphs, a heading, an ordered and a bullet list, a display equation, a figure, a table and a nested quote, with text before and after it
- [x] Gaps: exactly one weak `v` at each boundary, with the length of `style.Gap`: before and after the quote, between its blocks, around a nested quote, between two quotes in a row, and none at the start of a quote (INV-BE-3)
- [x] The style of a paragraph in a quote, in a nested quote, and in a list in a quote is as decided; a project change to `quote` reaches it
- [x] A leading TAB in a quote (`> \tx`) adds one `tab_size` of the paragraph's style; the first paragraph of a list item in a quote has none (INV-SRC-2)
- [x] A node without output in a quote is `E-EMIT-UNSUPPORTED` at its own position, and the quote is not reported; several are reported in document order (INV-BE-8)
- [x] An empty quote gives what doc 04 says
- [x] `{continue}` in a quote continues the list of that quote, and a list after the quote continues the list before it, in the printed numbers

Source map:

- [x] Every line of a nested block maps to the first source line of that block, not of the quote; the lines of the quote itself map as doc 08 says (INV-BE-7)

Layout (integration, skipped without Typst):

- [x] Left edge of the text, and right edge of its lines, for a quote at the top level, under a level-2 heading, with `scope_indent: false`, and for a nested quote
- [x] Positions in a quote of a heading of level 1 and 2, the text under it, markers and texts of a nested list, an equation with its number, a figure with `width=100%` and a table
- [x] The text after a quote with a heading in it, and after a quote in a list item, starts at the `base` as decided
- [x] A quote as later block and as first block of a list item; as first block, the marker stands alone on its line
- [x] Marker, pattern and bullet of a list in a quote in a list item are as decided
- [x] A heading, equation, figure and table in a quote have the next number, and references to them from outside the quote show it. The heading has one entry in `{toc}`, with the right page number
- [x] `{toc}` in a quote prints the table with the gaps of doc 08
- [x] A long quote breaks across pages. With `quote: { keep_together: true }` a quote that fits on one page is not broken; with `keep_with_next: true` its end stays with the next block
- [x] A tall image in a quote, with and without `keep_together`, is printed as doc 06 says
- [x] `quote: { font: { background: ... } }` is drawn as decided
- [x] A Typst error in the second block of a quote (an unknown variable in a display equation) is reported at the Markdown line of that block
- [x] `TestBuildUnsupportedContent` and `TestNotEmittedYet` are changed as in Scope and still check their original rules
- [x] `go vet ./... && go test ./...` is green

If task 056 is done first, the golden test also has inline math in a quote.

## Manual check (owner)

Look at a PDF with a short quote, a quote with a list and a heading, a nested quote and a quote in a list item: indent, gaps and italics look right.

## Invariants covered

INV-STY-5, INV-STY-6, INV-NUM-6, INV-NUM-9, INV-NUM-10, INV-NUM-11, INV-PAGE-6, INV-BE-2, INV-BE-3, INV-BE-7, INV-BE-8

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
- [ ] new-task: `{colbreak}` as the first or last block of a block quote or fenced div gives a wrong result without an error. First (`::: {.columns n=2}`, `alfa`, `> {colbreak}`, `>`, `> bravo`): column 2 stays empty and `bravo` is on the next page. Last (`> bravo`, `>`, `> {colbreak}`, then `delta`): no break, `delta` is below `bravo` in column 1. A quote with only `{colbreak}` does not break either. Same with `layout.columns: 2` and with `::: {.note}`, so it is not caused by task 057; between two blocks of a quote, and first in a list item, it works. Docs 03 (Block directives, Context checks) and 06 (INV-PAGE-6, INV-PAGE-7) allow it and name no limit. Decide: an error in `resolve.Check`, a fix in the emitter, or a documented limit
- [x] (fixed) `TestIntegrationQuoteRightEdge` (`internal/cli/quotes_test.go`) tests these cases. Finding, handled as fix-now because an acceptance item had no full test: the acceptance item on left and right edge is tested for the right edge only at the top level (`TestIntegrationQuoteElements`, `TestIntegrationQuoteBackground`). Under a level-2 heading, with `scope_indent: false` and for a nested quote only the left edge is tested (`TestINV_NUM_10_Divs`). The review measured these cases with `quote: { align: right }`: all lines end at the right margin. Add a test case for them
- [ ] later: doc 08 (Library responsibilities) says `pm-quote(base, markers, cell)` has "the same arguments" as `pm-box`, but the signature of `pm-box` there does not show `cell`, which `assets/typst/pgm.typ` has. Add `cell: false` to it
