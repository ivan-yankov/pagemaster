# 026. Equations, figures, tables, appendices, references

**Depends on:** 024, 020, 016, 017, 046, 047, 048  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/07-math-refs-bibliography.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Numbered display equations, captioned figures and tables, appendices, cross-references.

## Scope

- Display equation centred, number at the right margin, optional label, `{-}`
- Figure/table/scheme counters, captions with localized label and `caption_sep`
- `{appendix}` switch; `{@label}` references using `refs.<kind>` formats
- Heading labels attached to the native heading element (doc 08 INV-BE-4); 023 accepts them without emitting them
- Image `width` and path resolution relative to the content file (doc 03, Figures)

## Acceptance (each item is a test or a verifiable result)

- [x] Golden and integration: `({h1}.{n})` and `({n})` equation formats
- [x] Unnumbered equation has no number and does not advance the counter
- [x] References show the displayed number, enclosure included once
- [x] Labelled and unlabelled equations both numbered; only labelled ones referenceable
- [x] Appendix numbering and dependent counters
- [x] No element reset is emitted before an unnumbered level-1 heading
- [x] A display equation, figure or table as the first block of a list item: the marker stands alone at `marker_x` and the block follows below at the item's `text_x` (doc 05). Replaces the display math and figure cases of `TestListItemStartsWithUnsupportedBlock`

## Invariants covered

INV-REF-1, INV-REF-2, INV-REF-4, INV-NUM-4, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) new-task: inline math output (`$x$`, R-MATH-1, docs 07 and 08): no task owns it and `pgm build` reports `E-EMIT-UNSUPPORTED`. Depends on 026, reuses `internal/emit/math.go`; 035 must depend on it.
- [x] (fixed) fix-now: an image limited by the page height takes the whole text height, so its caption is printed in the bottom margin, and the part of a longer caption below the page is lost without a message (default `figure.keep_together: true`; `figureImage` in `internal/emit/elements.go`, `pm-draw-figure` in `assets/typst/pgm.typ`). Seen with a 1:3 image, `width=100%` and also at natural size; a 400-word caption is cut. Reduce the image so that the caption fits, say so in doc 03 (Figures), and add a test.
- [x] (fixed) fix-now: an image in a content file listed with an absolute path (allowed by D-28) fails with a Typst "file not found", also when the file is inside the project: Typst reads the path from `--root`. Doc 03 (Figures) says the path is relative to the content file, and path resolution is in Scope (`imagePath` in `internal/emit/elements.go`). Make it relative to the project and add a test, or move the case to 031 and state the limit in doc 03.
- [x] (fixed) fix-now: `pgm.typ` sets the gap between the rows of a formula to a fixed 0.65em, so `line_gap` of the style `equation` has no effect (same PDF positions with 0pt and 20pt). Docs 04 and 08 (INV-BE-2) say `line_gap` is emitted as `par(leading:)`, without an exception. State the exception in docs 04 and 07.
- [x] (fixed) fix-now: FW-04 in `docs/requirements/future-work.en.md` and `future-work.bg.md` lists repeated table header rows as not in v1, but doc 05 (Captions, D-50) and the code have them. Remove that part in both files.
- [x] (doc applied) later: doc 08, Library responsibilities: the list lacks `pm-ref` and `pm-appendix-start`.
- [x] (code: reported) later: doc 10 does not say whether a reference to a label of the wrong kind (`E-REF-KIND` at the element) is also `E-I18N-LANG` when `language` is not set. The code reports it (`checkLanguage` in `internal/resolve/language.go`); no test covers it. Decide, then add a case to `TestLabelsNeedLanguage`.
- [x] (code: reported) later: `ptPerUnit` in `internal/emit/elements.go` duplicates the table that `config.toPt` uses; export one conversion from `config`.
- [x] (doc applied) later: 031 Acceptance still has "Image width in `%` and absolute lengths", and its Goal "images with width"; its Scope says this is in 026 (`TestIntegrationImages`). Remove both.
- [x] (doc applied) later: doc 02 describes `spike/` as experiments of tasks 001-004, but 023, 024, 026, 039 and 040 have folders too; correct the line.
- [x] (doc applied) later: an image path that starts with `/` is read as relative to the content file (`![](/img/a.png)` prints `img/a.png`); doc 03 (Figures) does not mention it. Document it or make it an error.
- [x] (code: reported) new-task: an unclosed backtick in embedded markup of a formula (`$$ a #[`] b $$`) is not `E-SRC-MATH-DELIMITER`. With a second such formula later, the build exits 0 and prints the generated Typst code between them as raw text. Needs a rule in doc 03 (Math capture rules) and a change in `internal/md/math.go`, both outside the Scope of 026.
- [x] (doc applied) later: a heading directly before a tall image stays alone on its page, because the image is reduced to a full page minus its caption only, without the height of the heading (page 3 of `scripts/demo-elements.sh`). Doc 03 (Figures) does not cover this case.
- [x] (code: reported) later: with a caption that almost fills a page, the image is reduced to the space left, which can be close to nothing. Doc 03 (Figures) allows it; consider a minimum size.
- [x] (doc applied) later: a content file outside the project that points to an image inside it should fail with an error, never use a wrong image; read from the path logic, no test covers it (031 handles images outside the project).
- [x] (code: reported) later: FW-04 (EN and BG) still lists long tables across pages as not in v1, but doc 05 (Captions) and the code break tables across pages. The owner decides whether to remove it or say what is missing.
- [x] (doc applied) later: D-18 in doc 00 describes `line_gap` as `par(leading:)` without the exception for rows of a formula (docs 04, 07, 08).
- [x] (doc applied) later: doc 06 (Open point, keep rules): a figure inside another `keep_together` block that is higher than a page is still cut; "Figures are not affected" is true only for the figure's own block.
