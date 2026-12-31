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

- [x] Regression tests that reproduce cases 1 and 2, and those of 3 to 6 that step 1 confirms, fail before the fix and pass after
- [x] Results answers every question of step 1 and every place listed as not in scope, with a command and an output file, and was filled in before the docs were changed
- [x] Doc 03 stated the rule and the remaining limit before the tests were written, and the tests follow it
- [x] In each place in scope, every part of a word that is too wide lies inside the text area, column or cell (`pdftotext -bbox`), and no character of the word is missing
- [x] The same in two columns, in a `.columns` div, and for a paragraph in a list item, a box and a block quote, except for limits stated in doc 03
- [x] In the table of case 2 no word reaches into the next cell, and the last column ends inside the table
- [x] Normal words do not change: `TestPositionsWithoutNotes` passes with its recorded files unchanged, and both projects in `examples/` give the same words at the same positions (`pdftotext -bbox`) as before the task
- [x] A word that fits on a line of its own, but not on the rest of the current line, moves to the next line whole; tested with a word just under and just over the line width, with `align: left` and `justify`
- [x] A table in which every word fits its cell has the same column widths as before
- [x] A break shows what doc 03 says about a hyphen, and the text extracted from the PDF has no characters that are not in the source, apart from the line ends
- [x] Long words in Cyrillic, with a combining mark, and with emphasis inside break as doc 03 says
- [x] Notes stay on the page of their marker: the existing footnote tests in `internal/emit` pass unchanged
- [x] Places that are not in scope print as before
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-BE-1, INV-BE-3, INV-BE-6 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Results (fill in during step 1)

Run in `spike/066-long-words/` with Typst 0.15.1; `out/` is there too. "Before" is the PDF of the real `pgm build`; "after" is the same `build/` compiled with `lib/pgm-fix.typ`, which `make-fix.py` makes from `assets/typst/pgm.typ`.

This is the prototype of step 1, made from the library at commit `bedbb98`: the final code in `assets/typst/pgm.typ` differs from it (quotation marks, nested columns, references and citations, addresses with formulas; four unnamed functions; citations are measured), and docs 03 and 08 describe the final code.

| Question | Result and evidence | Decision |
|---|---|---|
| 1. Cases 1 to 6 | All six occur, 3 to 6 too. Beyond the right edge before the method: paragraph 75pt, table 36pt, captions 59pt, footnote 60pt, list item 72pt or more, inline code 29 to 75pt in all five places. Where the word also leaves the page, its end is missing in the text of the PDF. After the method: 0pt in every one, and no character is missing. `./run.sh places` -> `out/places.txt` (rows 1 to 6), `out/places.pdf` | 3 to 6 are confirmed; nothing is dropped |
| 2. Where Typst breaks | After `-`, `/`, `?`, en dash and U+200B, on both sides of an em dash, between brackets and between ideographs. Not at `_`, `.`, `=`, `+`, `&`, U+00A0 or U+2060, and not in `1/2` or `10-20`. After `://` and in a text with `www.` it uses other rules: also after `.`, `_`, `=`, `&`, `#`, and between letters and digits, so an address with a long hash often breaks already. `./run.sh own` -> `out/own-breaks.txt` | A word is the text between two such places. The method asks Typst for them (`pm-own-breaks`), so there is no list of characters to keep |
| 3. Methods that break only words that are too wide | Typst has no setting for it. A break after every character without a look at the width splits a word that fits on the next line (`always`). A show rule that measures each match misses a word with emphasis inside, because it sees each part alone (`show`). `pm-fit` measures each word as a whole and puts breaks only into those wider than the line. At the limit: a word 0.001pt wider than the line breaks; one exactly as wide, or narrower, stays whole and moves to the next line as before, left and justified. `./run.sh methods` -> `out/methods.txt`, `out/edge.txt` | `pm-fit` in `spike/066-long-words/lib/break.typ` |
| 4. Available width | `layout()` around the paragraph puts the note on another page than its marker in 6 of 15 positions; with the computed width it is 0 of 15 (`./run.sh methods` -> `out/methods-notes.txt`). The width is computed: `pm-page-column-width()`, minus offsets, frames and hanging indent. The containers hand it down as a function in their show rules, as `inset` today, so `measure()` sees it too. Only table cells use `layout()`. All Go tests, with the footnote tests and `TestPositionsWithoutNotes`, pass with the new library (`./run.sh tests` -> `out/tests.txt`) | Computed width, no `layout()` around paragraphs. D-59 holds |
| 5. Table cells | Typst gives a column the width of its longest text without a line break. If the columns together are too wide, the widest ones share the rest equally; the longest word plays no part. The columns are the same before and after, also with words that are too wide (`./run.sh columns` -> `out/columns.txt`). 80 tables in which every word fits, and 45 with notes in cells across pages, give the same words, places and pictures, and so do both examples (`./run.sh same` -> `out/same.txt`) | `layout()` in the cells works, and is used only in a table with a word wider than an equal part of the table. Limit: a word can break although another column could give it room |
| 6. Hyphen | No hyphen with an empty `box()`. The soft hyphen shows one. `./run.sh separators` -> `out/separators.txt` | Break without a hyphen |
| 7. Text of the PDF | U+200B and U+00AD become part of the text. `box()` adds nothing: `pdftotext` gives the word with a line end at the break, as for a break that Typst makes itself (`out/separators.txt`; column `extra` of `out/places.txt`). The number of `/ActualText` and of every tag is the same before and after (`out/tags.txt`). `h(0pt)` makes no break at all | `box()`. The emitter adds nothing, so INV-BE-1 does not change |
| 8. Side effects | Only inside a word that breaks: no kerning or ligatures (`AVAToffice` is 3.6pt wider, `out/separators.txt`). A letter keeps its combining marks; Cyrillic, emphasis, code, underline, index terms, quotes and notes in the word work (rows 8 of `out/places.txt`). Justified: in lines with a break the spaces stretch as in others; a `.` or `,` at the end of a line hangs up to 2.2pt over the edge, as Typst does today. `pm-figure-content` and `pm-draw-titlepage` measure the broken text correctly. Both examples: 0.58 -> 0.60s and 0.64 -> 0.68s; 311 pages of text 1.75 -> 2.24s; 400 words that are too wide 0.44 -> 3.28s; 1600 cells with one 0.50 -> 6.13s (`./run.sh time` -> `out/time.txt`). No message about layout passes. Typst accepts the result for all five values of `pdf_standard` (`out/standards.txt`) | Acceptable. Tests of the right edge need a tolerance for hanging punctuation, or a word without it |
| 9. Narrow places | 0pt beyond the edge, and lines filled up to the edge, in: two and three columns, `.columns` div, page layout with 2 columns or another size, box, box in box, quote, columns in a box and the reverse, list item, table and figure in them, first-line indent, `align: right`, title page with and without notes (rows 9 of `out/places.txt`) | The method covers all of them. A show rule for `columns` must count only once when containers are nested (see `make-fix.py`) |
| Owner's two decisions | They can be met in every place in scope | No question to the owner from step 1 |
| Not in scope: headings, table of contents | Fault occurs, also in code in a heading: 71 to 76pt. The same method works. `./run.sh places` -> `out/not-in-scope.txt` (library `lib/pgm-more.typ`), as for the rows below | Not changed: `area: none` in `pm-draw` keeps the old output (`same positions` in `out/places.txt`) |
| Not in scope: lists of figures and tables, index | Fault occurs: 75 to 76pt. The same method works | Not changed. The index term in the text itself is in a paragraph and breaks |
| Not in scope: bibliography | Fault occurs with a long address: 74pt. Works in a show rule for `link`, but Typst makes the column of the entry numbers, so the width is a guess (3em there) | Not changed |
| Not in scope: headers and footers | Fault occurs with `{chapter}`: 60pt or more. Works with `layout()` in the cells of the header | Not changed |
| Not in scope: code blocks | Fault occurs: 77pt. Works in a show rule for `raw.line` | Not changed; keeps the limit in doc 03 |

Limits of the method, for doc 03:

- It breaks text and inline code. A formula, a reference or a citation is never broken.
- There is no break directly before or after a quotation mark in a word that is too wide, or between the word and the mark of its footnote.
- The break can be after any character; a preference for `.`, `_` or `=` is not possible, because Typst has no weaker and stronger breaks.
- The word starts on the current line and fills it.

For the code: `lib/break.typ` uses three functions that Typst does not name (those of a sequence, of styled content and of an escaped character), so a change of the pinned version must run the tests again. `pm-fit` leaves citations out when it measures, because Typst otherwise stops with "citation could not be located".

Differences from the design docs, for `doc-keeper`:

- Doc 03, Code blocks: "Long lines wrap at spaces" is not complete. Typst also breaks them after `-`, `/` and the other characters of question 2.
- Doc 08, How blocks are drawn: add `pm-fit`, the width that containers hand down, `layout()` in the cells of some tables, and that `pm-item` and `pm-table` are drawn by the show rules of the container.
- Doc 08, INV-BE-1: no change needed.

## Follow-ups

- [x] (fixed) fix-now: `assets/typst/pgm.typ`, `pm-wide-words` and `pm-text`: a word with a cross-reference inside, whose parts each fit but which is wider than the line as a whole, is not broken and leaves the text area without a message, as before the task. `x` + 34 letters + `{@eq:a}` + 34 letters on a line of 278pt ends 78pt past the right edge; a cell `MeasuredV{@eq:a}Value` in the last of five columns still leaves its cell and the text area. The library takes U+FFFC for a place where Typst breaks by itself (comment at `pm-tight-class`), but Typst does not break next to a reference. Doc 03 only says that the reference itself is not broken. No test: "formula and reference next to the word" uses parts that are too wide alone.
- [x] (fixed) fix-now: the same fault with a citation: 34 letters + `[@alfa]` + 34 letters ends 75pt past the edge, and 44 letters + `[@alfa],` that fit only without the citation end 19pt past it. `pm-fit` also leaves the width of citations out when it measures (doc 08). Correct it, or state it as a known limit in doc 03; there is no test.
- [x] (fixed) fix-now: an address joined to a formula and more text is not broken: `https://ex.org/abcdefghijklmnopqrst$x$,series` in a list item with a line of 142pt ends 74pt past the edge, before and after the task, also with `align: left` (there with a smaller excess), so it does not come from justified text. Doc 03 says that such a word stays inside its line and names no such limit. Correct it, or state the limit.
- [x] (fixed) fix-now: doc 08, Words wider than the line, says that the method uses three Typst functions without a public name; `pgm.typ` uses four (`pm-sequence`, `pm-restyle`, `pm-space`, `pm-symbol`). The function of a space is missing in the doc.
- [x] (fixed) fix-now: `spike/066-long-words/run.sh` stops at once with `0 times in pgm.typ`, because `make-fix.py` changes the live `assets/typst/pgm.typ`, which now has the method. The scope and the evidence named in D-72 and doc 08 need a `run.sh` that repeats every result. Keep a copy of the library from before the task in the spike, and build the "before" PDFs with it too, because `pgm build` now has the method.
- [ ] new-task: a citation in a table header that is repeated on the next page can stop the build with `E-TYPST-COMPILE: citation could not be located`, depending on the place of the table on the page. It also happens without this task (old library: 32 and 33 lines above the table; new one: 29 to 31 for a header that also has a wide word), so the task only moves the places where it fails.
- [ ] later: doc 03, Words wider than the line, does not say which width counts in justified text. It is the natural width: a word with no-break spaces that is a little too wide, and that Typst fitted before by squeezing those spaces, now breaks (`mmmmmmmm&nbsp;nnn&nbsp;iiiiiiiiii&nbsp;kg`, 160.4pt wide on a line of 158.3pt).
- [ ] later: doc 03 does not say that typographic quotation marks and the apostrophe `’` typed in the source count as quotation marks (`pm-tight-class`), nor that in an address Typst breaks a long part with letters and digits after any character (`https://x.org/abcdefghijklmnopqrstuvwx1` breaks between two letters; a part with only letters does not).
- [ ] later: doc 08 does not say that `pm-fit` first asks Typst whether anything overflows at that width (`pm-overflows`), before it looks for the words.
- [ ] later: no test fails when the protection of combining marks is removed (`pm-can-break` without the check of clusters, `pm-loose` with `codepoints()`). Typst never starts a line with the mark, so `wantMarksWithLetters` cannot see it; only the position of the mark on its letter could show it.
- [ ] later: a word that is too wide and has U+2060 directly after a space (` &#8288;word`) can stay unbroken and stick out: 30 letters, ` &#8288;` and 40 letters on a line of 278pt end 71pt past the edge, as before the task.
- [ ] later: a space before the mark of a footnote (`word [^n]more`): Typst removes the space and joins the text, but `pm-fit` still sees two words, so a line can end 34 to 35pt past the edge without a message (2 random cases). Probably the same cause as the line above about U+2060 after a space. Found in the fix round.
- [ ] later: with a citation style that prints superscript numbers (`nature`), a word, a space, a group of two citations and more text directly after it can leave the group past the edge: 74 letters + ` [@alfa; @beta]` + 100 letters on a line of 278pt ends 13pt past it (75pt before the task). Of the lengths 20 to 109 for the first word only 74 does this. Typst removes the space, so this is a third case next to the two in doc 03, Known limits, which says "in two cases". Found in the re-check.
