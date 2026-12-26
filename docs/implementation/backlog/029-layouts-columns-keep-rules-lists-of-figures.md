# 029. Page layouts, columns, keep rules, lists of figures and tables

**Depends on:** 027, 026, 004, 048  
**Read (design docs):** `docs/design/06-page-layout.md`, `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Remaining layout features.

## Scope

- `{layout name}` named page layouts (landscape), columns for whole document and `.columns`, `{colbreak}`
- `keep_with_next`, `keep_together` from styles: already implemented by 023 in `pm-draw` (now in `pm-block`, which it calls); only the integration test is left, including the keep flags of a heading
- `{lof}`, `{lot}`

## Acceptance (each item is a test or a verifiable result)

- [x] Landscape layout starts a new page with new size
- [x] Two columns; figure and display equation behave as decided in task 004
- [x] A heading with `keep_with_next` that has a next block in the same flow never ends a page or column alone (integration on a crafted document)
- [x] LOF/LOT entries list captions with numbers

## Invariants covered

INV-PAGE-6, INV-PAGE-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a figure in a `.columns` div that does not start at the top of a page is reduced to the height left on that page, without a message, instead of going to the next page. After 22 lines on an a5 page, an image of 93pt x 279pt in `::: {.columns n=2}` is printed about 38pt high; after 26 lines it is a dot and its caption is alone on the next page. The same figure keeps its size in the plain flow, in `.abstract` and with `layout.columns: 2`. Doc 03 (Figures, Height) reduces an image only when it does not fit on one page with its caption. Cause: `layout(area => ..)` in `pm-figure-content` (`assets/typst/pgm.typ`) gets the remaining height inside `#columns(..)`. Fix it and add a test with text before the div; `TestINV_PAGE_7` has only one line before it
- [x] (fixed) fix-now: a `.columns` div as first block of a list item: its first block, if it is a figure, table, equation or styled div, starts at the text of the item (`markers: ..`), but its later blocks, also the first one of the next column, start at the marker (`base`). So two figures or equations side by side, or one below the other, are not aligned (`columnsDiv` in `internal/emit/div.go` passes `place` only to the first block). Doc 05 (Known limits, list item whose body starts with a block) and D-55 do not define it, and no test covers it. Decide the rule, write it in doc 05 and test it
- [x] (fixed) fix-now: a heading with `keep_with_next: true` that is the last block of a `.columns` div can end a page alone, with the next block on the next page (a5, 24 or 25 lines, then a `.columns` div with one line and a heading, then a paragraph), because `#columns(..)` is not sticky. The acceptance item and `TestINV_PAGE_6` say "never", and by D-55 the block after the div sees its last block. The same happens in a styled div, where doc 06 INV-PAGE-6 lets only the flags of the div apply. Make it work or write the limit in INV-PAGE-6, and test it
- [x] (fixed) fix-now: R-NUM-10 (`docs/requirements/requirements.en.md` and `requirements.bg.md`) names only headings and table of contents entries as exceptions to the hanging indent, but A-03 and D-55 (doc 00) and doc 06 extend the exception to the lists of figures and tables, and the code follows them. The owner must decide whether to change the requirement or D-55. Decided by the owner: the requirement is changed
- [x] (code: reported) new-task: page sizes, margins and numbers of columns are not checked against each other, although doc 04 (Config validation checklist) lists "margins larger than page"; the `new-task` follow-up of 027 ("before 029") has no backlog task, and `{layout name}` now makes such values reachable through `page_layouts`. Tried, all with exit code 0 and no message: an entry with `page: { width: 0mm }` loses the text of its page, `margins: { left: -10mm }` cuts the start of the text off the page, `top: 150mm, bottom: 100mm` on a5 prints the text below the footer. Also `columns: 60` or `n=60`, where the gaps alone are wider than the text area, prints one word per line in one narrow column, and `n=100000000` takes 18 s. Define the rule and the error positions for the document, the filled `page_layouts` entries and `.columns`
- [x] (doc applied) later: a styled div or title page that holds only a `.columns` div with only `{colbreak}` prints nothing (`isEmptyDiv` in `internal/emit/div.go`). Doc 04 (Spacing model) says so only for the `.columns` div itself, and "empty" there means a div that holds only empty divs. Add a sentence and a case in `TestColumnsWithoutBlocks`
- [x] (doc applied) later: the lists of figures and tables have no list structure in the tagged PDF: `pdfinfo -struct` shows `TOC` and `TOCI` for `{toc}`, but plain `P` with `Link` for `{lof}`, because `pm-draw-list` (`assets/typst/pgm.typ`) does not use the outline of Typst. Nothing in v1 requires the tags; note it in doc 08 and at FW-10 (PDF/UA)
- [x] (doc applied) later: doc 08 (Library responsibilities) does not say that `body.typ` calls `#columns(n)[..]`, `#colbreak()`, `#set page(columns: ..)` and `#set page(..pm-page-layout(name))` directly, nor that `pm-lof` and `pm-lot` take the captions, `none` for an element without one
- [x] (doc applied) later: doc 05, the known limit about a heading number or `numbering.heading.min_width` wider than the text area, also holds for the entries of `{lof}` and `{lot}` (tried with `min_width: 100mm`), and with several columns the text is pushed out of its column, not necessarily off the page. Doc 05 names only headings and TOC entries
- [x] (code: reported) later: for 031: `{toc}` repeats a footnote of a heading and shifts the numbers, against doc 06 and D-22 (tried with `#footnote` put into the generated `body.typ`: the heading gets number 2, and the note is printed twice). It was there before 029 and is hidden while footnotes are `E-EMIT-UNSUPPORTED`; the acceptance of 031 covers it. Test there also a footnote in a caption with `{lof}` from Markdown, because `TestListsKeepFootnoteNumbers` edits `body.typ` by hand
- [x] (doc applied) later: for 056: captions with formulas in `{lof}` and `{lot}` are out of its scope with a pointer to 029, but the emitter rejects inline math, so 029 does not test them. Add an acceptance item to 056
- [x] (code: reported) later: `internal/resolve` has no unit test of its own for `{lof}` and `{lot}` without `language`; only `TestListsWithoutLanguage` in `internal/cli` covers it. Add them to `TestTOCNeedsLanguage`
- [x] (doc applied) later: the list of `spike/` directories in doc 02 has no 029
- [x] (fixed) fix-now: the third acceptance item says a heading with `keep_with_next` "never" ends a page alone, but doc 06 INV-PAGE-6 now has a limit: a heading that is the last block of a `.columns` div or of another fenced div can (Typst 0.15.1 has no reliable way to keep it). The owner must decide whether to change the item to "A heading with `keep_with_next` that has a next block in the same flow never ends a page or column alone" (tests: `TestINV_PAGE_6`, `TestINV_PAGE_6_DivEnd`). Decided by the owner: the item is changed
- [x] (code: reported) new-task: a title page with too much content does not continue on the next page, against doc 06 (Title page), without a message: after 22 lines on a5 a high image is printed off the page and its caption is lost, also without `.columns`; the text of a too long `.columns` div in a title page piles up at the bottom. It existed before 029 (backlog 028)
- [x] (doc applied) later: doc 08 (How blocks are drawn) does not cite `spike/029-layouts` for the unbreakable grid cell, and does not say that each kept block has two extra `Div` levels in the tagged PDF; no PDF/A or PDF/UA validator was run on it (038)
- [x] (closed) later: the A-03 row of doc 00 already has the extension to the lists of figures and tables that waits for the owner's decision on R-NUM-10; take it back if the decision is no. The decision is yes, the row stays
- [x] (doc applied) later: doc 06 INV-PAGE-6 and the third acceptance item do not name the known limit of doc 03 (Figures, Height): a heading directly before an image that is reduced to the page height stays alone on its page, although both are in the same flow (tried on a5: text, heading, `![x](tall.png){width=100%}` with a 1:3 image gives the heading a page of its own). It existed before 029; add a reference to doc 03 in INV-PAGE-6
