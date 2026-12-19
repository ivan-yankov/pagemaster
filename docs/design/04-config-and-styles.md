# 04. Configuration and styles

## Files

| File | Purpose |
|---|---|
| `pgm.yml` | project: title, language, content order, template, output, fonts |
| `layout.yml` | page, margins, headers/footers, numbering, offsets, TOC, refs |
| `styles.yml` | text and box styles |
| `locales/<lang>.yml` | optional overrides of localized labels (doc 10) |

Merge precedence (low to high): built-in `base` template, selected template, project files. Merge is by key (maps merge, lists replace).

- INV-CFG-1: YAML is parsed strictly; unknown keys are errors with a "did you mean" hint.
- INV-CFG-2: After `config.Resolve`, every property of every style has a concrete value (full defaults); later stages never handle "unset".
- INV-CFG-3: Lengths use units `pt mm cm in em`. `em` is relative to the style's own font size; lengths outside styles (`layout`, `numbering`) are relative to the `body` font size. `config.Resolve` converts every length to absolute `pt`; the emitter never writes `em` (D-17, doc 05 INV-NUM-6). Colours are `#rrggbb` or `#rrggbbaa`.

## pgm.yml (sketch)

```yaml
title: "Example"
language: bg
template: article          # built-in or ./templates/<name> inside the document project
content: [chapters/01.md, chapters/02.md]
bibliography: refs.bib
output: { file: example.pdf, pdf_standard: null }   # reserved
text: { hyphenation: off, smart_quotes: false }
fonts: { paths: [fonts], ignore_system: false }
```

## Styles

```yaml
styles:
  body:
    kind: paragraph
    font: { family: "Noto Serif", size: 11pt, color: "#000000", background: null }
    bold: false
    italic: false
    underline: false
    align: justify              # left | center | right | justify
    spacing: { before_same: 0pt, before_other: 0pt, after_same: 6pt, after_other: 6pt }
    line_gap: 0.65em            # extra space between lines inside a paragraph (also above a text block after a text block, see Spacing model)
    tab_size: 1.5em
    keep_with_next: false
    keep_together: false
  h1:
    based_on: body
    font: { size: 16pt }
    bold: true
    align: left
    keep_with_next: true
    spacing: { before_other: 18pt, after_other: 8pt }
  titlepage:
    kind: box
    based_on: body
    valign: center              # allowed only for box and table cells
    border: { width: 0pt }
    padding: 0pt
```

`kind` is `paragraph` (default) or `box`. Box adds `border`, `padding`, `valign`. Table cell styles may use `valign`.

### Built-in style names

`body h1 h2 h3 h4 h5 h6 list_item caption equation figure table table_header table_cell code quote footnote header footer toc_title toc_1 toc_2 toc_3 bibliography titlepage abstract`. Users add others freely.

### Markdown element to style

| Element | Style |
|---|---|
| paragraph | `body` (or the enclosing fenced-div class) |
| heading n | `hN` |
| list item | `list_item` |
| figure / table / display math / code | `figure` / `table` / `equation` / `code` |
| caption | `caption` |
| blockquote | `quote` |

## Inheritance

- INV-STY-1: Single inheritance via `based_on`. The root style (`body`) has no parent and is required.
- INV-STY-2: Flattening is per property; `spacing` fields inherit individually.
- INV-STY-3: Cycles, unknown parents, or `valign` on a non-box/non-cell style are errors.
- No contextual cascade, no multiple parents, no per-paragraph overrides (R-STY-4, R-STY-5).

## Spacing model (normative)

For adjacent sibling blocks A then B in one flow:

```text
rel   = same   if A.style == B.style   (style NAME identity, not property equality)
        other  otherwise
gap   = A.spacing.after_<rel> + B.spacing.before_<rel>
space = gap + B.line_gap   if A and B are both text blocks
        gap                otherwise
```

`space` is the length of the one weak vertical space emitted at the boundary (INV-STY-6). A configured gap is extra space on top of normal line spacing, as in word processors (D-18): with gap 0, the first line of B follows the last line of A at B's normal line spacing, like the next line of a paragraph.

Text and non-text blocks (decided by the block kind in the Document IR, not by the style):

| Text blocks (first and last edge is a line of text) | Non-text blocks |
|---|---|
| paragraph (including paragraphs in a fenced-div paragraph style), heading, list item, block quote | figure, image, table, display equation, code block, box (`kind: box` styles, including the title page), and any other block not listed as text |

- A text block is a block that `pgm` sets as a Typst paragraph (`par`) in a `kind: paragraph` style. Every block not in the text column is non-text. A boundary gets `B.line_gap` only when **both** sides are text blocks; if either side is non-text, `space` is the plain sum `gap`.
- Whose `line_gap`: always the `line_gap` of B (the block below the boundary), as resolved to `pt` for B's own font size (INV-CFG-3). Reason: in Typst the leading of a paragraph is the space above each of its lines after the first, and the space above B's first line is the same kind of space; using B's value makes the pitch from A's last line to B's first line follow B's own line spacing, independent of A. Evidence: with gap 0 and native spacing zero, two Libertinus 11pt paragraphs are 7.238pt apart baseline to baseline, while lines inside one paragraph are 14.388pt apart (7.238pt + `line_gap` 0.65em = 7.15pt); adding `B.line_gap` makes the two equal (backlog 003, `spike/003-layout/out/s03-zero.values.txt`).
- INV-STY-4: Missing component = 0. Negative values are config errors (`E-CFG-NEGATIVE`).
- INV-STY-5: The first block of a flow (document, box, list item, cell, page, column start) gets no leading gap. Gaps at a page/column break are dropped (weak spacing). Verified in backlog 003 (S0.3, `spike/003-layout/out/s03-zero.checks.txt`): `v(gap, weak: true)` is dropped at the start of the document, at the start of a container, after `pagebreak()` and `colbreak()`, and at natural page and column breaks; the next block starts at the top of the new page or column. No extra handling is needed.
- INV-STY-6: Gaps are computed once in Go and emitted as explicit weak vertical space: **exactly one** `v(space, weak: true)` per boundary, with `space` already summed (including `B.line_gap` for a text-to-text boundary). `style.Gap(a, b)` is the single Go function that computes `space`; it takes both blocks (style and whether the block is a text block) and nothing else adds `line_gap` at a boundary. Never emit a second `v` at the same boundary: two adjacent weak `v`s collapse to the maximum (4pt + 18pt gives 18pt), and a weak `v` next to a normal `v` adds. Native Typst spacing is set to zero in `pgm.typ` with `set block(spacing: 0pt)`, `set par(spacing: 0pt)`, and `show <elem>: set block(spacing: 0pt)` for `heading` and `quote` (and for every other element `pgm` renders natively). `set block` alone is not enough: the built-in show-set rules leave 28.05pt on headings and 46.2pt on block quotes. Custom show rules set `above`/`below` of their own blocks to 0. An explicit weak `v` replaces an element's own spacing. Reason: Typst collapses adjacent spacing by maximum, we require the sum. Evidence: backlog 003 (S0.3, `spike/003-layout/out/s03-zeroshow.checks.txt`, `s03-native.checks.txt`).
- `line_gap` is added at a boundary only between two text blocks, and then exactly once (B's value). It is never added next to a non-text block, and the `before`/`after` values themselves never include it. Text edges stay at the Typst defaults (`top-edge: "cap-height"`, `bottom-edge: "baseline"`), so `line_gap` inside a paragraph keeps its configured meaning.
- Example: `body.after_other=4pt` then `h1.before_other=18pt` gives `gap` = 22pt. Both are text blocks, so `space` = 22pt + `h1.line_gap`; with `line_gap: 0.65em` inherited from `body` and `h1` at 16pt that is 22pt + 10.4pt = 32.4pt. The same `body` paragraph followed by a figure with `figure.before_other=18pt` gives `space` = 22pt.

## Config validation checklist

Unknown key; wrong type; bad unit/colour; negative spacing; missing `body`; parent cycle; margins larger than page; missing referenced file; missing font family (warning, see doc 10); numbering pattern uses unknown token; `valign` misuse.
