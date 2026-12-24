# 023. Spacing and text styles in output

**Depends on:** 022, 009, 039, 040, 042  
**Read (design docs):** `docs/design/00-overview.md`, `docs/design/04-config-and-styles.md`, `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Apply style properties and emit computed gaps.

## Scope

- Library: font, size, colour, background, bold, italic, underline, alignment, `line_gap`, `tab_size`, keep flags
- Emitter: weak vertical space with `style.Gap` between sibling blocks; native spacing zero
- Headings with plain text are emitted natively with style `hN` and without a number (numbers: 024; labels: 026); `{#id}` and `{-}` are accepted without an error
- Base `line_gap` changes to `0.17em` (`assets/templates/base/styles.yml`)

## Acceptance (each item is a test or a verifiable result)

- [x] Golden: body followed by heading emits one weak `v` of 22pt for the 4pt/18pt example (doc 04, D-18)
- [x] First block in a flow gets no gap
- [x] Every style property of a sample style appears in the generated output
- [x] Integration: PDF builds with several styles (skipped without Typst)
- [x] No overlap at 0pt gap in Libertinus Serif and Noto Serif.
- [x] At the default configuration no two adjacent blocks touch or overlap.
- [x] Edges are measured per font family, as the maximum over its four variants, from the built-in probe plus text.edge_probe_extra, including the code font
- [x] Line height is identical for lines with and without tall glyphs
- [x] No overlap at 0pt gap for the fonts used by the base template (body and code font) at 9, 11, 14 and 24pt; the test is skipped with a clear message when a font is not installed.

## Invariants covered

INV-BE-2, INV-BE-3, INV-STY-5, INV-STY-6

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) new-task: doc 10 (Fonts) says the list `font.fallback` is supported, but the config schema has no such key and `pgm.typ` uses one family per style. The open line in 022 asked to decide this before 023, and it was not decided. Implement it (the edges of a family list must then be defined in doc 04) or remove it from doc 10
- [x] (code: reported) later: one missing font family gives `W-FONT-MISSING` twice, at `build/pgm.typ:17:17` (`pm-measure-edges`) and `build/pgm.typ:43:11` (`pm-draw`). The position follows doc 08 (location that cannot be mapped), but it tells the user nothing. Doc 10 speaks of one warning per family. Report each family once, without the library position, and state the rule in doc 08; the missing name of the fallback font is already a line in 022
- [x] (doc applied) later: doc 08 (Diagnostics, Mapping) says that a location in `pgm.typ` is mapped through the first trace frame in `build/body.typ`. An error raised while `pm-draw` runs has no such frame now: its trace ends at `while showing metadata element at build/pgm.typ:63`, so it is reported at `build/pgm.typ`. No Markdown source is known to cause one, and errors in the content of a block still map to the right line. State the limit in doc 08, and check it in 025, 026 and 031, which add library functions
- [x] (code: reported) later: 052 (Scope) says that `TestBuildUnsupportedContent` uses an indented paragraph and a heading; it now uses an indented paragraph and a block quote. 052 must also remove the new case `emphasis in a heading` of `TestNotEmittedYet`, and should test emphasis in a heading, because headings are emitted now and its Out of scope still gives them to 024
- [x] (doc applied) later: 029 (Scope) still lists `keep_with_next` and `keep_together` from styles, which 023 implements in `pm-draw`; only its integration test is left. Until then no test covers the keep flags of a heading: `TestStyleApplied` checks them only through `pm-p`
- [x] (doc applied) later: doc 10 (Fonts) makes a font "verified" when it passes the zero-gap matrix of spike 040, but that matrix has regular text and regular edges only, so it does not check bold and italic or the method of D-18. DejaVu Serif is "verified" on that basis. Extend the matrix to the four variants, or base the status on the tests of 023
- [x] (doc applied) later: D-18 (doc 00) says that bold and italic do not exceed the bottom edges, without naming fonts. It is not true for every font: Liberation Serif, a candidate in doc 10, has 0.2158em in regular and 0.2207em in bold. The code is right, because it takes the maximum of the bottoms too; limit the sentence to the measured fonts
- [x] (doc applied) later: doc 04 (`line_gap`) says that the value 0.17em awaits the owner's visual check in backlog 023; remove the sentence after the check (`scripts/visual-023.sh`)
- [x] (code: reported) later: the comment of `TestINV_STY_6` in internal/style/gap_test.go (line 340) says that "exactly one v per boundary" belongs to task 023 and is not tested; it is now tested by `TestINV_BE_3` and `TestINV_STY_6` in internal/emit. Name them there
- [x] (code: reported) later: no test fails when the edges are measured before `set text(lang:)` (INV-BE-2). The code is right, but moving the line in `pm-setup` passes all tests, because the probe has the same size in en, bg and sr in all six fonts tried. A check of the order in the source of `pgm.typ` would guard it
- [x] (code: reported) later: two lines in the Follow-ups of 022 are done here and can be ticked: the skip of `TestIntegrationMissingFont`, and the golden test with a heading after body text
- [x] (fixed) fix-now: doc 08 ("How blocks are drawn") says `set page` and `set document` must come before the `context` in `pm-setup`, but doc 06 needs page changes from `body.typ`, which is drawn inside it. Checked with Typst 0.15.1: `set page` (size, columns, header) and `set document` both work inside a document-wide `context`
