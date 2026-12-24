# 024. Heading numbering and table of contents

**Depends on:** 023, 019, 002, 003, 046, 047, 052  
**Read (design docs):** `docs/design/01-architecture.md`, `docs/design/04-config-and-styles.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/06-page-layout.md`, `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Numbered headings with hanging layout and `{toc}`.

Until this task is done, a numbered heading prints no number (023), so no release may be made between 023 and 024.

## Scope

- Native headings with numbering functions generated from patterns (or the fallback decided in task 002)
- Number, gap, title layout with measured width; multi-line hanging
- `{toc}` with depth, entry styles `toc_1..3`, title from locale
- Also touched: config decoding in `internal/config` (`layout.toc`, including integers, which the decoder does not support yet), `resolve.Check` (`E-NUM-LEVEL`, `E-I18N-LANG`), and `testdata/visual/023` (its level 4 to 6 headings need `{-}` or configured levels)

## Acceptance (each item is a test or a verifiable result)

- [x] Golden: all heading formats from `05` (flat roman, flat arabic, hierarchical)
- [x] Level-1 headings have no indent; deeper levels offset by `indent_step`
- [x] TOC entries show the same numbers as headings (integration test with text extraction when available)
- [x] TOC title comes from the locale file
- [x] An unnumbered heading shows no number and does not advance the counters
- [x] The title of an unnumbered heading starts at the `marker_x` of its level (`gap` and `min_width` do not apply), continuation lines start at the same x, and text under it starts at the `base` of its level
- [x] `layout.toc.depth` defaults to 3 and `layout.toc.leader` to `dots`; other valid values change the output; a depth outside 1 to 3 and an unknown leader are `E-CFG-VALUE` at the value, and a wrong type is `E-CFG-TYPE`
- [x] `{toc}` without `language` is `E-I18N-LANG` at the directive, in `pgm check` and `pgm build`
- [x] A numbered heading of a level without a pattern is `E-NUM-LEVEL` at the heading, in `pgm check` and `pgm build`, one error per heading
- [x] The gaps before, inside and after the TOC follow doc 08 INV-BE-3, also for a TOC without entries
- [x] An unnumbered heading has a TOC entry without a number, and the TOC title has no entry
- [x] TOC entry layout: an entry starts at `(k-1) * indent_step`, also when `{toc}` stands under a deeper heading; continuation lines hang; the page number is at the right edge of the last line
- [x] With `scope_indent: false`, body text under a heading of any level has offset 0, and the headings keep their own offset
- [x] Heading `align`: `center` and `right` align each line between `marker_x` and the right edge without hanging indent; `justify` justifies and keeps the hanging indent

## Invariants covered

INV-BE-4, INV-NUM-6, INV-NUM-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: `keep_with_next` of `toc_title` has no effect (doc 06 INV-PAGE-6; the base value is true, from `h1`): the title can stand alone at the page bottom with all entries on the next page, without a message. Cause: in `pm-draw-toc` (assets/typst/pgm.typ) `link(place, pm-draw(...))` wraps the block; without the `link` the title moves with the first entry. Reproduce: 36 paragraphs `text`, `{toc}`, `# A`, `# B`, with body in Libertinus Serif. Put the link inside the block and add a test
- [x] (fixed) fix-now: the page number of a TOC entry is not at the right edge (doc 06) when the last word of the title fits on the line but not together with the space and the page number: the word joiners in `pm-toc-line` (assets/typst/pgm.typ) forbid the break, so the number is printed in the margin, or outside the page for a longer word. Reproduce: `# ` and 70 letters `x` in 11pt Libertinus Serif; the number ends at 536.5pt, the right edge is 524.4pt. Let the number go to a new line in this case, or state the limit in doc 06; add a test
- [x] (fixed) fix-now: doc 06 (Table of contents) says an entry is laid out like a heading (doc 05), and D-47 gives headings `align: center` and `right`, but `pm-draw-toc` (assets/typst/pgm.typ) draws `toc_1..3` with these values left-aligned, without a message. Decision: the code follows D-47, `center` and `right` apply to entries as to headings; add a test
- [x] (doc applied) later: a heading number or `numbering.heading.min_width` wider than the text area pushes the titles and TOC entries off the page, with exit code 0 (`min_width: 600pt` on A4 gives pages without any heading text). Report it, or state it as a known limit in doc 05
- [x] (doc applied) later: doc 05 (Typst primitives, Heading) shows `box(width: H, number)`, but the code also sets the number to the left of its box; without that, a `center` or `right` heading moves the number inside the box (spike/024-headings-toc). Add it to doc 05
- [x] (doc applied) later: doc 06 does not say that the leader has a fixed space of 0.3em on each side, nor that `underline: true` in `toc_1..3` also underlines the leader and the page number (seen in the output). Decide the second and write both down
- [x] (doc applied) later: doc 08 (Library responsibilities) does not list the parameters `base` of `pm-p` and `numbered` of `pm-heading`, nor that `scope_indent` is not in `resolved.typ` because Go applies it in `base`
- [x] (doc applied) later: no doc says which step fills `Resolved.Labels`. It is `loadConfig` in internal/cli/check.go, not `config.Resolve`, because `i18n` imports `config`. Add it to doc 01 (Stages and contracts) or doc 10
- [x] (code: reported) later: 026: with `numbering.heading.levels: []`, or fewer levels than the appendix needs, INV-NUM-13 makes a numbered level-1 heading in an appendix `E-NUM-LEVEL`, although `numbering.appendix.pattern` gives it a format (INV-NUM-3). Decide the rule in doc 05 before 026 and adapt `checkHeadingLevels` (internal/resolve/headings.go)
- [x] (doc applied) later: 031: a footnote in a heading would also be drawn in its TOC entry and take a second number (D-22), because `pm-toc-line` uses `entry.body()`. Doc 06 has the rule only for the lists of figures and tables; add it for the TOC. Until 031 such a heading is `E-EMIT-UNSUPPORTED`
- [x] (doc applied) later: 025 and 028: `lastTOCStyle` (internal/emit/emit.go) also counts headings inside containers, but these are `E-EMIT-UNSUPPORTED` today, so the gap after the TOC is not tested with them. When containers are emitted, test it, and test which `base` such a heading leaves for the text after the container
- [x] (code: reported) later: `layout.toc.depth` accepts other YAML integer forms (`0x2`, `02`, `0b11`), which no doc mentions, and a too large integer is `E-CFG-VALUE` for 9223372036854775808 but `E-CFG-TYPE` ("expected a whole number, got number ...") for 99999999999999999999. Use one code and state the accepted forms in doc 04
- [x] (code: reported) later: 048 needs the integer decoding of 024 (its Scope says so), but its "Depends on" does not list 024
- [x] (doc applied) later: spike/024-headings-toc is outside the Scope of this task. Doc 02 describes `spike/` as experiments of tasks 001-004, but 023, 024, 039 and 040 have directories there too. Correct doc 02, or remove the spike and its reference in assets/typst/pgm.typ
- [x] (doc applied) later: a heading whose first word is so long that it does not fit on a line together with the number leaves the number alone on its line, and the title starts on the next one (seen with 48 letters `x` in `h1`). Prevented for TOC entries only; do the same in `pm-draw` (assets/typst/pgm.typ) or state it in doc 05
- [x] (code: reported) later: a TOC entry with a short word before a very long one (`A xxxx...`) leaves the short word alone on the first line. It follows doc 06, but looks odd
- [x] (doc applied) later: a hyphen or full stop at the end of a line in a TOC entry can extend up to about 2.2pt past the right edge, probably the default hanging punctuation of Typst; doc 06 does not mention it. The page number is not affected
- [x] (code: reported) later: the acceptance item "TOC entry layout" says that continuation lines hang, without the exception for `align: center` and `right` that D-47 now makes for `toc_1..3`; the rule is tested by `TestIntegrationTOCAlign`
