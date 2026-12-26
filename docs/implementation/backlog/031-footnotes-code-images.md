# 031. Footnotes, code blocks, images

**Depends on:** 026, 054  
**Read (design docs):** `docs/design/01-architecture.md`, `docs/design/03-source-format.md`, `docs/design/04-config-and-styles.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/06-page-layout.md`, `docs/design/08-typst-backend.md`, `docs/design/11-project-layout.md`, `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Footnotes, highlighted code blocks, images.

## Scope

- Footnote emission and `footnote` style
- Code blocks with language highlighting in style `code`
- Images: a missing file is an error with a source position; images outside the project directory (possible through D-28). Path resolution and `width` are in 026
- Emit `ir.Code` (inline code span) as inline raw text in the inline code style; decide whether that style is a new built-in text-only style or the text properties of `code`, and record it in doc 04 (decided: D-59; doc 04, Markdown element to style)
- Notes on the page of their marker: how paragraphs, list items, `keep_together` blocks, figures and headings with a note are drawn (doc 08, How blocks are drawn; known limits in doc 06, Footnotes). Evidence: `spike/031-footnotes-code/`
- Title page with notes, without a blank page (doc 06, Title page; doc 08, How blocks are drawn)
- List of known code languages in `internal/resolve` and the warning `W-SRC-CODE-LANG` (doc 03, Code blocks)

## Acceptance (each item is a test or a verifiable result)

- [x] Footnote text appears at page bottom in the footnote style (integration)
- [x] A footnote in a heading is printed once, with the right number, at the page of the heading except for the known limits in doc 06; its TOC entry shows the heading text without the note, and the note numbers do not shift (doc 06, D-22)
- [x] Unknown code language falls back to plain with a warning
- [x] Missing image file is an error with position
- [x] A content file outside the project that points to an image inside it gives an error, never a wrong image
- [x] An image path that leads into `build/` gives `E-PRJ-BUILD-PATH`, using the same function as task 054
- [x] A code block as the first block of a list item: the marker stands alone at `marker_x` and the block follows below at the item's `text_x` (doc 05). Replaces the code case of `TestListItemStartsWithUnsupportedBlock`
- [x] Inline code in body text, a heading, a caption and emphasis has the font family of `code` and the size, colour, weight and italic of the text around it (doc 04)
- [x] An image outside the project is `E-PRJ-IMAGE-OUTSIDE` at the `!`; a symbolic link inside the project to an outside image builds (doc 03, Figures)
- [x] `{chapter}` for a heading with inline code and a footnote shows the code as plain text and no note
- [x] A footnote in a caption, with `{lof}`: printed once, not in the list, and the note numbers do not shift
- [x] A footnote in a table header that is repeated on a later page is printed once
- [x] Footnotes on a title page give no blank page (doc 06, Title page)
- [x] In a sweep of positions near the page end, a note in a later line of a paragraph and a note in a list item are on the page of their marker, except for the known limits in doc 06
- [x] A paragraph and a list item with a note in the first line, directly after a heading near the page end, never leave the heading alone on its page
- [x] The positions of blocks in a document without notes are the same as before this task, also for figures and for `keep_together` blocks
- [x] The index prints page numbers in the order of the physical pages, also when a long note with a term runs past the page of later text (doc 06, Alphabetical index)
- [x] A code block with tabs, blank lines and a page break prints as doc 03, Code blocks says
- [x] Footnotes in a `.columns` div and in a two-column page layout stand where doc 06, Footnotes says

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a title page without notes that is too tall for one page and holds a heading, equation, table or code block can be printed on one page with overlapping text; before this task it continued on the next pages. Cause: `free > 0pt` in `pm-draw-titlepage` (`assets/typst/pgm.typ`) is true for a rounding rest of 5.7e-14pt. Reproduce: default A4 layout, `.titlepage` with 50 one-line paragraphs, then `# Title head` and a last paragraph (2 pages, HEAD 3); or page 300pt x 400pt with 18 paragraphs and a heading. `TestPositionsWithoutNotes` has no title page, and `TestTitlePageWithNotes` has only paragraphs and round margins; add both cases (doc 06, Title page; doc 08, `out/1-same.txt` claim).
- [x] (fixed) fix-now: a note in the second-to-last line of a paragraph or list item, and in the first line of a list item, can stand on the page before its marker (12 or 13 of about 100 positions 1pt apart, for 3 to 7 lines and a note of one line). This fails the acceptance item "a note in a later line of a paragraph and a note in a list item", and doc 06, Footnotes lists only the first line of a paragraph as a known limit. `TestNoteOnPageOfMarker` tests only a middle and the last line; sweep every line of a paragraph and of an item.
- [x] (fixed) fix-now: one blank line at the end of a code block is not printed (doc 03, Code blocks: blank lines are kept). `codeBlock` in `internal/emit/elements.go` removes the final line end, and Typst ignores one more final line end of the string. `TestCodeBlockText` compares only the string, not the printed height.
- [x] (fixed) fix-now: `codeBlock` in `internal/emit/elements.go` keeps the `\r` of a CRLF file, inside the block and at its end (`"x\u{d}"`), against doc 03, Code blocks (the final line end is removed). Most blocks print the same as with LF, but a block that ends with a blank line is one line higher than its LF copy. No test has a code block with CRLF.
- [x] (fixed) fix-now: doc 06, Footnotes, known limits do not name paragraphs that are drawn as a block (doc 08, How blocks are drawn): with `font.background`, `kind: box` or `keep_with_next` in the style, or with `align: center` or `right` and an offset that is not 0. With a background, and with `center` in a scope, the note came on the page before the marker at 3 and on the page after it at 15 of 122 to 152 positions.
- [x] (code: reported) later: an image that nearly fills the page, with a note in its caption, puts the note on the next page (known limit in doc 06, reproduced). `pm-figure-content` could reduce the image by the height of the notes too, as `pm-draw-titlepage` does.
- [x] (code: reported) later: there is no `.gitattributes` with `eol=lf` for `internal/resolve/code_languages.txt`; in a CRLF checkout `KnownCodeLanguage` would find no language.
- [x] (code: reported) later: the `cell` argument of `pm-figure` in `assets/typst/pgm.typ` is never passed by the emitter and never used by `pm-draw-figure`; remove it.
- [x] (doc applied) later: a lone `\r` (also VT, FF, U+2028) in a code block or inline code is printed as a line break, although doc 03 calls a lone carriage return an ordinary character; `expandTabs` does not start a new line there.
- [x] (code: reported) later: no test fails when the number before the text of a note is not superscript (doc 06, Footnotes); `super(...)` in `pm-draw-note` can be removed with all footnote tests of `internal/cli` green.
- [x] (code: reported) later: the comment of `TestGoldenFootnotesAndCode` in `internal/emit/notes_test.go` still says that the golden file is written "when the feature exists".
- [x] (doc applied) later: (wrong result without an error, not from the fix round) with two notes on one line near the page end, the second note can stand on the next page when only the first one fits (12 of 170 positions 1pt apart, seen in PDFs of `pgm`). Doc 06, Footnotes says that a note stands on the page of its marker and does not list this as a known limit; no test has two notes on one line. Listed as a known limit in doc 06 (owner's decision).
- [x] (doc applied) later: on a title page, a note in the paragraph directly after a heading can come on a page of its own when text and note together are up to about 15pt too tall (page 300pt x 400pt to 415pt, base margins, 12 paragraphs, `# T`, then `end[^n]`). This follows from the known limit for a block after a heading in doc 06, but Title page in the same doc says that notes stand on the same page; add the exception there.
- [x] (code: reported) later: the comment of `TestNoteOnPageOfMarkerInEveryLine` in `internal/emit/notes_place_test.go` says that a note in the first line of a paragraph is a known limit of doc 06, which no longer lists it. My sweep found no wrong page there; add line 1 of a paragraph to the test and correct the comment.
- [x] (code: reported) later: for a content file outside the project listed with an absolute path, in a project opened through a symbolic link in another directory, an image path into `build/` may give `E-PRJ-IMAGE-OUTSIDE` instead of `E-PRJ-BUILD-PATH`. Found by reading `internal/project/images.go`, not reproduced; it is an error in both cases.
