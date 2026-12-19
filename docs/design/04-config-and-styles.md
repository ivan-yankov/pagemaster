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
    line_gap: 0em               # clear space between line boxes inside a paragraph; 0 = lines touch; never negative; never added at a block boundary (see Spacing model)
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
  code:
    kind: box
    based_on: body
    padding: 2pt                # base default: at least 2pt for every box style with a border or background (see Spacing model)
  titlepage:
    kind: box
    based_on: body
    valign: center              # allowed only for box and table cells
    border: { width: 0pt }
    padding: 0pt
```

`kind` is `paragraph` (default) or `box`. Box adds `border`, `padding`, `valign`. Table cell styles may use `valign`. The built-in `code` style is a box style.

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
space = A.spacing.after_<rel> + B.spacing.before_<rel>
```

`space` is the length of the one weak vertical space emitted at the boundary (INV-STY-6). It is the plain sum at every boundary, whatever the kinds of A and B (D-18). There is no hidden or automatic spacing rule: no `line_gap` is added at a boundary, and whether a block is a text block or not does not matter for spacing. With `space` 0, the bottom edge of A touches the top edge of B.

- Base defaults: in the base template, for every ordered pair of built-in styles (A, B), `A.after_<rel> + B.before_<rel>` is greater than 0pt, with `rel` chosen by the same/other rule above for that pair, so no two adjacent blocks touch or overlap at the default configuration. Individual `before` or `after` values may be 0pt. At a configured `space` of 0pt, touching with zero clearance is acceptable; overlapping is not (D-21).
- Text edges: `pgm.typ` sets `set text(top-edge: "ascender", bottom-edge: "descender")` once for the whole document, so each line box of text runs from the font's ascender to its descender instead of the Typst defaults (`cap-height` / `baseline`). Reason: with the default edges, ascenders and accents of B and descenders of A cross the boundary at gap 0. Evidence (backlog 039, all 49 ordered pairs of paragraph, figure, table, display equation, code, bordered box and borderless box at gap 0, 11pt): with default edges 48 of 49 pairs overlap; with the new edges, borders inside the block and `code` padding 2pt, 0 of 49 overlap in Libertinus Serif and in Noto Serif (`spike/039-text-edges/out/summary.txt`, `spike/039-text-edges/out/pairs.json`).
- `line_gap` is the clear space between the line boxes of one paragraph: 0 means the lines touch. With the text edges above it is emitted as `par(leading: line_gap)` (in `pt`, INV-CFG-3), so the baseline pitch inside a paragraph is ascender + descender + `line_gap`. It is never negative (INV-STY-4) and never added at a block boundary; the `before`/`after` values never include it. Default: `0em`. Evidence (backlog 039, 11pt): the pitch of the old default (Typst default edges, `0.65em`) with Libertinus Serif is 14.388pt; with the new edges Libertinus Serif needs `line_gap` 0.168em (1.848pt) for the same pitch, Noto Serif would need -0.054em (-0.594pt), which is not allowed; with `line_gap` 0 Noto Serif lines are 14.982pt apart (`spike/039-text-edges/out/pitch-serif.values.txt`, `spike/039-text-edges/out/pitch-noto.values.txt`). Consequence: with `space` 0 the first line of B is one `line_gap` closer to the last line of A than two lines inside a paragraph; set `after`/`before` to get more space between blocks.
- Borders are drawn inside the block: the whole stroke lies within the block's frame, so a border never spills into a neighbour. Reason: Typst centres a stroke on the frame edge, so a centred border sticks out by half its width (0.4 to 0.5pt measured) into the neighbour. Evidence: backlog 039, serif with new edges, 34 of 49 pairs overlap with centred strokes and 7 with strokes inside, all 7 with B = code (`spike/039-text-edges/out/summary.txt`, `pairs-serif-new-centred`, `pairs-serif-new-inside`).
- Base padding of box styles: in the base `styles.yml`, every box style with a border or a background, including `code`, has a visible default `padding` of at least 2pt. Exception: `titlepage` (default `padding: 0pt`), because it has no visible neighbour. Reason: the code font may draw glyphs above its ascender (DejaVu Sans Mono `É` 1.48 to 1.58pt); the padding is visible space inside the box, not a hidden gap. Evidence: backlog 039, the 7 code overlaps go to 0 with padding 2pt in Libertinus Serif and Noto Serif; 3pt gives no further change (`spike/039-text-edges/out/summary.txt`, `pairs-*-new-inside-pad2`, `pairs-*-new-inside-pad3`).
- Known limitation: a font whose glyphs reach above its ascender can overlap the block above at a 0pt gap. Example: DejaVu Sans Mono as body text, where `É`, `Å`, `й`, `б` rise about 1.85pt above the ascender at 11pt (backlog 039, `spike/039-text-edges/out/pitch-mono.values.txt`: ascender − ink = −1.853pt; 14 of 49 pairs overlap with padding 2pt, `spike/039-text-edges/out/summary.txt`). For such a font, set `before` of that style to at least 2pt. Automatic detection and a warning are future work (FW-16).
- INV-STY-4: Missing component = 0. Negative values are config errors (`E-CFG-NEGATIVE`); this includes `line_gap`.
- INV-STY-5: The first block of a flow (document, box, list item, cell, page, column start) gets no leading gap. Gaps at a page/column break are dropped (weak spacing). Verified in backlog 003 (S0.3, `spike/003-layout/out/s03-zero.checks.txt`): `v(gap, weak: true)` is dropped at the start of the document, at the start of a container, after `pagebreak()` and `colbreak()`, and at natural page and column breaks; the next block starts at the top of the new page or column. No extra handling is needed.
- INV-STY-6: Gaps are computed once in Go and emitted as explicit weak vertical space: **exactly one** `v(space, weak: true)` per boundary, with `space` already summed. `style.Gap(a, b)` is the single Go function that computes `space`; it returns the plain sum `A.after_<rel> + B.before_<rel>` from the resolved styles of both blocks, and nothing else adds space at a boundary. Never emit a second `v` at the same boundary: two adjacent weak `v`s collapse to the maximum (4pt + 18pt gives 18pt), and a weak `v` next to a normal `v` adds. Native Typst spacing is set to zero in `pgm.typ` with `set block(spacing: 0pt)`, `set par(spacing: 0pt)`, and `show <elem>: set block(spacing: 0pt)` for `heading` and `quote` (and for every other element `pgm` renders natively). `set block` alone is not enough: the built-in show-set rules leave 28.05pt on headings and 46.2pt on block quotes. Custom show rules set `above`/`below` of their own blocks to 0. An explicit weak `v` replaces an element's own spacing. Reason: Typst collapses adjacent spacing by maximum, we require the sum. Evidence: backlog 003 (S0.3, `spike/003-layout/out/s03-zeroshow.checks.txt`, `s03-native.checks.txt`).
- Example: `body.after_other=4pt` then `h1.before_other=18pt` gives `space` = 22pt. The same `body` paragraph followed by a figure with `figure.before_other=18pt` also gives `space` = 22pt.

## Config validation checklist

Unknown key; wrong type; bad unit/colour; negative spacing or `line_gap`; missing `body`; parent cycle; margins larger than page; missing referenced file; missing font family (warning, see doc 10); numbering pattern uses unknown token; `valign` misuse.
