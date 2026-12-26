# 028. Title page, boxes, vertical alignment

**Depends on:** 027, 048  
**Read (design docs):** `docs/design/04-config-and-styles.md`, `docs/design/06-page-layout.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Title page and boxes with valign; abstract; table cell styles.

## Scope

- `.titlepage` box using page body height; no header/footer; counts or not
- `kind: box` styles with border, padding, background, valign
- `abstract` and table header/cell styles with valign

## Acceptance (each item is a test or a verifiable result)

- [x] Title page content centred vertically when `valign: center`
- [x] Title page does not consume page 1 unless configured
- [x] `valign` on a paragraph style is rejected with `E-CFG-VALIGN` (config test)
- [x] Box padding and border appear in output
- [x] The gap after `{toc}` is tested with headings inside containers (`lastTOCStyle`, `internal/emit/emit.go`)
- [x] A test shows which `base` a heading inside a container leaves for the text after the container (doc 05, Layout model)

## Invariants covered

INV-PAGE-4, INV-PAGE-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Open points

- Decided (D-54): a heading inside `.titlepage`, or any other div, is an ordinary heading, so it gets a number and a TOC entry up to `layout.toc.depth`. On a title page that is not counted, the entry shows no page number (doc 06, INV-PAGE-4).

## Follow-ups

- [x] (fixed) fix-now: doc 05, Typst primitives (lines 127 to 133), says that headings, list items, paragraphs and first blocks of an item get their offset from `pad(left: ...)`, but the code uses `inset` and `outset` of the block (`pm-frame` and `pm-block`, `assets/typst/pgm.typ`), because a block in `pad` is not sticky (`spike/028-titlepage/out/results.txt`). Doc change only
- [x] (fixed) fix-now: doc 06, Title page, says that a title page gives no blank page at the end of the document and that `{pagebreak}` or `{pages}` directly after it gives no blank page. When that directive is the last thing in the document, the build prints an empty last page, with header and footer, as INV-PAGE-2 demands and as after ordinary text. Add this case to doc 06 and to `TestIntegrationTitlePagePlacement`; the code can stay
- [x] (fixed) fix-now: for `list_item` and headings of `kind: box`, doc 04 (Spacing model: the frame starts at the offset, the text after border and padding) contradicts doc 05 (INV-NUM-7: the marker is always at `marker_x`; an unnumbered title starts at `marker_x`). The code follows doc 04, so with 2pt border and 5pt padding the marker is 7pt to the right of `marker_x`, and a figure or div as first block of an item starts 7pt to the left of the item texts. Say in doc 05 which position is meant
- [x] (doc applied) later: a list item that starts with an empty div and then a paragraph: the paragraph becomes the text of the item, next to the marker, and a leading TAB has no effect. This fits "the blocks around it are neighbours" (doc 04), but doc 05 INV-NUM-9 and doc 03 INV-SRC-2 speak of the first block of the item. Add a sentence and a test
- [x] (code: reported) later: an empty `.columns` div prints nothing and gives no `E-EMIT-UNSUPPORTED`. This is right by doc 04 (an empty div of any class prints nothing), but no test covers it
- [x] (doc applied) later: doc 06 does not say how a title page that is too tall ends: on its last page the border and the background end with the content, not at the bottom of the page body, although INV-PAGE-5 calls the title page a box as high as the page body
- [x] (doc applied) later: a div with `keep_with_next: true` and without `keep_together` moves to the next page as a whole when its end and the next block do not fit, also when it is longer than a page, and leaves the rest of the page empty (seen with 30 paragraphs after 8 lines). No content is lost. Doc 06 INV-PAGE-6 should say so; `TestINV_PAGE_6_Divs` only mentions it in a comment
- [x] (doc applied) later: doc 03, Classes and keys, gives no order for a class error and a key error at the same fence (misplaced `.titlepage` with `n=2`). The code reports the class first, and `TestMisplacedTitlePageOtherChecks` expects that
- [x] (code: reported) later: for 029: `{layout}` directly after a title page must use the pending page break (`freshPage` in `internal/emit/emit.go`), otherwise `pageEnded` adds a second break and a blank page. Add it to the tests of 029
- [x] (doc applied) later: for 029: in a layout with several columns, `pm-draw-titlepage` makes the title page one column wide (tried with `set page(columns: 2)`), but doc 05 says that it always has the full text width. Add it to the acceptance of 029; its Scope also still says that the keep flags are in `pm-block`, now `pm-frame`
- [x] (doc applied) later: for 057: `isEmptyDiv` (`internal/emit/div.go`) must also skip an empty block quote, so that a div that holds only `>` is empty; today it is `E-EMIT-UNSUPPORTED`. Task 057 also still plans to use fenced divs as the unsupported node in `TestBuildUnsupportedContent` and `TestNotEmittedYet`, but divs are printed now; use a `.columns` div or a code block
- [x] (doc applied) later: the list of spikes in doc 02 (line 48) has no 028
- [x] (doc applied) later: doc 05, INV-NUM-7, says that `center` and `right` align up to the right edge; for a `kind: box` style the text ends border width + padding before it (doc 04). Doc 05 should say so
- [x] (doc applied) later: doc 05, Typst primitives, says `sticky: true` for headings, but the code uses the `keep_with_next` value of the style; they are equal only with the default heading styles
- [x] (doc applied) later: for 033: the sample title page of `pgm init` must write the document title as a paragraph with its own style, not as `# Title`, because a heading in `.titlepage` is numbered and has a TOC entry (D-54)
- [x] (code: reported) new-task: the front matter key `abstract` is parsed but never printed, and there is no message, so its text is lost silently. Decide whether it is printed (where, in style `abstract`) or rejected
- [x] (fixed) fix-now: doc 05, Layout model, the new item about `kind: box` ends with "For other styles there is no shift". Read literally this is wrong for every other style of `kind: box`, for example `body`: its text also moves right by border width + padding (doc 04, Spacing model; `pm-frame` in `assets/typst/pgm.typ`; `TestIntegrationBoxStyles` expects it for `bravo`). Say "For styles of `kind: paragraph` there is no shift". Doc change only
