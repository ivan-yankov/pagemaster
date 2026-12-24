# 025. Lists and offsets

**Depends on:** 024, 020, 003, 046  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`, `docs/design/08-typst-backend.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Ordered and bullet lists with the normative offsets and hanging indent.

## Scope

- `pm-item`: marker, `marker_min_width`, `gap`, `indent_step`, `scope_indent`, tab first-line indent
- Bullet cycle, ordered patterns per level, `{continue}` from checks
- Fix round, approved by the owner: `internal/md/parse.go`, content offset of list items whose marker is indented by 1 to 3 columns; and the indent flag of the first paragraph of an item (INV-SRC-2)

## Acceptance (each item is a test or a verifiable result)

- [x] Golden output for the normative example in `requirements.en.md` section 4, from both source variants (indented and not): identical output
- [x] Body text under a numbered scope starts at the scope offset; a leading TAB adds `tab_size`
- [x] All offsets in length units; same result with a monospace font style
- [x] Widest marker in a level aligns the level's texts; a marker wider than `marker_min_width` widens the whole level (no warning, D-19)
- [x] An item whose body starts with a block, or is empty: the marker stands alone on its own line at `marker_x`. Tested with nested lists, which keep their own `marker_x`, with a heading and with an empty item. Blocks not emitted yet stay `E-EMIT-UNSUPPORTED` at the block; their cases are in 026 (display equation, figure, table) and 031 (code).
- [x] `{continue}` continues numbering across intermediate text

## Invariants covered

INV-BE-5, INV-NUM-6 to INV-NUM-12

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 05, Layout model contradicts itself: "A paragraph after a nested list starts at the `marker_x` of the item that contains it", but a heading inside that item sets `base` until the item ends. The code and `TestINV_NUM_10_HeadingInItem` (`bodyd`) let the heading win. Add this exception to the sentence in doc 05
- [x] (fixed) fix-now: an item with an empty marker line followed by a TAB line (`-`, then `<TAB>text`) loses the TAB silently: `md` sets `Indent` on the paragraph, but `list` in `internal/emit/emit.go` ignores it for the first paragraph of an item. INV-NUM-9 says a leading TAB adds `tab_size`, and INV-SRC-2 excludes only text on the marker line. State the rule for this case in doc 05 or doc 03 and add a test
- [x] (fixed) fix-now: `internal/md/parse.go:249` (older code, outside the Scope of this task): `skipIndent` never returns nil, although its comment says so, so `li.Offset` gets the indent twice when nothing was skipped. After a list marker indented by 1 to 3 columns, later blocks fall out of the item without a message: ` 1. a`, blank line, `    b`, and also a nested list (`   1) a`, `      - c` prints `c` at level 1). The same happens with a TAB indent of 1 to 3 columns inside an item. This breaks INV-SRC-3 and INV-NUM-6. In a scratch copy, the condition `w > 3` fixed all cases tried and the `internal/md` tests passed. Add regression tests for bullets, ordered and nested lists
- [x] (fixed) fix-now: acceptance item 5 has no position test for a display equation and a figure as first block; they are `E-EMIT-UNSUPPORTED` until 026, and code until 031. 026 depends on this task, so the item cannot pass as written. The owner decides whether these cases move to the acceptance lists of 026 and 031, which do not have them now
- [x] (code: reported) new-task: every ordered item carries all markers of its list (INV-NUM-8, doc 08 `pm-item`), so size, time and memory of a build grow quadratically. Measured with one list: 250 items 0.6 s, 0.5 MB `body.typ`, 130 MB memory; 500 items 1.9 s, 2.0 MB, 434 MB; 1000 items 6.8 s, 7.9 MB, 1.6 GB. Pass the markers once per list; this changes docs 05 and 08
- [x] (doc applied) new-task: doc 05, Layout model gives no x position for a block other than a paragraph, heading, list or `{toc}` that is not first in its item (display equation, figure, table, code): `base` or `text_x`. Decide it before 026 and 031 emit these blocks
- [x] (doc applied) later: doc 05, Typst primitives, List item still says of `center` and `right` only that the marker must stay at `marker_x` and "backlog 025 tests it". Describe the method of `pgm.typ` (`pm-first-line-rest`: a `1fr` box measures the free width of the first line, and the marker moves back by it, or by half of it for `center`) and name the test `TestINV_NUM_7_ListAlign`
- [x] (doc applied) later: doc 08, Library responsibilities gives `pm-p(style, indent: false)` without the parameter `base`, which the emitter passes for text in a scope
- [x] (code: reported) later: an item that starts with something that gives no block, such as a footnote definition: `internal/md/parse.go` treats the paragraph after it as the first block of the item, so it never gets the indent flag. INV-SRC-2 does not name this case and no test covers it
- [x] (doc applied) later: doc 05, "List item whose body starts with a block" does not name a table in its list of blocks, but 026 now requires it; and Typst primitives says 025 tests the marker line with nested lists and empty items, but it also tests a heading
- [x] (doc applied) later: the headers of the task files 025 and 031 miss documents their acceptance now uses: 025 does not list doc 03 and INV-SRC-2, INV-SRC-3; 031 does not list doc 05
- [x] (code: reported) later: a word at the start of an item that is wider than the text area goes to the line below the marker and overflows the text area (reported by typst-engineer, not verified by a test)
