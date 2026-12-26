# 027. Page setup, headers, footers, page numbering

**Depends on:** 023, 004, 048, 049  
**Read (design docs):** `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Page size, margins, header and footer templates, page numbering sections, `{pagebreak}`.

## Scope

- Layout application in library; placeholders `{page} {pages} {title} {author} {date} {chapter}` (`{chapter}` per D-22, doc 06)
- `{pages format=... start=...}` sections
- `{pagebreak}`

## Acceptance (each item is a test or a verifiable result)

- [x] Named sizes and custom sizes; four margins
- [x] Unknown placeholder is an error at check time
- [x] Roman then arabic sections with restart
- [x] `{pagebreak}` on an already empty page still breaks
- [x] First page header/footer option

## Invariants covered

INV-PAGE-1, INV-PAGE-2, INV-PAGE-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a very large page number start is accepted by `pgm check`, but the build hangs: `{pages format=roman start=9223372036854775807}` was still running after 2 minutes with 7.8 GB of memory, because Typst writes one M with a line above it for each million. `start=100000000` builds without a message and prints lines of M in the footer; arabic with the 64-bit limit is `E-TYPST-COMPILE` at `build/pgm.typ`, without a source line. The same holds for `layout.page_numbering.start`. Set an upper limit in docs 03, 04 and 06, and check it in `checkPages` (`internal/md/directives.go`) and `checkPageStart` (`internal/config/page_setup.go`)
- [x] (fixed) fix-now: with `text.smart_quotes: true` the header prints another text than the heading, without a message: `# He said "hi"` has curly quotes on the page and straight ones in `{chapter}`, but a heading with a reference has curly ones in both. `chapterText` (`internal/emit/emit.go`) writes a string, and Typst applies smart quotes only to markup. Doc 06 (Placeholders) and doc 08 (Chapter text) must say which is right; add a test
- [x] (fixed) fix-now: doc 06 INV-PAGE-3 says that `{pages}` restarts the page counter, but `pm-pages` and `pm-page-number` (`assets/typst/pgm.typ`) leave `counter(page)` alone and compute the number from markers. The printed numbers are right; raw Typst that reads `counter(page)` and the page labels of the PDF see physical pages. Say in doc 06 that the printed number restarts, and note this limit
- [x] (fixed) fix-now: doc 04 (Positions of page layout errors) contradicts D-39 (an error must point to a key the user can edit): a project whose `styles.yml` makes `header` a `kind: box`, without `layout.header.style`, gets two errors at `(built-in)/templates/base/layout.yml:20:5` and `:26:5` (`footer` inherits the kind), and the hint recommends the styles `header` and `footer` that are wrong. Report it at the `kind` or `based_on` key that makes the style a box; doc 04, `checkHeaderStyles` (`internal/config/page_setup.go`) and the case "the default style becomes a box" of `TestHeaderFooterStyleErrors`
- [x] (code: reported) new-task: page and margin values are not checked, although doc 04 (Config validation checklist) lists "margins larger than page"; this task applies them, so the output is wrong without an error. `page: a5` with `top: 150mm, bottom: 100mm` prints the text below the footer; `left: -10mm, top: -20mm` puts the text off the page; `page: { width: 0mm }` or a negative width gives a page 3pt wide. Define the rule and the error positions for the merged document layout and for the filled `page_layouts` entries, before 029 (also a follow-up of 048)
- [x] (doc applied) later: doc 08 (Library responsibilities) does not list `pm-pages(format, start)`, which `body.typ` calls
- [x] (doc applied) later: doc 06 (Placeholders) and D-22 say that the header queries `<pm-chapter>`; `pm-chapter` also queries the level-1 headings and uses their page, because the metadata after a heading can land on the next page (`spike/027-page-sections`). The printed result follows the rule; add this and its reason to doc 06
- [x] (doc applied) later: `{chapter}` for headings with inline code, math or footnotes has no test, because the emitter rejects them. `chapterText` keeps inline code and footnotes as nodes, so it will break docs 06 and 08 (plain text, no footnote) once they are emitted. Add acceptance items to 031 (inline code, footnote) and 056 (math), which now excludes headers and points to 027
- [x] (doc applied) later: docs 03 and 06 do not say whether `{layout name}` breaks an empty page, such as at the start of the document or after `{pagebreak}` or `{pages}`; decide it before 029. Doc 06 also gives the page number format only for the table of contents, not for `{lof}` and `{lot}`
- [x] (doc applied) later: a line break in `title`, `author` or `date` (`title: "A\nB"`) breaks the line in the header; doc 06 (Placeholders) does not say whether it is kept or becomes a space
- [x] (doc applied) later: `align: center` of the style `header` in `assets/templates/base/styles.yml` has no effect any more (doc 06, Placement); remove it or explain it there
- [x] (doc applied) later: doc 06 (Placement) does not define the vertical alignment of columns with different numbers of lines; now a short header text is on the last line of a longer one
- [x] (doc applied) later: the list of `spike/` directories in doc 02 does not have 027
- [x] (doc applied) later: docs do not say how a title page that is not counted (INV-PAGE-4) is subtracted from page numbers, which INV-PAGE-3 computes from the physical page; decide it in 028
- [x] (doc applied) later: doc 08 INV-BE-6 says that smart quotes are emitted from the configuration, without the exception for header and footer texts and metadata of docs 04 and 06
- [x] (doc applied) later: D-53 says that `{chapter}` "looks as in the heading", but doc 06 drops emphasis and prints inline code as plain text; doc 06 is the precise version
- [x] (doc applied) later: docs do not say whether a page that holds only `{appendix}` is empty for `{pages}`
