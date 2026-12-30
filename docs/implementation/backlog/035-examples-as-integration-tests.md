# 035. Examples as integration tests

**Depends on:** 033, 029, 030, 031, 051, 056  
**Read (design docs):** `docs/design/11-project-layout.md`, `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Rich article and book examples that double as end-to-end tests.

## Scope

- `examples/article/`, `examples/book/` based on `pgm init` output, extended to use every feature
- Integration tests building both (skipped without Typst) and golden tests of generated Typst

## Acceptance (each item is a test or a verifiable result)

- [x] Both examples build to PDF
- [x] Extracted text contains expected numbering strings (e.g. `1.1.`, `(2.1)`) when a text-extraction tool is available
- [x] Golden Typst output stable across two runs (determinism)
- [x] Two builds of each example give byte-identical PDFs (D-37; skipped without Typst)
- [x] Every `{...}` directive and every numbering kind appears in at least one example

## Invariants covered

INV-ARCH-1

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) later: `TestIntegrationExamplesNumbers` (`internal/cli/examples_test.go`) does not prove some of the numbers it names. In the book, `1.1.` or `2.1.1.` before a title is also found in the table of contents: with the numbers removed from all headings in `pgm.typ` the book case still passes (the article case fails, as it should). The figure and table patterns are also met by references: with word and number removed from all captions every test of this file passes. Search the book text without the contents pages, and require the caption text or `caption_sep` after the number
- [x] (code: reported) later: the Scope says "every feature", but the examples leave out: an ordered list with a typed start number, heading levels 4 to 6 (`numbering.heading.levels`), `crossref`/`xdata`, a CSL file, project fonts, a local template, `output.pdf_standard`, `text.smart_quotes`, the `refs` formats, a list of authors and `language: bg` (the default of `pgm init`). The acceptance items do not need them. Add the cheap ones (typed start number, `crossref`) or list the exceptions in the Scope
- [x] (code: reported) later: `examples/article/article.md`, Procedure: "Count "zero" when the bob passes the lowest point" is not exact, because the bob passes it twice in each period. A reader who counts every pass measures ten periods, not twenty. Add "in the same direction" and update the golden file
- [x] (doc applied) later: a section reference at the end of a sentence is written without a full stop in the source (`{@sec:angle}` in `article.md`, `{@sec:results}` and `{@sec:methods}` in the book), because the number brings its own (`Section 2.`, accepted in doc 05 INV-NUM-4). Nothing in the examples explains this, and in the middle of a sentence it prints a stray full stop. Task 037 must describe it, with a heading pattern without the last full stop as the way out
- [x] (doc applied) later: the default citation style `iso-690-numeric` (doc 07, D-57) prints `(1)`, the same form as an equation number with the pattern `({n})` of the `article` template. The article example avoids it with `ieee`. Describe this in task 037, or reconsider the default for `article`
