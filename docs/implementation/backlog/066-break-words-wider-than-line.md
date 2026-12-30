# 066. Break words wider than the line

**Type:** bug  
**Depends on:** 022, 023, 026, 031  
**Read (design docs):** `docs/design/00-overview.md` (Decision log: D-07, D-18, D-19, D-59), `docs/design/03-source-format.md` (Dialect rules, Figures, Tables, Footnotes, Code blocks), `docs/design/05-numbering-and-lists.md` (Layout model, Captions), `docs/design/06-page-layout.md` (Page invariants, Footnotes), `docs/design/08-typst-backend.md` (How blocks are drawn, Emission rules), `docs/design/12-testing.md`  
**Agents:** spike-researcher -> doc-keeper -> test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Findings A2 and A8 of `docs/implementation/audit-1.md`. A word, web address or file name that is wider than the space for it is not broken. It leaves the text area, or is printed over the next table cells, without a message.

Project: `m.md` is the only content file, and `pgm.yml` has only `name: d`, `language: en` and `content: [m.md]`. Put each input in `m.md`, run `pgm build`, then `pdftotext -bbox` on the PDF. The results of 1 and 2 are those recorded in the audit; they were not run again for this task.

| # | Input | Expected | Actual |
|---|---|---|---|
| 1 | paragraph: `x https://example.org/abcdefghij...` with one long path segment | the word breaks and stays inside the text area | exit 0, no message; xMax is 597.8 on a page 595.3 wide, so the end of the word is lost |
| 2 | table with 6 columns and headers such as `MeasuredValueMillimetres \| StandardDeviation \| InstrumentIdentifier` | each word breaks inside its own cell | exit 0, no message; the first header is at x 152 to 289, the second starts at x 227, and the last column runs out of the table |
| 3 | the word of 1 in a figure caption and in a table caption | as 1 | **not yet reproduced**: named by the owner, no evidence in the audit |
| 4 | the word of 1 in a footnote | as 1 | **not yet reproduced**, as 3 |
| 5 | the word of 1 in the text of a list item | as 1 | **not yet reproduced**: reported by a follow-up of task 025, without a test |
| 6 | a long file name as inline code, in a paragraph, list item, caption, footnote and table cell | as 1; in a cell as 2 | **not yet reproduced**: no evidence in the audit |

Affected components, all in `assets/typst/pgm.typ`:

- 1: `pm-p`, drawn by `pm-draw-p` and `pm-draw` (tasks 022, 023)
- 2: `pm-draw-table` (task 026)
- 3: `pm-draw-caption` (task 026); 4: `pm-draw-note` (task 031)
- 5: `pm-item` (task 025); 6: inline code in the places of 1 to 5

## Goal

In paragraphs, list items, captions, footnotes and table cells, a word that is wider than the line or cell breaks and stays inside it, also when it is inline code. All other text is printed exactly as before. What Typst cannot do is stated as a known limit in doc 03.

## Before starting

The order is fixed by the owner: first the check with the pinned Typst of what is possible, then doc 03 gets the rule and the remaining limit, then the tests, then the code.

Decided by the owner: only words wider than the available width (line or cell) may break, and the output for normal words does not change. Also:

- The scope includes the text of list items and inline code.
- A word that still does not fit gives no message; doc 03 states the limit.
- The check with Typst stays the first step of this task and is not a spike of its own.

### Step 1: check with Typst 0.15.1

Record the answers under Results, with evidence in `spike/066-long-words/`. If no method meets the owner's two decisions in one of the places in scope, stop and ask the owner before the docs are changed.

1. Reproduce cases 1 to 6 with `pgm build`. Drop any of 3 to 6 from the problem if it does not occur.
2. Where Typst already breaks a word, for example at `/` or `-` in an address. This decides what "word" means here: the text between two places where Typst can break.
3. Which methods break only words that are too wide. An invisible break character in every long word is not enough by itself: Typst could then also break a word that fits on the next line.
4. How each method gets the available width. `pgm.typ` draws most paragraphs as a plain `par`, because Typst puts a note on the page of its marker only when it sees the lines (doc 08, How blocks are drawn; D-59). A method that puts paragraphs in `layout()` or a block can break this.
5. Table cells: how Typst divides the width between automatic columns, and whether the method changes the columns of a table in which every word fits.
6. Whether a break shows a hyphen. Hyphenation is off (D-07, R-I18N-4), and a hyphen in an address or file name would be read as part of it.
7. Text of the PDF: whether copied and searched text stays the same. A comment at `pm-add-tail` in `pgm.typ` says that word joiners become part of the text of the PDF unless they are hidden, so other invisible characters may do the same. Compare with a line break that Typst makes by itself.
8. Side effects: kerning and ligatures, combining characters, emphasis inside the word, `align: justify`, build time, and the code that measures text (`pm-figure-content`, `pm-draw-titlepage`).
9. Narrow places: two columns (page layout and `.columns` div), paragraphs in list items, boxes, block quotes and title pages.

### Step 2: the docs

To be settled with the results of step 1. Every "suggested" is a proposal, not a decision:

1. The rule in doc 03, and where it stands. Doc 03 has today only the limit in Code blocks: "a single word longer than the line sticks out". The audit reads it as covering words in code; it does not name inline code, which the new rule must name.
2. Whether a word that is too wide starts on the current line or on a new one.
3. Where it may break: at any character, or first at characters such as `.`, `_` or `=`. Suggested: never between a letter and its combining mark.
4. No hyphen at the break. Suggested, for the reason in step 1, point 6.
5. The method, in doc 08. If the emitter adds characters to the text, INV-BE-1 (round trip of the text) must say so.
6. A decision in doc 00 that refines D-07, if the owner accepts the rule.

### Places not in scope

The owner named paragraphs, list items, captions, footnotes, table cells and inline code. The places below are not in scope. For each one, step 1 records whether the fault occurs and whether the same method would work:

- headings and the table of contents
- the lists of figures and tables, which repeat the captions, and the index
- the bibliography, where long web addresses are likely; Typst draws the entries
- headers and footers, including `{chapter}`
- code blocks, which keep the known limit of doc 03

`pm-draw` and `pm-styled` are shared by most of these places, so a change there also changes them. Keep it to the places in scope, or ask the owner.

## Scope

- `spike/066-long-words/`: hand-written `.typ` files, a `run.sh` that repeats every result, and its output
- `assets/typst/pgm.typ`: paragraphs, list items, table cells, captions, footnotes, and inline code in them
- `internal/emit`: only if the method needs help from Go
- Tests in `internal/emit` and `internal/cli`
- The Results section of this file

`doc-keeper` changes doc 03, doc 08 and doc 00, docs 05 and 06 if the rule touches them, and `docs/user/en/source-syntax.md` with `docs/user/bg/source-syntax.md`.

## Out of scope

- The places under Places not in scope
- A message for a word that still does not fit
- Hyphenation by syllables (FW-01)
- Column widths set by the author, and any other change to the look of tables
- Wide display equations (audit finding A3), wide images, and heading numbers wider than the text area (known limit in doc 05)
- Links: addresses stay plain text (doc 03, CommonMark constructs not in the dialect)
- The other findings of audit 1; A1, A4, A6 and B4 are task 064, A5 is task 065

## Acceptance (each item is a test or a verifiable result)

- [ ] Regression tests that reproduce cases 1 and 2, and those of 3 to 6 that step 1 confirms, fail before the fix and pass after
- [ ] Results answers every question of step 1 and every place listed as not in scope, with a command and an output file, and was filled in before the docs were changed
- [ ] Doc 03 stated the rule and the remaining limit before the tests were written, and the tests follow it
- [ ] In each place in scope, every part of a word that is too wide lies inside the text area, column or cell (`pdftotext -bbox`), and no character of the word is missing
- [ ] The same in two columns, in a `.columns` div, and for a paragraph in a list item, a box and a block quote, except for limits stated in doc 03
- [ ] In the table of case 2 no word reaches into the next cell, and the last column ends inside the table
- [ ] Normal words do not change: `TestPositionsWithoutNotes` passes with its recorded files unchanged, and both projects in `examples/` give the same words at the same positions (`pdftotext -bbox`) as before the task
- [ ] A word that fits on a line of its own, but not on the rest of the current line, moves to the next line whole; tested with a word just under and just over the line width, with `align: left` and `justify`
- [ ] A table in which every word fits its cell has the same column widths as before
- [ ] A break shows what doc 03 says about a hyphen, and the text extracted from the PDF has no characters that are not in the source, apart from the line ends
- [ ] Long words in Cyrillic, with a combining mark, and with emphasis inside break as doc 03 says
- [ ] Notes stay on the page of their marker: the existing footnote tests in `internal/emit` pass unchanged
- [ ] Places that are not in scope print as before
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-BE-1, INV-BE-3, INV-BE-6 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Results (fill in during step 1)

| Question | Result and evidence | Decision |
|---|---|---|

## Follow-ups
