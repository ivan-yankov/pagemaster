# 058. Page size, margin and column checks

**Type:** bug  
**Depends on:** 006, 020, 027, 029, 043, 048  
**Read (design docs):** `docs/design/04-config-and-styles.md` (Files, INV-CFG-3, Positions of merged-style errors, Config validation checklist, Config error codes, Positions of page layout errors), `docs/design/06-page-layout.md` (Page size, Page layouts, Title page, INV-PAGE-1, INV-PAGE-7), `docs/design/03-source-format.md` (Context checks, Classes and keys), `docs/design/05-numbering-and-lists.md` (Layout model), `docs/design/01-architecture.md` (Dependency rules, Stages and contracts, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of tasks 027 and 029 (the same gap is noted in 048). Page sizes, margins and numbers of columns are not checked, although doc 04 (Config validation checklist) lists "margins larger than page". Text is lost or misplaced without a message.

Affected components: the layout loader and `config.Resolve` (`internal/config`), and the check of `.columns` in `resolve.Check` (`internal/resolve/directives.go`).

Project for the reproduction: `pgm.yml` with `language: en`, `content: [a.md]` and `output: { file: d.pdf }`; `a.md` with the text `alfa`; a `layout.yml` as in the table. Run `pgm build`.

| # | Input | Actual | Evidence |
|---|---|---|---|
| 1 | `page: { width: 0mm }` | the PDF page is 3pt wide and has no extractable text | reproduced for this task |
| 2 | `page: a5`, `margins: { left: -10mm, top: -20mm }` | `alfa` is missing from the extracted text | reproduced for this task |
| 3 | `page: a5`, `margins: { top: 150mm, bottom: 100mm }` | the text is printed below the footer (`alfa` at y 425pt to 437pt of 595pt, the page number above it) | reproduced for this task |
| 4 | the values of 1 to 3 in an entry of `page_layouts`, reached with `{layout name}` | the text of that page is lost, cut off or below the footer | recorded in 029 |
| 5 | `layout.columns: 60`, or `::: {.columns n=60}` | one word per line in one narrow column; the gaps alone are wider than the text area | recorded in 029 |
| 6 | `::: {.columns n=100000000}` | the build takes 18 s | recorded in 029 |

Rows 1 to 3 exit with code 0 and no message except an unrelated `W-FONT-MISSING`; 029 recorded exit code 0 and no message for rows 4 and 5. Reproduce rows 4 to 6 before changing anything.

Expected for all rows: an error at a key, or at the `.columns` fence, that the user can edit; exit code 1; no PDF. `pgm check` reports the same error.

Causes, found by reading the code:

- The loader checks only the unit of `page` and `margins` values. `nonNegativeLayoutKeys` (`internal/config/negative.go`) does not have them.
- `checkColumns` (`internal/config/page_layouts.go`) and `checkColumnCount` (`internal/resolve/directives.go`) have only a lower limit and the 64-bit limit. `TestDivKeys` pins `n=9223372036854775807` as valid.
- `config.Resolve` compares nothing after `fillPageLayouts`. `Layout` keeps positions only for `header.style` and `footer.style`, so an error found after the merge has no position for `page`, `margins` or `columns` yet.

## Goal

A page size, margin or number of columns that leaves no usable text area is an error in `pgm check` and `pgm build`, at a place the user can edit. This holds for the document's own layout, for the filled `page_layouts` entries and for `.columns`.

## Before starting

The rule and the error positions are not decided. The owner decides the points below, then `doc-keeper` changes the design docs. Do not start tests or code before that. Every "suggested" is a proposal of this task, not a decision.

### Decisions of the owner

1. Single values, which the loader can check:
   - `page.width` and `page.height`: 0 or negative is an error. Suggested: `E-CFG-NEGATIVE` for a negative value and `E-CFG-VALUE` for 0, at the start of the value.
   - Margins: negative is an error. Suggested: `E-CFG-NEGATIVE` at the start of the value; 0 stays valid.
2. Margins against the page: `left + right` against the width, `top + bottom` against the height, after the merge and after `em` is converted.
   - Suggested: `E-CFG-VALUE`, one error per direction.
   - Is any text area above 0 enough, or is there a smallest one? Suggested: a smallest one, because a text area of 1pt also loses text; the size is open.
3. Columns against the text width: the gap is 1.5em of `body` (INV-PAGE-7), so the column width is `(text width - (n - 1) * gap) / n`.
   - (A) The column width must be above 0. Simple, but it still accepts useless columns: on a5 with the base margins and an 11pt body, 17 columns pass and are about 0.8pt wide.
   - (B, suggested) The column width must have a smallest value, for example a number of `em` of `body`; the size is open.
   - A fixed upper limit for `n` in addition is probably not needed: A and B both reject row 6.
4. Position of an error found after the merge. Several keys take part, and they can come from different layers. Suggested, following D-39:
   - the key in the highest layer among the keys that take part, so that a project `page: { width: 40mm }` over the base margins is reported at the project's `width`, not in `(built-in)/`;
   - in the same layer, a key of the `page_layouts` entry before a key of the document;
   - a fixed order for the remaining ties (open), and the `page` key when the size comes from a name such as `a5`.
5. Filled `page_layouts` entries:
   - Is an entry checked when no `{layout}` uses it? Suggested: yes, because it is a configuration error that does not depend on the content.
   - An entry that takes all values of a wrong direction from the document. Suggested: only the error of the document, so that one mistake gives one error.
   - Does wrong page or margin geometry skip the column check of the same layout? Suggested: yes, for the same reason.
6. `.columns`:
   - Code and position. Suggested: `E-SRC-DIV-KEY` at the opening fence, as for every other invalid `n`.
   - Which width counts. The exact width is known in Go only outside list items, because the width of a marker is measured by Typst (doc 05). Suggested: the text width of the active layout, or its column width when it has several columns, reduced for enclosing `.columns` divs. Offsets, list items, borders and padding are not subtracted and are stated as a known limit in doc 03.
   - In a title page the full text width counts, because it always has one column (doc 06).
   - When the active layout is unknown (doc 03, Context checks), suggested: the check is skipped.

### What the docs must say

- Doc 04: the rule in the Config validation checklist, in place of "margins larger than page"; the codes in Config error codes; the positions in Positions of page layout errors, both for the loader and for errors found after the merge.
- Doc 06: Page size and Page layouts (values, the smallest text area, filled entries) and INV-PAGE-7 (the limit of columns).
- Doc 03, Classes and keys: the upper limit of `n`, which now is only the 64-bit one, and the known limit of the check.
- Doc 00: a decision log entry that refines D-39, D-49, D-53 and D-55.

## Scope

- `internal/config`: the value checks in the loader, the positions of the `page`, `margins` and `columns` keys per layer, and the check after the merge for the document's own layout and the filled entries
- `internal/resolve/directives.go`: the check of `n`. Use one function for the column rule in both packages, and the column gap that the emitter uses (`columnGap` in `internal/emit/resolved.go`), without a second definition of 1.5em
- Tests in `internal/config`, `internal/resolve` and `internal/cli`; `TestDivKeys` changes where doc 03 changed

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- A config key for the column gap, and balanced columns
- Header or footer text that is too tall for its margin (known limit in doc 06)
- Headings, numbers, images or tables that are wider than their column
- Names of `page_layouts` entries that `{layout}` cannot select (follow-up of 048)

## Acceptance (each item is a test or a verifiable result)

- [x] Regression tests that reproduce rows 1 to 6 fail before the fix and pass after: `pgm check` and `pgm build` give the error of the docs with exit code 1, and `pgm build` writes no PDF. They need no Typst after the fix

Page and margins, each for the document's own layout and for a `page_layouts` entry:

- [x] `width`, `height` and each of the four margins with a negative value, and `width` and `height` of 0, give the code and position of doc 04, also with the units `em` and `in`
- [x] A margin of 0 gives what doc 04 says
- [x] `left + right` and `top + bottom` just below, at and just above the limit give what doc 06 says, also with a named page size, with mixed units and with `em`, which follows the `body` font size
- [x] Both directions wrong give what doc 04 says

Positions after the merge:

- [x] Page size and margins from different layers (base and project, template and project) and from one file give the position of doc 04; a value in the project that causes the error is never reported in `(built-in)/`
- [x] An entry that sets only `page`, only `margins` or only `columns`, and is wrong together with values of the document, gives the position of doc 04
- [x] An entry that takes all wrong values from the document, an entry that no `{layout}` uses, and an entry with a `null` value give what doc 04 or 06 says

Columns:

- [x] `layout.columns`, `columns` of an entry and `n` of `.columns`: the largest allowed number passes and one more is an error; the limit changes with the page width, the margins and the `body` font size
- [x] `.columns` in the document's own layout, after `{layout name}`, after `{layout default}`, in a layout with several columns, in another `.columns` div, in a list item, in a box and in a title page gives what doc 03 says
- [x] After an unknown `{layout}` name, `.columns` gives what doc 03 says
- [x] `n=100000000` and `n=9223372036854775807` give one error each, without an overflow and without a noticeable delay
- [x] A `{colbreak}` in a `.columns` div with too many columns causes no second error

Other results:

- [x] Every message names the values that do not fit, and every hint gives a change that removes the error when it is applied
- [x] The base template and all valid layouts of the existing tests give no new error
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-PAGE-1, INV-PAGE-7, INV-CFG-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] new-task: a `font.size` of 0 or below is not checked by the loader or after the merge (found by reading `internal/config/negative.go` and `flatten.go`). For `body` it also makes the 5em limits of D-64 zero or negative, so a layout without a usable text area can pass. Doc 04 needs a rule first.
- [x] (fixed) doc 03 (Classes and keys, Upper limit of `n`) contradicts itself for a `.titlepage` div with an error of its own (`{.titlepage n=2}`, or a misplaced `.titlepage`): "In a title page it is always the full text width", but "A faulty outer div without the class `columns` changes nothing: the known width around it still counts". The code uses the full text width (`div` in `internal/resolve/directives.go`), so with `layout.columns: 2` on a4 an inner `n=6` passes, while the second sentence allows only 3. State the exception for `.titlepage` in doc 03, and add both cases to `TestColumnsLimitInContainers` or `TestColumnsLimitInFaultyDiv`; no test covers them.
- [ ] later: when one size name (`page: a5`) is wrong in both directions, each of the two hints ("use a larger page, e.g. ...") enlarges only its own direction and repeats the wrong value of the other one, so applying either hint leaves the other error (`areaHint`, case `keyPage`, in `internal/config/page_limits_merged.go`). One size that is right in both directions would be better.
- [ ] later: the hint "remove the fences of this .columns div and keep its content" (`columnsHint` in `internal/resolve/directives.go`) leaves a `{colbreak}` of that div with an error of its own when the active layout has one column. The hint could also name the `{colbreak}`.
