# 063. Stricter number checks and richer examples

**Type:** change  
**Depends on:** 035, 050  
**Read (design docs):** `docs/design/12-testing.md`, `docs/design/11-project-layout.md` (Examples shipped in the code repository), `docs/design/05-numbering-and-lists.md` (Ordered lists and `{continue}`; Captions; INV-NUM-5), `docs/design/06-page-layout.md` (TOC, lists of figures and tables), `docs/design/07-math-refs-bibliography.md` (Citations and bibliography)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Three `later` follow-ups of task 035 were reported but not done. Affected: `internal/cli/examples_test.go` and the projects in `examples/`.

1. `TestIntegrationExamplesNumbers` passes when numbers are missing. Task 035 recorded two cases:
   - With the numbers removed from all headings in `assets/typst/pgm.typ`, the book case still passes, because the table of contents also has `1.1.` before the title. The article has no `{toc}` and fails, as it should.
   - With the label word and number removed from all captions, both cases still pass, because references such as `Figure 1` match the same patterns. The patterns do not include the caption text.
2. No example has an ordered list with a typed start number (a list whose first number in the source is not 1), and no `.bib` file of the examples has a `crossref`.
3. `examples/article/article.md`, Procedure, says: Count "zero" when the bob passes the lowest point. The bob passes it twice in each period, so a reader who counts every pass measures ten periods, not twenty.

## Goal

`TestIntegrationExamplesNumbers` fails when the numbers of headings or captions are missing in the PDF. The examples also show a typed start number and `crossref`, and the counting step is exact.

## Scope

- `internal/cli/examples_test.go`:
  - Search for heading and caption numbers without the pages of `{toc}`, `{lof}` and `{lot}`. In the book they are in `front/preface.md`.
  - Require the caption text after the label word, the number and `caption_sep`, for figures, tables and schemes. Entries of `{lof}` and `{lot}` have no `caption_sep` (doc 06).
  - Keep the name of the test: the requirement table of task 038 cites it.
- `examples/article/` or `examples/book/` (one place for each is enough):
  - An ordered list with a typed start number other than 1, not directly after `{continue}`, which ignores typed numbers (doc 05).
  - A cited entry in `refs.bib` with `crossref` to a parent entry that is not cited itself. Mark made-up sources as such, like `example2025`.
- `examples/article/article.md`: the counting step says "in the same direction". The wording must make clear that this holds for every count after "zero" too.
- `testdata/golden/examples/`: update the files that change, and review the diff. The counting step is in `article/body.typ`.

## Out of scope

- Changes to `assets/`, to the code of `pgm` and to `docs/design/`
- The other features that the follow-up of task 035 lists as missing in the examples: heading levels 4 to 6, `xdata`, a CSL file, project fonts, a local template, `output.pdf_standard`, `text.smart_quotes`, the `refs` formats, a list of authors, `language: bg`
- `{chapter}` in the header of the book (task 062)

## Acceptance (each item is a test or a verifiable result)

- [x] `TestIntegrationExamplesNumbers` passes for both examples with real Typst and `pdftotext` (run, not skipped)
- [x] With the numbers temporarily removed from all headings in `pgm.typ`, the test fails for the article and for the book. The result is recorded in this file and the change is reverted
- [x] With the label word and number temporarily removed from all captions in `pgm.typ`, the test fails for the article and for the book. The result is recorded in this file and the change is reverted
- [x] Test: at least one example has an ordered list whose typed start number is not 1, and the PDF text shows that number before the text of its first item
- [x] Test: at least one example cites an entry with `crossref` to an entry that is not cited, and the PDF text of the bibliography shows a field inherited from the parent
- [x] `pgm check` still gives no message for both examples (`checkExample`), so no `W-CITE-UNUSED`
- [x] The counting step in `article.md` and in the golden `article/body.typ` has "in the same direction"
- [x] The diff of the golden files has only the changes of this task, and `TestGoldenExamples`, `TestINV_ARCH_1_Examples`, `TestIntegrationExamples` and `TestExamplesCoverage` are green
- [x] `go vet ./... && go test ./...` is green

## Results

Temporary changes of `assets/typst/pgm.typ`, one at a time, each run with `go test -count=1 ./internal/cli -run 'TestIntegrationExamplesNumbers$'` and then reverted (`git diff --stat assets/` is empty). Neither gave a compile error.

| Change | Article | Book |
|---|---|---|
| Heading numbers removed: in `show heading`, the arguments `it, if it.numbering != none { ... }, pm-appendix.get(),` replaced by `it, none, false,` | fails: `no heading has the number` "1.", "2.", "1.1." | fails: the same for "1.", "1.1.", "2.", "2.1.", "2.1.1.", "Appendix A" |
| Label word and number of captions removed: in `pm-draw-caption`, `let number = if it.numbering != none {` replaced by `let number = if false {` | fails: `no caption starts with` "Figure 1. ...", "Figure 2. ...", "Table 1. ...", "Scheme 1. ..." | fails: the same for Figures 1.1 and 2.1, Tables 2.1, A.1 and C.1, Scheme 2.1 |

## Invariants covered

INV-ARCH-1, INV-REF-5 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: in the PDF of `examples/article`, the heading "3.3. Completing the series" and its intro line are at the bottom of page 3, and the list 6 to 8 starts on page 4. Cosmetic; a different place or wording of the section avoids it.
