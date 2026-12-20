# 04. Configuration and styles

## Files

| File | Purpose |
|---|---|
| `pgm.yml` | project: title, language, content order, template, output, fonts |
| `layout.yml` | page, margins, headers/footers, numbering, offsets, TOC, refs |
| `styles.yml` | text and box styles |
| `locales/<lang>.yml` | optional overrides of localized labels (doc 10) |

Merge precedence (low to high): built-in `base` template, selected template, project files. Merge is by key (maps merge, lists replace).

- INV-CFG-1: YAML is parsed strictly; unknown keys are errors (`E-CFG-UNKNOWN-KEY`) with a "did you mean" hint.
- INV-CFG-2: After `config.Resolve`, every property of every style has a concrete value (full defaults); later stages never handle "unset".
- INV-CFG-3: Lengths use units `pt mm cm in em`. `em` is relative to the style's own font size; lengths outside styles (`layout`, `numbering`) are relative to the `body` font size. `config.Resolve` converts every length to absolute `pt`; the emitter never writes `em` (D-17, doc 05 INV-NUM-6). Colours are `#rrggbb` or `#rrggbbaa`.

## pgm.yml (sketch)

```yaml
title: "Example"
language: bg
template: article          # built-in or ./templates/<name> inside the document project
content: [chapters/01.md, chapters/02.md]
bibliography: refs.bib
output: { file: example.pdf, pdf_standard: null }   # null (plain PDF) | a-2b | a-2u | a-3b | a-3u | a-4 (R-OUT-2)
text:
  hyphenation: false
  smart_quotes: false
  edge_probe_extra: ""     # default; characters appended to the built-in probe in pgm.typ; text edges are measured from the result per font family (see Spacing model)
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
    line_gap: 0.19em            # clear space between line boxes inside a paragraph; 0 = lines touch; never negative; never added at a block boundary (see Spacing model)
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

- INV-STY-1: Single inheritance via `based_on`. The root style (`body`) has no parent and is required; `body` must not declare `based_on` (`E-CFG-PARENT`). Every style except `body` must declare `based_on`; a style without it is an error (`E-CFG-PARENT`, message: the style needs `based_on`). There is no implicit parent. The check runs on the merged styles (base template, selected template, project files), so a project that only overrides properties of a built-in style does not repeat `based_on`: the key comes from the base template (D-25).
- INV-STY-2: Flattening is per property; `spacing` fields inherit individually.
- INV-STY-3: A missing `based_on` on a non-root style, `based_on` on `body`, cycles or unknown parents (`E-CFG-PARENT`), or `valign` on a non-box/non-cell style (`E-CFG-VALIGN`) are errors.
- No contextual cascade, no multiple parents, no per-paragraph overrides (R-STY-4, R-STY-5).
- Layers are merged first; flattening then runs on the merged styles. Only `body` must be complete in base (D-24).

## Spacing model (normative)

For adjacent sibling blocks A then B in one flow:

```text
rel   = same   if A.style == B.style   (style NAME identity, not property equality)
        other  otherwise
space = A.spacing.after_<rel> + B.spacing.before_<rel>
```

`space` is the length of the one weak vertical space emitted at the boundary (INV-STY-6). It is the plain sum at every boundary, whatever the kinds of A and B (D-18). There is no hidden or automatic spacing rule: no `line_gap` is added at a boundary, and whether a block is a text block or not does not matter for spacing. With `space` 0, the bottom edge of A touches the top edge of B.

- Base defaults: in the base template, for every ordered pair of built-in styles (A, B), `A.after_<rel> + B.before_<rel>` is greater than 0pt, with `rel` chosen by the same/other rule above for that pair, so no two adjacent blocks touch or overlap at the default configuration. Individual `before` or `after` values may be 0pt. At a configured `space` of 0pt, touching with zero clearance is acceptable; overlapping is not (D-21).
- Text edges: the line box of text runs between two constant edges measured per font family, not the Typst defaults (`cap-height` / `baseline`) and not `ascender` / `descender`. For every font family used by a style, including the font of `code` and inline code, `pgm.typ` measures the probe string (the built-in probe followed by `text.edge_probe_extra`, see the next bullet) with `measure()` at 100pt twice: `top` = height with `top-edge: "bounds"`, `bottom-edge: "baseline"`; `bottom` = height with `top-edge: "baseline"`, `bottom-edge: "bounds"`; both divided by 100pt (em ratios, normal font fallback on, D-16). It then sets `set text(top-edge: <top>em, bottom-edge: -<bottom>em)` for text in that family; both lengths are measured upwards from the baseline, so the bottom edge is the negated depth. Edges are never shared between families: the code style uses the edges of its own font, not those of the body font. Because the edges are constants, line height is the same for any content of a line in a given font and size. No font file is parsed in Go. Reason: with the default edges, ascenders and accents of B and descenders of A cross the boundary at gap 0 (backlog 039: 48 of 49 pairs overlap, `spike/039-text-edges/out/summary.txt`); with `ascender`/`descender` 5 of 10 fonts still overlap (DejaVu Sans Mono, DejaVu Serif, FreeSerif, Gelasio, Fira Sans at 11pt, backlog 040). Evidence (backlog 040, all 49 ordered pairs of paragraph, figure, table, display equation, code, bordered box and borderless box at gap 0, 10 fonts, 9/11/14/24pt, borders inside, `code` padding 2pt): 0 of 1960 pairs overlap, max intrusion 0.105pt (one anti-aliased pixel row) (`spike/040-measured-edges/out/intrusion-table.txt`); line height with and without tall glyphs is identical, 160 of 160 checks PASS (`spike/040-measured-edges/out/lineheight-<font>.checks.txt`). Code text with the body font's edges overlaps by up to 2.6pt (Crimson Text, `spike/040-measured-edges/out/residual.txt`).
- Probe string: the characters the edges are measured from. It is the built-in probe followed by the characters of `text.edge_probe_extra`. The built-in probe lives in `assets/typst/pgm.typ` and is never replaced: `ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ` (Latin and Cyrillic capitals with diacritics, descender letters, digits, brackets, monotonic Greek with accents). The same probe is used for every font family.
- `text.edge_probe_extra` (pgm.yml, string, default `""`): append-only. Its characters are appended to the built-in probe; no value removes or replaces a built-in character. The empty default is valid and means the built-in probe alone. Whitespace in the value is ignored. Users add characters, e.g. for Vietnamese or symbols; adding characters can only make the edges larger. A non-string value is a wrong-type config error (`E-CFG-TYPE`, Config validation checklist).
- `line_gap` is the clear space between the line boxes of one paragraph: 0 means the lines touch. With the text edges above it is emitted as `par(leading: line_gap)` (in `pt`, INV-CFG-3), so the baseline pitch inside a paragraph is (`top` + `bottom`) × font size + `line_gap`. It is never negative (INV-STY-4) and never added at a block boundary; the `before`/`after` values never include it. Base default: `0.19em` (2.09pt at 11pt), to be tuned visually in backlog 023. Evidence (backlog 040, 11pt, `spike/040-measured-edges/out/lineheight-<font>.values.txt`): with Noto Serif (base body font) `0.19em` gives a pitch of 14.982pt, within 0.02pt of the old Typst look (default edges, `0.65em`). The value that keeps the same pitch differs per family (about 0.01em to 0.22em); users of another body font set `line_gap` themselves. Consequence: with `space` 0 the first line of B is one `line_gap` closer to the last line of A than two lines inside a paragraph; set `after`/`before` to get more space between blocks.
- Borders are drawn inside the block: the whole stroke lies within the block's frame, so a border never spills into a neighbour. Reason: Typst centres a stroke on the frame edge, so a centred border sticks out by half its width (0.4 to 0.5pt measured) into the neighbour. Evidence: backlog 039, serif with new edges, 34 of 49 pairs overlap with centred strokes and 7 with strokes inside, all 7 with B = code (`spike/039-text-edges/out/summary.txt`, `pairs-serif-new-centred`, `pairs-serif-new-inside`).
- Base padding of box styles: in the base `styles.yml`, every box style with a border or a background, including `code`, has a visible default `padding` of at least 2pt. Exception: `titlepage` (default `padding: 0pt`), because it has no visible neighbour. Reason: the padding is visible space between the border or background and the text inside the box, not a hidden gap. It is a visual rule: with the measured text edges (the code font has its own edges) the text no longer needs it to stay inside the box. The overlap-free result of backlog 040 was measured with `code` padding 2pt (`spike/040-measured-edges/out/intrusion-table.txt`).
- Known limitation: characters outside the probe (built-in probe plus `text.edge_probe_extra`) can reach beyond the measured edges and overlap a neighbouring block at a 0pt gap. Examples (backlog 040, 11pt, `spike/040-measured-edges/out/outside-<font>.txt`, `outside-ink-<font>.txt`): Vietnamese capitals with stacked diacritics (Gelasio `Ẩ` 3.23pt above the top edge), Latin capitals with double diacritics (`Ǖ`, `Ṥ`), letters with a comma or cedilla below (`Ģ`, `Ķ`), historic Cyrillic letters (`Ҋ`) and symbols such as `⇶`. `pgm` gives no warning. The fix is to add such characters to `text.edge_probe_extra`, not to change `before`. Automatic extension of the probe from the characters of the document is future work (FW-16).
- INV-STY-4: Missing component = 0. Negative values are config errors (`E-CFG-NEGATIVE`); this includes `line_gap`.
- INV-STY-5: The first block of a flow (document, box, list item, cell, page, column start) gets no leading gap. Gaps at a page/column break are dropped (weak spacing). Verified in backlog 003 (S0.3, `spike/003-layout/out/s03-zero.checks.txt`): `v(gap, weak: true)` is dropped at the start of the document, at the start of a container, after `pagebreak()` and `colbreak()`, and at natural page and column breaks; the next block starts at the top of the new page or column. No extra handling is needed.
- INV-STY-6: Gaps are computed once in Go and emitted as explicit weak vertical space: **exactly one** `v(space, weak: true)` per boundary, with `space` already summed. `style.Gap(a, b)` is the single Go function that computes `space`; it returns the plain sum `A.after_<rel> + B.before_<rel>` from the resolved styles of both blocks, and nothing else adds space at a boundary. Never emit a second `v` at the same boundary: two adjacent weak `v`s collapse to the maximum (4pt + 18pt gives 18pt), and a weak `v` next to a normal `v` adds. Native Typst spacing is set to zero in `pgm.typ` with `set block(spacing: 0pt)`, `set par(spacing: 0pt)`, and `show <elem>: set block(spacing: 0pt)` for `heading` and `quote` (and for every other element `pgm` renders natively). `set block` alone is not enough: the built-in show-set rules leave 28.05pt on headings and 46.2pt on block quotes. Custom show rules set `above`/`below` of their own blocks to 0. An explicit weak `v` replaces an element's own spacing. Reason: Typst collapses adjacent spacing by maximum, we require the sum. Evidence: backlog 003 (S0.3, `spike/003-layout/out/s03-zeroshow.checks.txt`, `s03-native.checks.txt`).
- Example: `body.after_other=4pt` then `h1.before_other=18pt` gives `space` = 22pt. The same `body` paragraph followed by a figure with `figure.before_other=18pt` also gives `space` = 22pt.

## Config validation checklist

Unknown key (`E-CFG-UNKNOWN-KEY`); wrong type (`E-CFG-TYPE`, including a non-string `text.edge_probe_extra`; an empty string is valid); bad unit (`E-CFG-UNIT`) or colour (`E-CFG-COLOR`); negative spacing or `line_gap` (`E-CFG-NEGATIVE`); missing `body`; non-`body` style without `based_on`, `based_on` on `body`, unknown parent or parent cycle (`E-CFG-PARENT`); margins larger than page; missing referenced file; missing font family (warning, see doc 10); numbering pattern uses unknown token; `valign` misuse (`E-CFG-VALIGN`); `output.pdf_standard` not `null` and not one of `a-2b a-2u a-3b a-3u a-4` (`E-CFG-VALUE`).

### Config error codes

| Code | Meaning |
|---|---|
| `E-CFG-UNKNOWN-KEY` | unknown key |
| `E-CFG-TYPE` | wrong value type |
| `E-CFG-UNIT` | invalid length unit |
| `E-CFG-COLOR` | invalid colour |
| `E-CFG-NEGATIVE` | negative spacing or `line_gap` |
| `E-CFG-PARENT` | missing `based_on` on a style other than `body`, `based_on` on `body`, or unknown or cyclic `based_on` |
| `E-CFG-VALIGN` | `valign` on a style that is neither a box nor a table cell |
| `E-CFG-VALUE` | invalid value from a fixed set |
| `E-CFG-DUPLICATE-KEY` | the same key appears twice in one mapping |
| `E-CFG-SYNTAX` | the file is not valid YAML (position: line only) |
| `E-CFG-READ` | the config file cannot be read (no position) |
