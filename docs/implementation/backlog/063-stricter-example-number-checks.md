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

- [ ] `TestIntegrationExamplesNumbers` passes for both examples with real Typst and `pdftotext` (run, not skipped)
- [ ] With the numbers temporarily removed from all headings in `pgm.typ`, the test fails for the article and for the book. The result is recorded in this file and the change is reverted
- [ ] With the label word and number temporarily removed from all captions in `pgm.typ`, the test fails for the article and for the book. The result is recorded in this file and the change is reverted
- [ ] Test: at least one example has an ordered list whose typed start number is not 1, and the PDF text shows that number before the text of its first item
- [ ] Test: at least one example cites an entry with `crossref` to an entry that is not cited, and the PDF text of the bibliography shows a field inherited from the parent
- [ ] `pgm check` still gives no message for both examples (`checkExample`), so no `W-CITE-UNUSED`
- [ ] The counting step in `article.md` and in the golden `article/body.typ` has "in the same direction"
- [ ] The diff of the golden files has only the changes of this task, and `TestGoldenExamples`, `TestINV_ARCH_1_Examples`, `TestIntegrationExamples` and `TestExamplesCoverage` are green
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-ARCH-1, INV-REF-5 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
