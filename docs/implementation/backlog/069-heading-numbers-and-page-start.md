# 069. Headings without numbers and on a new page

**Type:** change  
**Depends on:** 024, 029, 031, 035, 046, 047  
**Read (design docs):** `docs/design/00-overview.md` (Decision log: D-24, D-35, D-43, D-50, D-54, D-55, D-59), `docs/design/03-source-format.md` (Attributes, Block directives), `docs/design/04-config-and-styles.md` (Files, Inheritance, Config validation checklist, positions of errors), `docs/design/05-numbering-and-lists.md`, `docs/design/06-page-layout.md` (Page layouts, Page numbering, Page invariants, TOC), `docs/design/07-math-refs-bibliography.md` (reference errors), `docs/design/08-typst-backend.md` (How blocks are drawn, Emission rules), `docs/design/12-testing.md`  
**Agents:** doc-keeper -> test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Two things about headings can only be done by hand, heading by heading:

- **No numbers.** Each heading needs `{-}`. An empty `numbering.heading.levels` does not switch numbers off: every numbered heading is then `E-NUM-LEVEL` (INV-NUM-13, D-43).
- **A new page.** Each heading needs `{pagebreak}` before it. No setting starts a page at a heading.

The template for slides (task 070) needs both as configuration.

## Goal

Two settings: one turns heading numbers off for the whole document, and one makes headings of chosen levels start a new page. Both are off by default, so existing documents, articles and books look the same.

## Before starting

Let `doc-keeper` change the design docs, before the tests and the code.

### Decided by the owner

1. Both are settings, and they do not change the look of articles and books.
2. No feature for centring a heading on its page, and no change to R-STY-6.
3. **Page setting:** a list of heading levels in `layout.yml`, empty by default, named in the style of the existing keys. Name: `layout.page_start_levels`. It is not a style property: `h3` inherits from `h2`, and `toc_title` from `h1`, so they would start pages too.
4. **Numbering setting:** a boolean key under `numbering.heading`, on by default. Name: `numbering.heading.enabled`. An empty `levels` keeps its meaning, so D-43 stays.
5. **Appendix headings** keep their word and number when heading numbers are off, at every level. The sample of `book` refers to `{@app:deviations}`.
6. **Where a page starts:** only at headings at the top level of the document body. A heading in a div, a block quote, a list item or a multi-column layout (`columns` above 1 for the document or a page layout, or a `.columns` div) ignores the setting: it stays where it is, with no error and no content lost. The docs say so.
7. **Element numbers with `{h1}`:** with numbers off the heading counter stays 0, so the base pattern `{h1}.{n}` prints `0.1`, and `reset_on: h1` never resets outside an appendix. This is documented, without a message. A template that turns numbers off sets `pattern: "{n}"` (`"({n})"` for formulas) and `reset_on: never`; these settings exist (doc 05), and task 070 uses them.

8. **What "off" means:** every heading outside an appendix behaves as with `{-}`: no number, no counter change, no `E-NUM-LEVEL`, an entry without a number in the table of contents, and `E-REF-UNNUMBERED` for a reference to it.
9. **When it breaks:** only if the current page is not empty, like `{layout}` (doc 06). So there is no blank page at the start of the document, after a title page, or after `{pagebreak}`, which `pgm add` writes before a heading. Two such headings in a row give a page with only the first one.

No open points.

## Scope

- `internal/config`: both keys, validation, error positions, defaults in `assets/templates/base/layout.yml`
- `internal/resolve`: `E-NUM-LEVEL` and `E-REF-UNNUMBERED`
- `internal/emit` and `assets/typst/pgm.typ`: numbers off, page starts, the gap before the heading, a heading with a footnote, `{chapter}`, page numbers after the break
- Design docs, through `doc-keeper`, before the code:
  - Doc 05: numbers off (INV-NUM-1, INV-NUM-3, INV-NUM-13)
  - Doc 06: page starts, with a new invariant
  - Doc 04: validation and error positions
  - Doc 07: reference errors
  - Doc 08: emission
  - Doc 00: decisions for both settings

## Out of scope

- The template `presentation`, its fonts and its example (task 070)
- User docs: task 070 documents both settings
- Centring a heading on its page, and `valign` for headings
- Page breaks before blocks other than headings, and starting on an odd page (FW-03)
- Using the settings in `article` or `book`

## Acceptance

- [x] The design docs are changed before the tests and the code
- [x] With numbers off, no heading outside an appendix shows a number, in the text and in the table of contents, and `pgm check` gives no `E-NUM-LEVEL` (test)
- [x] With numbers off, a reference to a heading gives `E-REF-UNNUMBERED`, and appendix headings of every level keep their numbers (test)
- [x] With the real Typst, a heading of a chosen level is the first text on its page, and a heading of another level starts no page (test)
- [x] No blank page comes from such a heading at the start of the document, after a title page, after `{pagebreak}`, `{pages}` or `{layout}`, or directly after another such heading (test)
- [x] A heading of a chosen level in a div, a block quote, a list item, a `.columns` div, or a document or page layout with several columns starts no page, gives no message, and loses no content (test)
- [x] A heading that starts a page and has a footnote keeps the note on its page (test)
- [x] `{page}`, `{pages}` and `{chapter}` are correct on a page started by a heading (test)
- [x] Each setting works without the other (test)
- [x] An invalid value of each setting is an error at its position (test)
- [x] With the defaults, `body.typ` of `examples/article` and `examples/book` is unchanged, and the text and number of their pages are the same as before
- [x] Every new invariant has its `TestINV_*` test
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-NUM-1, INV-NUM-3 and INV-NUM-13 (extended to numbers off); a new one for page starts; INV-NUM-2, INV-PAGE-2, INV-PAGE-3, INV-PAGE-4, INV-REF-3, INV-BE-3, INV-BE-4, INV-CFG-1, INV-ARCH-1 (must stay valid).

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
- [ ] later: `{continue}` between a heading with a note and a page start can never reach the emitter: `resolve.Check` gives `E-NUM-CONTINUE` unless an ordered list follows. So the `continue` case in `pageStartFollows` (`internal/emit/emit.go:489`) is dead code without a test, and doc 08, How blocks are drawn, should not name `{continue}` in the exception without a reserve. Remove both.
- [ ] later: A heading with a note directly before a manual `{pagebreak}`, `{pages}`, `{layout}`, `{colbreak}`, a title page or the end of the document still keeps its reserve, so it can move to the next page too early and its note can be split although it fits. Doc 06, Footnotes, lists it as a known limit. `reserve: false` would fix it, but changes how existing documents look.
- [ ] later: No requirement `R-NUM-*` or `R-PAGE-*` covers `numbering.heading.enabled` or `layout.page_start_levels`, and R-PAGE-10 describes page breaks as controlled through styles. Add them to the requirements in both languages.
- [ ] later: A wrong item written as a YAML alias is reported at the alias in `layout.page_start_levels`, but at the anchor in string lists such as `numbering.heading.levels` (`stringList` in `internal/config/decode.go`).
