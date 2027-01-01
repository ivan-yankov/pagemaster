# 04. Configuration and styles

## Files

| File | Purpose |
|---|---|
| `pgm.yml` | project: name, document metadata (title, subtitle, author, date, keywords), language, content order, template, output, fonts |
| `layout.yml` | page, margins, columns, named page layouts, headers/footers, headings that start a page (`layout.page_start_levels`), numbering (also `numbering.heading.enabled`), offsets, TOC, title page, refs; all keys with their base values: docs 05 and 06 |
| `styles.yml` | text and box styles |
| `locales/<lang>.yml` | optional overrides of localized labels (doc 10) |

Merge precedence for `layout.yml` and `styles.yml` (low to high): built-in `base` template, selected template, project files. `pgm.yml` exists only in the project: templates have none (doc 11), and its values are laid over the code defaults (see "pgm.yml defaults"). Merge is by key (maps merge, lists replace). A property set to YAML `null` counts as not set and adds nothing to the merge: the value from the lower layer stays. A higher layer therefore cannot reset a value that a lower layer sets back to none; for example, `font: { background: null }` in the project does not remove a `font.background` set by the template. A style name in `styles.yml` with a `null` value (`x:`) is the same as `x: {}`: it declares the style in that layer and sets no properties. The properties from lower layers stay, and the style name key counts as declared in that layer (see "Positions of merged-style errors"). An entry of `layout.page_layouts` with a `null` value (`wide:`) is likewise the same as `wide: {}`: it declares the entry and sets nothing. In `pgm.yml`, a `null` value gives the code default.

Example for a list: `layout.page_start_levels` in the project replaces the whole list of the template, so `[1]` over `[1, 2]` gives `[1]`, and `[]` switches the setting off. `null` keeps the list of the template. `numbering.heading.enabled` is a single value: the highest layer that sets it wins, and `null` keeps the value from the lower layer.

Only these exact file names are read. Some common wrong names, such as `layout.yaml`, are the error `E-PRJ-FILE-NAME` (see "Misnamed config files").

- INV-CFG-1: YAML is parsed strictly; unknown keys are errors (`E-CFG-UNKNOWN-KEY`) with a "did you mean" hint.
- INV-CFG-2: After `config.Resolve`, every property that applies to a style has a concrete value. The common properties apply to every style. The box properties apply as stated under "Kind-specific properties". Properties that do not apply are unset, and later stages never read them. `bibliography_style` and every `text.*`, `fonts.*` and `output.*` property has the value set in the project's `pgm.yml`, otherwise its default from the table "pgm.yml defaults". The only property whose default is "none" is `output.pdf_standard`: unset means plain PDF, and this is a valid final value. Other `pgm.yml` keys (such as `name`, `title`, `language`) have no default and may be unset; only `content` is required by `pgm check` and `pgm build` (see "Missing and empty content").
- INV-CFG-3: Lengths use units `pt mm cm in em`. `em` is relative to the style's own font size; lengths outside styles (`layout`, `numbering`) are relative to the `body` font size. `font.size` itself cannot be given in `em`, because `em` is relative to the font size; an `em` value there is an error (`E-CFG-UNIT`). `config.Resolve` converts every length to absolute `pt`; the emitter never writes `em` (D-17, doc 05 INV-NUM-6). Colours are `#rrggbb` or `#rrggbbaa`.

## pgm.yml (sketch)

```yaml
name: example              # project name, gives the default of output.file; only pgm init copies it to title (doc 11)
title: "Example"           # document metadata: title to keywords, see "Document metadata"
subtitle: "A subtitle"
author: "A. Author"        # or a list: ["A. Author", "B. Author"]
date: 2026-12-23           # any text, kept as written; needs no quotes
keywords: [typesetting, Markdown]
language: bg
template: article          # built-in or ./templates/<name> inside the document project
content: [chapters/01.md, chapters/02.md]
bibliography: refs.bib
bibliography_style: iso-690-numeric   # default; a built-in Typst style name, or a path ending in .csl (doc 07)
output: { file: example.pdf, pdf_standard: null }   # file: name inside build/, may be omitted; pdf_standard: null (plain PDF) | a-2b | a-2u | a-3b | a-3u | a-4 (R-OUT-2)
text:
  hyphenation: false
  smart_quotes: false
  edge_probe_extra: ""     # default; characters appended to the built-in probe in pgm.typ; text edges are measured from the result per font family (see Spacing model)
fonts: { paths: [fonts], ignore_system: false }   # the defaults; pgm init writes ignore_system: true (D-74)
```

### pgm.yml defaults

| Key | Type | Default | Note |
|---|---|---|---|
| `bibliography_style` | string | `iso-690-numeric` | the same for every language; a value ending in `.csl` is a path, relative to the project directory or absolute, and the file is checked also when `bibliography` is not set; anything else is a built-in Typst style name, not checked by `pgm check` (doc 07, D-57) |
| `text.hyphenation` | boolean | `false` | only `false` is allowed in version 1 (D-07) |
| `text.smart_quotes` | boolean | `false` | straight quotes (D-07); applies to the text of the content files, not to header and footer texts or metadata (doc 06) |
| `text.edge_probe_extra` | string | `""` | the built-in probe alone (see Spacing model) |
| `fonts.paths` | list of strings | `[fonts]` | directories passed as `--font-path`, relative to the project directory or absolute; a directory that does not exist adds no fonts and is not an error; `[]` means no project fonts |
| `fonts.ignore_system` | boolean | `false` | system fonts are used (doc 10); `pgm init` writes `true` for the built-in types `article`, `book` and `presentation` (doc 11, INV-INIT-6; D-74) |
| `output.file` | string | `<name>.pdf`, or `document.pdf` when `name` is not set | file name inside `build/`, ends in `.pdf` (see "Output name" below) |
| `output.pdf_standard` | string or null | none (`null`) | plain PDF, no `--pdf-standard` flag (R-OUT-2) |

The defaults are defined in Go (`internal/config`), not in a base `pgm.yml` (D-38). A value in the project's `pgm.yml` wins over its default. The default of `output.file` is computed from the project's `name`; an `output.file` set in the project wins over it. The value is used as written; no extension is added.

**Output name** (D-41). The final name, set or default, is one file name: it contains no `/` or `\`, ends in lower-case `.pdf` and has at least one character before `.pdf`. Anything else is `E-CFG-VALUE`: an empty string, a subfolder, a missing or different extension, `main.typ`. `null` counts as not set, so the default applies. The check is part of `project.Load`, so `pgm check` reports it too.

Two more limits, also `E-CFG-VALUE` (D-58):

- No Unicode control characters (U+0000 to U+001F, U+007F to U+009F) and no line separators U+2028 and U+2029.
- At most 255 bytes in UTF-8, including `.pdf`; for the default name this leaves 251 bytes for `name`. The limit is the same on every platform, so `pgm check` does not depend on the file system. A file system with a lower limit still gives `E-BUILD-WRITE` (doc 08).

A name that breaks several rules gives one error. The message shows the name quoted, with these characters escaped, so the error stays on one line. The hint is the same whichever rule is broken:

| Source of the name | Position | Hint |
|---|---|---|
| `output.file` is set | the `output.file` key | `use a file name such as report.pdf, without control characters and at most 255 bytes long; the file is always written to build/` |
| default from `name` | the `name` key | `use a name without "/", "\" or control characters and at most 251 bytes long, or set output.file` |

`name` is not checked when `output.file` is set.

### Document metadata

`pgm.yml` is the only source of these keys (D-52). In front matter they are the error `E-SRC-FRONTMATTER-KEY` (doc 03, Front matter). All are optional and have no default.

| Key | Type | PDF metadata (doc 08) | Placeholder (doc 06) |
|---|---|---|---|
| `title` | string | yes | `{title}` |
| `subtitle` | string | no | none |
| `author` | string or list of strings | yes | `{author}` |
| `date` | any scalar | no (D-37) | `{date}` |
| `keywords` | list of strings | yes | none |

- The text of `date` is kept as written, without conversion: `date: 2026-12-23` needs no quotes.
- The other keys take strings only, so a number needs quotes: `title: "2026"`.
- A wrong type is `E-CFG-TYPE` at the start of the value. For a list item of the wrong type it is the start of the item.
- A `null` value counts as not set. A `null` list item is `E-CFG-TYPE` at the item, as in every list of strings in the config files.
- Without `title` the PDF has no title: `name` is not used instead. Only `pgm init` copies `name` to `title` (doc 11).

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
    line_gap: 0.17em            # clear space between line boxes inside a paragraph; 0 = lines touch; never negative; never added at a block boundary (see Spacing model)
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
    valign: top
    border: { width: 0.5pt }
    padding: 2pt                # base default: at least 2pt for every box style with a border or background (see Spacing model)
  titlepage:
    kind: box
    based_on: body
    valign: center              # allowed only for box and table cells
    border: { width: 0pt }
    padding: 0pt
```

`kind` is `paragraph` (default) or `box`. Which properties apply to which kind is stated under "Kind-specific properties" in Inheritance. The built-in `code` style is a box style.

### Built-in style names

`body h1 h2 h3 h4 h5 h6 list_item caption equation figure table table_header table_cell code quote footnote header footer toc_title toc_1 toc_2 toc_3 bibliography titlepage abstract`. Users add others freely. A user style named `columns` is allowed, but the div class `.columns` never applies it (doc 03, Classes and keys).

### Markdown element to style

| Element | Style |
|---|---|
| paragraph | `body`, or the class of the innermost fenced div around it |
| fenced div | its class (`.columns` has no style and does not count as a div in this table) |
| heading n | `hN` |
| list item | `list_item` |
| figure / table / display math / code block | `figure` / `table` / `equation` / `code` |
| inline code | the style of the text around it, with the `font.family` of `code` (see below) |
| caption | `caption` |
| block quote | `quote`; it counts as a fenced div of this class, so its paragraphs have the style too (doc 05, Layout model; D-61) |
| footnote | `footnote`, for the number and the text at the bottom of the page (doc 06, Footnotes) |
| raw Typst block | none; only for the gaps around it, it counts as `body` (see Spacing model) |

Inline code has no style of its own (D-59). It takes only `font.family` from `code`; size, colour, weight, italic and underline are those of the text around it, and `kind: box`, border, padding and background of `code` do not apply. This holds everywhere: in headings, captions, entries of the table of contents, emphasis, table cells and footnotes. Exception: `{chapter}` (doc 06, Placeholders). A line with inline code can be slightly taller, because the font of `code` has its own text edges (see Spacing model).

In a fenced div, later paragraphs of a list item have the class of the div too; the first paragraph of an item, as its first block, stays `list_item`. Headings, lists and all other blocks in a div keep their own style (D-54).

## Inheritance

- INV-STY-1: Single inheritance via `based_on`. The root style (`body`) has no parent and is required; `body` must not declare `based_on` (`E-CFG-PARENT`). Every style except `body` must declare `based_on`; a style without it is an error (`E-CFG-PARENT`, message: the style needs `based_on`). There is no implicit parent. The check runs on the merged styles (base template, selected template, project files), so a project that only overrides properties of a built-in style does not repeat `based_on`: the key comes from the base template (D-25).
- INV-STY-2: Flattening is per property; `spacing` fields inherit individually.
- INV-STY-3: A missing `based_on` on a non-root style, `based_on` on `body`, cycles or unknown parents (`E-CFG-PARENT`), or `valign` on a non-box/non-cell style (`E-CFG-VALIGN`) are errors.
- No contextual cascade, no multiple parents, no per-paragraph overrides (R-STY-4, R-STY-5).
- Layers are merged first; flattening then runs on the merged styles. Only `body` must be complete in base for the common properties (D-24); box properties come from the box styles that declare them (INV-STY-9, D-26).

**Kind-specific properties.** `border.width`, `padding` and `valign` are box properties. `border.width` and `padding` apply only to styles whose resolved `kind` is `box`. `valign` applies to box styles and to the table cell styles. A table cell style is exactly one of the built-in styles named `table_cell` and `table_header`; a user style with `based_on: table_cell` (or `table_header`) is not a table cell style, so `valign` on it is `E-CFG-VALIGN` unless it resolves to `kind: box`. `kind` inherits through `based_on` like every other property: a style based on `code` that does not declare `kind` is a box style.

- INV-STY-7: Flattening copies every property from the parent's resolved style. It then clears each box property that does not apply to the child. A child therefore inherits only what its parent's resolved style contains: a paragraph style based on `code` has no `border`, `padding` or `valign`, and a box style based on that paragraph style does not get them from `code` (D-26).
- INV-STY-8: A style that declares `border` or `padding` but does not resolve to `kind: box` is an error (`E-CFG-BOX`). It is reported once per style: a style that declares both gets one error that names both properties ("sets border and padding"). A style that declares `valign` but is neither a box nor a table cell style is an error (`E-CFG-VALIGN`). Each check runs on the style that declares the key, not on styles that inherit it (D-26); the reported position is defined under "Positions of merged-style errors". Like INV-STY-1, the check runs on the merged styles (base template, selected template, project files): a key counts as declared on a style if any layer declares it for that style. A project therefore cannot turn a built-in box style into a paragraph style (e.g. `code: {kind: paragraph}`): base declares `border`, `padding` and `valign` on `code`, so this is `E-CFG-BOX` (and `E-CFG-VALIGN` for `valign`). Define a new paragraph style based on `code` instead; its inherited box properties are cleared (INV-STY-7).
- INV-STY-9: There are no built-in box defaults. After flattening, a box style that has no value for `border.width`, `padding` or `valign` is an error (`E-CFG-BOX`, reported once per style in one error that names the box style itself and lists all missing properties, also when its parent's properties were cleared by INV-STY-7; hint: set them, or use `based_on: code` or `based_on: titlepage`). In the base template, `code` and `titlepage` set all three, and `table_cell` sets `valign: top` (D-26).

### Positions of merged-style errors

An error found on the merged styles is reported at the declaring key: file, line and column of that key in the highest layer that declares it (D-39). The file path shows the layer (doc 09, Error format). A value that the project inherits from a template and does not repeat is therefore reported at the template key.

This section applies only to errors found after the merge (e.g. `em` in `font.size`). A bad unit or a negative value is found by the file loader and reported at the value in the file that contains it.

| Error | Declaring key |
|---|---|
| `E-CFG-PARENT`: unknown parent, `based_on` on `body` | the `based_on` key |
| `E-CFG-PARENT`: cycle (one error per cycle) | the `based_on` key of the cycle member whose `based_on` is declared in the highest layer; ties: the alphabetically first style name |
| `E-CFG-PARENT`: missing `based_on` | the style name key |
| `E-CFG-PARENT`: the merged styles have no `body` | none: `styles.yml` with no position |
| `E-CFG-UNIT`, `E-CFG-NEGATIVE`, `E-CFG-VALIGN` | the offending property key |
| `E-CFG-BOX`: misused property (INV-STY-8) | the offending key (`border` or `padding`) declared in the highest layer; ties: `border` before `padding` |
| `E-CFG-BOX`: incomplete box style (INV-STY-9) | the style's own `kind` key, otherwise the style name key |

Exception for `E-CFG-BOX` (both forms) and `E-CFG-VALIGN`: when a `kind` or `based_on` key that determines the result is set in a higher layer than the declaring key from the table, the error is reported at that `kind` or `based_on` key instead. The keys that determine the result are:

- Misused property (`E-CFG-BOX`, `E-CFG-VALIGN`): walk from the style up its `based_on` chain to the first style that declares `kind`. The keys are the `kind` of that style and the `based_on` of the styles passed before it. For a style that declares its own `kind`, only that `kind` counts.
- Incomplete box style (`E-CFG-BOX`): `kind` and `based_on` of every style on the chain up to `body`.

Among these keys the one in the highest layer is taken; ties: the style nearest to the reported style, then `kind` before `based_on`. Reason: an error must point to a key the user can edit.

- Example, misused property: for a project `code: {kind: paragraph}`, `border`, `padding` and `valign` are declared in the built-in base, so both errors point to the project's `code.kind` key.
- Example, incomplete box: a project `h1: {kind: box}` makes `h1` to `h6` and `toc_title` incomplete. There is still one error per style, naming that style (INV-STY-9), and all of them point to the project's `h1.kind` key.

## Spacing model (normative)

For adjacent sibling blocks A then B in one flow:

```text
rel   = same   if A.style == B.style   (style NAME identity, not property equality)
        other  otherwise
space = A.spacing.after_<rel> + B.spacing.before_<rel>
```

`space` is the length of the one weak vertical space emitted at the boundary (INV-STY-6). It is the plain sum at every boundary, whatever the kinds of A and B (D-18). There is no hidden or automatic spacing rule: no `line_gap` is added at a boundary, and whether a block is a text block or not does not matter for spacing. With `space` 0, the bottom edge of A touches the top edge of B.

- Fenced divs, of both kinds, except `.columns` (D-54), and block quotes, which count as divs of class `quote` (D-61):
  - For its neighbours a div is one block with the style of its class. A nested div is one block in the flow of the outer div.
  - Inside is a separate flow: one `style.Gap` per boundary, none at the start or end.
  - Background, border, padding and the keep flags of the class apply once, to the whole div, and not again to its paragraphs. The background fills the div from its left edge (doc 05, Layout model).
- A `.columns` div has no style and no spacing of its own. For the block before it, it has the style of its first block; for the block after it, that of its last block in source order. The gap after it starts below its longest column. Inside, there is one `style.Gap` per boundary, none at the start of the div or directly after `{colbreak}`. A `.columns` div without blocks, for example with only `{colbreak}`, prints nothing (D-55).
- An empty div, of any class, prints nothing: no gap and no page. The same holds for an empty block quote (`>` alone). A div or quote that holds only empty divs or quotes is empty; a `.columns` div with only `{colbreak}` counts as an empty div here too. The blocks around it are neighbours.
- A raw Typst block has no style. For `style.Gap` it counts as style `body` on both sides, in every flow, also in a div of another class and next to another raw block (D-63). This holds also for a block that is empty or prints nothing: unlike an empty div it is a neighbour, and a div that holds one is not empty.
- Base defaults: in the base template, for every ordered pair of built-in styles (A, B), `A.after_<rel> + B.before_<rel>` is greater than 0pt, with `rel` chosen by the same/other rule above for that pair, so no two adjacent blocks touch or overlap at the default configuration (exception: tall inline formulas, see the known limitations below). Individual `before` or `after` values may be 0pt. At a configured `space` of 0pt, touching with zero clearance is acceptable; overlapping is not (D-21).
- Text edges: the line box of text runs between two constant edges measured per font family, not the Typst defaults (`cap-height` / `baseline`) and not `ascender` / `descender`. For every font family used by a style, including the font of `code` and inline code, `pgm.typ` measures the probe string (the built-in probe followed by `text.edge_probe_extra`, see the next bullet) in four variants: weight regular and bold, each upright and italic. All four are always measured, even if no style uses them; a variant the family lacks is measured in the face Typst uses instead. Each variant is measured with `measure()` at 100pt twice: `top` = height with `top-edge: "bounds"`, `bottom-edge: "baseline"`; `bottom` = height with `top-edge: "baseline"`, `bottom-edge: "bounds"`; both divided by 100pt (em ratios, normal font fallback on, D-16). The family's `top` and `bottom` are the largest of the four, taken independently. It then sets `set text(top-edge: <top>em, bottom-edge: -<bottom>em)` for all text in that family, whatever the style's `bold` and `italic`, including inline bold and italic; both lengths are measured upwards from the baseline, so the bottom edge is the negated depth. Edges are never shared between families: the code style uses the edges of its own font, not those of the body font. Because the edges are constants, line height is the same for any text in a given font and size, and for inline formulas within the text edges. A higher inline formula may reach over each text edge by up to 0.7 x `line_gap` without changing the line; beyond that the line grows (D-60). No font file is parsed in Go. Family values measured in backlog 023 (`top`/`bottom`, em): Libertinus Serif 0.858/0.238, Noto Serif 0.949/0.241, DejaVu Sans Mono 0.99902/0.21484. Reason: with the default edges, ascenders and accents of B and descenders of A cross the boundary at gap 0 (backlog 039: 48 of 49 pairs overlap, `spike/039-text-edges/out/summary.txt`); with `ascender`/`descender` 5 of 10 fonts still overlap (DejaVu Sans Mono, DejaVu Serif, FreeSerif, Gelasio, Fira Sans at 11pt, backlog 040). Evidence (backlog 040, regular text only, all 49 ordered pairs of paragraph, figure, table, display equation, code, bordered box and borderless box at gap 0, 10 fonts, 9/11/14/24pt, borders inside, `code` padding 2pt): 0 of 1960 pairs overlap, max intrusion 0.105pt (one anti-aliased pixel row) (`spike/040-measured-edges/out/intrusion-table.txt`); line height with and without tall glyphs is identical, 160 of 160 checks PASS (`spike/040-measured-edges/out/lineheight-<font>.checks.txt`). Code text with the body font's edges overlaps by up to 2.6pt (Crimson Text, `spike/040-measured-edges/out/residual.txt`).
- Probe string: the characters the edges are measured from. It is the built-in probe followed by the characters of `text.edge_probe_extra`. The built-in probe lives in `assets/typst/pgm.typ` and is never replaced: `ÉÅÖŃŻ ЙЁ бвйф fgjpqy рдуцщ 0123456789 ()[]{} ΆΈΉΊΌΎΏ ΐΰ` (Latin and Cyrillic capitals with diacritics, descender letters, digits, brackets, monotonic Greek with accents). The same probe is used for every font family and variant.
- `text.edge_probe_extra` (pgm.yml, string, default `""`): append-only. Its characters are appended to the built-in probe; no value removes or replaces a built-in character. The empty default is valid and means the built-in probe alone. Whitespace in the value is ignored. Users add characters, e.g. for Vietnamese or symbols; adding characters can only make the edges larger. A non-string value is a wrong-type config error (`E-CFG-TYPE`, Config validation checklist).
- `line_gap` is the clear space between the line boxes of one paragraph: 0 means the lines touch. With the text edges above it is emitted as `par(leading: line_gap)` (in `pt`, INV-CFG-3), so the baseline pitch inside a paragraph is (`top` + `bottom`) × font size + `line_gap`, or more at a line that grows for a tall formula (see Text edges). It is never negative (INV-STY-4) and never added at a block boundary; the `before`/`after` values never include it. Exception: `line_gap` does not apply between the rows of a multi-line formula. Typst's own row gap of `0.65em` is used there, because rows of tall formulas nearly touch with `line_gap`. Base default: `0.17em` (1.87pt at 11pt), which gives a pitch of about 14.96pt with Noto Serif (base body font) at 11pt, close to the Typst default look (default edges, `0.65em`). The value that keeps the same pitch differs per family (backlog 040, `spike/040-measured-edges/out/lineheight-<font>.values.txt`); users of another body font set `line_gap` themselves. Consequence: with `space` 0 the first line of B is one `line_gap` closer to the last line of A than two lines inside a paragraph; set `after`/`before` to get more space between blocks.
- Borders are drawn inside the block: the whole stroke lies within the block's frame, so a border never spills into a neighbour. Reason: Typst centres a stroke on the frame edge, so a centred border sticks out by half its width (0.4 to 0.5pt measured) into the neighbour. Evidence: backlog 039, serif with new edges, 34 of 49 pairs overlap with centred strokes and 7 with strokes inside, all 7 with B = code (`spike/039-text-edges/out/summary.txt`, `pairs-serif-new-centred`, `pairs-serif-new-inside`).
- Border and padding apply to every block whose style is `kind: box`, for example also a heading or paragraph style. The frame starts at the block's offset. Exception: table cells keep the fixed look of doc 05, Captions.
  - The border is black, like table lines. `border.width: 0pt` draws no line.
  - `padding` is measured from the inner edge of the border.
  - When a box is split across pages, each part has its own border and padding.
- Background of a paragraph style (for a fenced div see above): `font.background` fills the block's frame, that is its full width and all its lines, including the `line_gap` between them. It adds no padding and does not cover the gap to a neighbour.
- Base padding of box styles: in the base `styles.yml`, every box style with a border or a background, including `code`, has a visible default `padding` of at least 2pt. Exception: `titlepage` (default `padding: 0pt`), because it has no visible neighbour. Reason: the padding is visible space between the border or background and the text inside the box, not a hidden gap. It is a visual rule: with the measured text edges (the code font has its own edges) the text no longer needs it to stay inside the box. The overlap-free result of backlog 040 was measured with `code` padding 2pt (`spike/040-measured-edges/out/intrusion-table.txt`).
- Known limitation: characters outside the probe (built-in probe plus `text.edge_probe_extra`) can reach beyond the measured edges and overlap a neighbouring block at a 0pt gap. Examples (backlog 040, 11pt, `spike/040-measured-edges/out/outside-<font>.txt`, `outside-ink-<font>.txt`): Vietnamese capitals with stacked diacritics (Gelasio `Ẩ` 3.23pt above the top edge), Latin capitals with double diacritics (`Ǖ`, `Ṥ`), letters with a comma or cedilla below (`Ģ`, `Ķ`), historic Cyrillic letters (`Ҋ`) and symbols such as `⇶`. `pgm` gives no warning. The fix is to add such characters to `text.edge_probe_extra`, not to change `before`. Automatic extension of the probe from the characters of the document is future work (FW-16).
- Known limitation: tall inline formulas (D-60). In the first or last line of a block, such a formula can reach over the edge of the block by up to 0.7 x `line_gap` (1.31pt by default) and touch or overlap its neighbour at a 0pt gap. When both neighbours have one at the boundary, the two reaches add up, so they can also overlap at a small gap, such as the 2pt between list items in the base template. Two tall formulas directly above each other in one paragraph can overlap by up to 0.4 x `line_gap`. `pgm` gives no warning.
- INV-STY-4: Missing component = 0. Negative values are config errors (`E-CFG-NEGATIVE`); this includes `line_gap`.
- INV-STY-5: The first block of a flow (document, box, fenced div, block quote, list item, cell, page, column start) gets no leading gap. Gaps at a page/column break are dropped (weak spacing). Verified in backlog 003 (S0.3, `spike/003-layout/out/s03-zero.checks.txt`): `v(gap, weak: true)` is dropped at the start of the document, at the start of a container, after `pagebreak()` and `colbreak()`, and at natural page and column breaks; the next block starts at the top of the new page or column. No extra handling is needed.
- INV-STY-6: Gaps are computed once in Go and emitted as explicit weak vertical space: **exactly one** `v(space, weak: true)` per boundary, with `space` already summed. `style.Gap(a, b)` is the single Go function that computes `space`; it returns the plain sum `A.after_<rel> + B.before_<rel>` from the resolved styles of both blocks, and nothing else adds space at a boundary. Exception: Typst places the entries of the bibliography and the footnotes, so the gaps between them are set as native spacing, with lengths from `style.Gap` (doc 08 INV-BE-3). Never emit a second `v` at the same boundary: two adjacent weak `v`s collapse to the maximum (4pt + 18pt gives 18pt), and a weak `v` next to a normal `v` adds. Native Typst spacing is set to zero in `pgm.typ` with `set block(spacing: 0pt)`, `set par(spacing: 0pt)`, and `show <elem>: set block(spacing: 0pt)` for `heading` and `quote` (and for every other element `pgm` renders natively). `set block` alone is not enough: the built-in show-set rules leave 28.05pt on headings and 46.2pt on block quotes. Custom show rules set `above`/`below` of their own blocks to 0. An explicit weak `v` replaces an element's own spacing. Reason: Typst collapses adjacent spacing by maximum, we require the sum. Evidence: backlog 003 (S0.3, `spike/003-layout/out/s03-zeroshow.checks.txt`, `s03-native.checks.txt`).
- Example: `body.after_other=4pt` then `h1.before_other=18pt` gives `space` = 22pt. The same `body` paragraph followed by a figure with `figure.before_other=18pt` also gives `space` = 22pt.

## Config validation checklist

Unknown key (`E-CFG-UNKNOWN-KEY`, including an unknown kind in `refs`); wrong type (`E-CFG-TYPE`, including a non-string `text.edge_probe_extra`; an empty string is valid; types of the metadata keys: see "Document metadata"); bad unit (`E-CFG-UNIT`) or colour (`E-CFG-COLOR`); `em` in `font.size` (`E-CFG-UNIT`); negative spacing, `line_gap`, or `layout`/`numbering` length listed in doc 05, Global offsets (`E-CFG-NEGATIVE`); merged styles without a `body` style, non-`body` style without `based_on`, `based_on` on `body`, unknown parent or parent cycle (`E-CFG-PARENT`); `page.width`, `page.height` or a margin that is negative (`E-CFG-NEGATIVE`), or `page.width` or `page.height` of 0 (`E-CFG-VALUE`), also in an entry of `layout.page_layouts`; page size and margins that leave a text area smaller than 5em of `body` in a direction, or `columns` that leave a column narrower than 5em of `body`, in the document's own layout or in a filled entry (`E-CFG-VALUE`; rules in doc 06, Page size, Page layouts and INV-PAGE-7; positions in "Positions of page layout errors"); missing project directory or `pgm.yml` (`E-PRJ-NO-CONFIG`); missing or empty `content` (`E-PRJ-NO-CONTENT`); missing referenced file (`E-PRJ-MISSING-FILE`); referenced file in `build/` (`E-PRJ-BUILD-PATH`); referenced file that is not valid UTF-8 (`E-PRJ-ENCODING`); empty content file (warning `W-PRJ-EMPTY-CONTENT`); `pgm.yml` directly in a local template (`E-PRJ-TEMPLATE-CONFIG`); misnamed config file (`E-PRJ-FILE-NAME`); missing font family (warning, see doc 10); invalid numbering pattern, or a `refs` format with an unknown token, an unbalanced brace or no `{number}` (`E-CFG-PATTERN`); `reset_on` other than `h1` or `never`, more than six `numbering.heading.levels`, or an empty `numbering.list.ordered` or `numbering.list.bullets` (`E-CFG-VALUE`); `layout.toc.depth` outside 1 to 3, or `layout.toc.leader` other than `dots` or `none` (`E-CFG-VALUE` at the start of the value; a wrong type is `E-CFG-TYPE`); `layout.titlepage.counts` or `numbering.heading.enabled` that is not a boolean, such as `0` or `"false"` (`E-CFG-TYPE`); `layout.page_start_levels` that is not a list, or an item of it that is not an integer, such as `1.5`, `h1`, `"1"` or `null` (`E-CFG-TYPE`); an item of `layout.page_start_levels` outside 1 to 6, or a level that is already in the list (`E-CFG-VALUE`; an empty list is valid); `layout.columns` or `layout.page_layouts.<name>.columns` below 1 (`E-CFG-VALUE`) or not an integer, such as `1.5` or `two` (`E-CFG-TYPE`); an entry named `default` in `layout.page_layouts` (`E-CFG-VALUE`); `page`, also in an entry of `layout.page_layouts`, that is an unknown size name (`E-CFG-VALUE`, the hint lists the names of doc 06, Page size) or a number or a list (`E-CFG-TYPE`); a header or footer text with an unknown placeholder or an unbalanced brace (`E-CFG-PATTERN`); `first_page` of `layout.header` or `layout.footer` other than `none` or `same`, `layout.page_numbering.format` other than `arabic` or `roman`, or `layout.page_numbering.start` outside 1 to 9999 (`E-CFG-VALUE`); `layout.header.style` or `layout.footer.style` that names no merged style or a `kind: box` style (`E-CFG-VALUE`); `valign` misuse (`E-CFG-VALIGN`); box property misuse or incomplete box style (`E-CFG-BOX`); `output.pdf_standard` not `null` and not one of `a-2b a-2u a-3b a-3u a-4`, also an empty string or a list such as `"a-2b,a-3b"` (`E-CFG-VALUE` at the start of the value; a wrong type is `E-CFG-TYPE`); output name that is not a single file name ending in `.pdf`, contains a control character or line separator, or is longer than 255 bytes (`E-CFG-VALUE`, see "Output name").

### Config error codes

Positions of errors found on the merged styles: see "Positions of merged-style errors". Codes for the language and the labels (`E-I18N-*`) are in doc 10.

| Code | Meaning |
|---|---|
| `E-CFG-UNKNOWN-KEY` | unknown key |
| `E-CFG-TYPE` | wrong value type |
| `E-CFG-UNIT` | invalid length unit, or `em` in `font.size` |
| `E-CFG-COLOR` | invalid colour |
| `E-CFG-NEGATIVE` | negative spacing or `line_gap`, a negative `layout`/`numbering` length (doc 05, Global offsets), or a negative page width, page height or margin (doc 06, Page size) |
| `E-CFG-PARENT` | the merged styles have no `body` style, missing `based_on` on a style other than `body`, `based_on` on `body`, or unknown or cyclic `based_on` |
| `E-CFG-VALIGN` | `valign` on a style that is neither a box nor a table cell |
| `E-CFG-BOX` | `border` or `padding` on a style that is not a box, or a box style without `border.width`, `padding` or `valign` after flattening (one error per style, naming all offending or missing properties) |
| `E-CFG-VALUE` | value not allowed for this key, including too many or too few list entries, `layout.toc.depth` outside 1 to 3, `layout.toc.leader` other than `dots` or `none`, `columns` below 1, the reserved entry name `default` in `layout.page_layouts`, an unknown page size name, a page width or height of 0, a text area or a column smaller than 5em of `body` (doc 06), `page_numbering.start` outside 1 to 9999, a level outside 1 to 6 or a repeated level in `layout.page_start_levels`, an unknown or box style in `header.style` or `footer.style`, `output.pdf_standard` other than `null`, `a-2b`, `a-2u`, `a-3b`, `a-3u` or `a-4`, and an invalid output name (see the checklist and "Output name") |
| `E-CFG-PATTERN` | invalid numbering pattern (doc 05): unknown token, unknown number style, unbalanced `{` or `}`, `{h1}`..`{h6}` in `numbering.list.ordered`, or `numbering.appendix.pattern` without `{n}`; or a `refs` format (doc 05) with an unknown token, an unbalanced brace or no `{number}`; or a header or footer text (doc 06, Placeholders) with an unknown placeholder or an unbalanced brace |
| `E-CFG-DUPLICATE-KEY` | the same key appears twice in one mapping |
| `E-CFG-SYNTAX` | the file, a config file or a locale file (doc 10), is not valid YAML (position: line only) |
| `E-CFG-READ` | the config file cannot be read, or it cannot be determined whether a local template has a `pgm.yml` (see "Project error codes") (no position) |

### Positions of numbering errors

These errors are found by the file loader, in every layer, and reported in the file that contains the value.

- `E-CFG-PATTERN`, also for a `refs` format: the start of the YAML value, or of the list item. One error per pattern, for its first problem. The message names the key, the pattern and the character inside the pattern (1-based, counted in characters), because quotes and escapes make a column inside the value unreliable. A missing `{n}` or `{number}` has no character.
- `E-CFG-VALUE` for `reset_on`: the start of the value.
- `E-CFG-VALUE` for more than six levels: the start of the seventh item, one error per list. The patterns from the seventh item on are not checked.
- `E-CFG-VALUE` for an empty list: the start of the list.
- `E-CFG-TYPE` for `heading.enabled`: the start of the value.

The same errors in a layer built in Go have no position.

### Positions of page layout errors

Found by the file loader, in every layer, and reported in the file that contains the value (doc 06):

- `E-CFG-TYPE` and `E-CFG-VALUE` for `columns` and `page`, in the document's own layout and in an entry of `page_layouts`: the start of the value.
- `E-CFG-NEGATIVE` for a negative `page.width`, `page.height` or margin, and `E-CFG-VALUE` for a `page.width` or `page.height` of 0, in the same places: the start of the value.
- `E-CFG-TYPE` for `titlepage.counts`: the start of the value.
- `E-CFG-TYPE` for a `page_start_levels` that is not a list: the start of the value.
- `E-CFG-TYPE` and `E-CFG-VALUE` for an item of `page_start_levels`: the start of the item. Every wrong item gives one error. A repeated level is reported at each repeat, not at its first place; a repeated level outside 1 to 6 gives only the error for its range. An item written as a YAML alias (`*a`) is reported at the alias, not at its anchor. An integer too large for 64 bits is `E-CFG-VALUE`, like any other integer outside 1 to 6.
- `E-CFG-VALUE` for an entry named `default`: the key `default`.
- `E-CFG-VALUE` for `first_page`, `page_numbering.format` and `page_numbering.start`: the start of the value.
- `E-CFG-PATTERN` for a header or footer text: the start of the YAML value. One error per text, for its first problem. The message gives the position of the character inside the text, counted as for numbering patterns.

Found after the merge, because the style can come from any layer:

- `E-CFG-VALUE` for `header.style` and `footer.style`, unknown style (with a "did you mean" hint when a name is close): the `style` key in the highest layer that sets it.
- `E-CFG-VALUE` for `header.style` and `footer.style`, `kind: box` style: the same key. Exception: when a `kind` or `based_on` key that makes the style a box is set in a higher layer, the error is at that key; the keys and ties are those of a misused property (Positions of merged-style errors). There is one error per layout key: a project that makes `header` a box gets two, because `footer` is based on it, both at the project's `header.kind`.

Also found after the merge, because the values can come from different layers: `E-CFG-VALUE` for a text area or a column that is too small (doc 06, Page size, Page layouts and INV-PAGE-7; D-64). The error is at one of the keys that take part:

| Error | Keys that take part, in the order for ties |
|---|---|
| text area too narrow | `margins.left`, `margins.right`, `page.width`, `font.size` of `body` |
| text area too low | `margins.top`, `margins.bottom`, `page.height`, `font.size` of `body` |
| columns too narrow | `columns`, `margins.left`, `margins.right`, `page.width`, `font.size` of `body` |

`font.size` takes part because the limit of 5em, the column gap and `em` values depend on it. For each value, the key that takes part is the one that gives the merged value: for a value that an entry of `page_layouts` does not set, it is the document's key. The error is at the key chosen by these rules, in this order:

1. The key declared in the highest layer.
2. In the same layer, a key of the `page_layouts` entry before a key of the document (`font.size` counts as one).
3. The order in the table.

When the width or height comes from a size name such as `a5`, its key is `page`. As in "Positions of merged-style errors", the position is that of the key, not of the value. So a project `page: { width: 40mm }` over the base margins is reported at the project's `width`, not in `(built-in)/`.

- There is one error per direction, so a layout that is wrong in both directions gives two.
- The message names the values that do not fit, and the hint gives a change that removes the error.

### Project error codes

`E-PRJ-NO-CONFIG`, `E-PRJ-MISSING-FILE` and `E-PRJ-BUILD-PATH` are reported when the project is located and `pgm.yml` is read (doc 11). `E-PRJ-NO-CONTENT` and `E-PRJ-FILE-NAME` are reported together with the configuration errors, by the commands named below. `E-PRJ-READ`, `E-PRJ-ENCODING` and `W-PRJ-EMPTY-CONTENT` are reported when a referenced file is read later, so only when the configuration has no errors. For the image of a figure, `E-PRJ-BUILD-PATH`, `E-PRJ-IMAGE-OUTSIDE` and `E-PRJ-MISSING-FILE` are reported with the document errors, at the `!` of the figure; the rules and their order are in doc 03, Figures. `E-PRJ-TEMPLATE-CONFIG` is reported when a command uses a local template (which templates count: doc 11, Templates). All `E-PRJ-*` codes are user errors (exit code 1, doc 09).

In a project, `E-PRJ-TEMPLATE-CONFIG` is a configuration error like those in `layout.yml` and `styles.yml`: `pgm check`, `pgm build` and `pgm fonts` report it, and `pgm doctor` treats it as a config error (doc 09, Environment commands). It is reported together with the other configuration and locale errors, in the order of doc 09, Error format, and hides none of them. When the project's `pgm.yml` has errors, the template counts as not known and this error is not reported. Exception: if the only errors there are missing files, files in `build/`, no content (`E-PRJ-NO-CONTENT`), an invalid output name or an unknown `language` (`E-I18N-LANG` at the `language` key, doc 10), the template is known and this error is reported with them. For `pgm init` see doc 09, Errors of `pgm init`.

When the template directory cannot be searched because of its permissions, it is not known whether the template has a `pgm.yml`. `pgm check`, `pgm build` and `pgm fonts` then report `E-CFG-READ` at `templates/<name>/pgm.yml` instead (no position), with the hint `check the permissions of the template directory`. The same rules apply for which templates count and for reporting together with other errors. `pgm init` does not use this error: for a template that it cannot read, see doc 09, Errors of `pgm init`.

| Code | Meaning |
|---|---|
| `E-PRJ-NO-CONFIG` | the project directory does not exist or has no `pgm.yml` (no position, like `E-CFG-READ`) |
| `E-PRJ-MISSING-FILE` | a file named in `pgm.yml` (a `content` entry, `bibliography` or a CSL path in `bibliography_style`) does not exist or is a directory; reported at the line:col of the `content:`, `bibliography:` or `bibliography_style:` key, one error per `content` entry or other key, in content order, so a file listed twice in `content` gives it twice; not reported for a path that gives `E-PRJ-BUILD-PATH`. Also an image that does not exist or is a directory, at the `!` |
| `E-PRJ-BUILD-PATH` | a file named in `pgm.yml` (a `content` entry, `bibliography` or a CSL path in `bibliography_style`) is in the project's `build/`, whether it exists or not (doc 11, Referenced paths); reported at the line:col of the `content:`, `bibliography:` or `bibliography_style:` key, one error per `content` entry or other key, in content order, so a file listed twice in `content` gives it twice, instead of `E-PRJ-MISSING-FILE` for the same path; hint: `move the file out of build/ and fix the path; pgm overwrites and deletes files there`. Also an image in `build/`, at the `!` |
| `E-PRJ-IMAGE-OUTSIDE` | an image outside the project directory, or any image in a content file outside it (doc 03, Figures); reported at the `!`; hint: `keep the image and the content file that uses it in the project directory, or link to the image there` |
| `E-PRJ-TEMPLATE-CONFIG` | a local template has an entry named `pgm.yml` directly in its directory, whatever it is: an empty, valid or invalid file, a directory or a broken link. It is never read, so errors inside it are not reported. Reported at `templates/<name>/pgm.yml`, relative to the project, or to the current directory for `pgm init` (no position); hint: `move the values to the project's pgm.yml, or to scaffold/pgm.yml in the template for new projects` |
| `E-PRJ-READ` | a file named in `pgm.yml` (a `content` entry, `bibliography` or a CSL path in `bibliography_style`) passed the `E-PRJ-MISSING-FILE` check but cannot be read, for example because of its permissions; reported at that file, named as written in `pgm.yml` (no position, like `E-CFG-READ`), one error per `content` entry or other key, in content order, so a file listed twice in `content` gives it twice |
| `E-PRJ-ENCODING` | a file named in `pgm.yml` (a `content` entry, `bibliography` or a CSL path in `bibliography_style`) is not valid UTF-8; reported at that file, named as written in `pgm.yml`, with the line of the first bad byte and no column; hint: `save the file as UTF-8`. Rules: "Encoding of referenced files" |
| `E-PRJ-NO-CONTENT` | `pgm.yml` lists no content file; reported at the line:col of the `content` key, or at `pgm.yml` with no position when there is no such key; hint: `list at least one content file, e.g. content: [article.md]`. Rules: "Missing and empty content" |
| `W-PRJ-EMPTY-CONTENT` | warning: a content file is empty or has only white space; reported at that file, named as written in `pgm.yml` (no position), one warning per `content` entry, so a file listed twice gives it twice; hint: `write text in the file, or remove it from content`. Rules: "Missing and empty content" |
| `E-PRJ-FILE-NAME` | a config file has a wrong name, such as `layout.yaml`, and is not read; reported at the misnamed file, relative to the project (no position), one error per file; the message says that the file is not read; hint: `did you mean "<right name>"?`. Rules: "Misnamed config files" |

### Encoding of referenced files

Rules of `E-PRJ-ENCODING` (D-70):

- It covers the content files, the bibliography and a CSL file. It does not cover `pgm.yml`, `layout.yml`, `styles.yml` and locale files.
- The first bad byte is the first byte that is not part of a valid UTF-8 character. Its line is 1 plus the number of LF bytes before it, so files with CRLF count correctly.
- There is one error, for the first bad byte, per `content` entry, and one each for the bibliography and the CSL file. So a file listed twice in `content` gives the error twice. All files with bad bytes are reported in one run, together with those that give `E-PRJ-READ`.
- If any content file has this error or `E-PRJ-READ`, no content file is parsed, so there are no document errors and no `W-PRJ-EMPTY-CONTENT` in that run.
- A bibliography with this error or `E-PRJ-READ` gives no `E-CITE-UNKNOWN`, because its keys are not known.
- Valid UTF-8 never gives this error, also with a byte order mark at the start or a real U+FFFD in the text. A UTF-16 file with a byte order mark gives it on line 1.
- `pgm` does not guess the encoding and does not convert the file.
- `pgm check` and `pgm build` report it for all these files. `pgm add` reports it for the content files, the only ones of them that it reads.

### Missing and empty content

Rules of `E-PRJ-NO-CONTENT` (D-70):

- The cases are: no `content` key, also in an empty `pgm.yml`; `content:` without a value; `content: null`; `content: []`.
- A `pgm.yml` that holds only a null value (`null`, `~`, or only `---`) counts as empty, so the error is reported at `pgm.yml` with no position.
- It is reported together with the other configuration errors and hides none of them.
- It is not reported when `pgm.yml` cannot be read, has a syntax error or is not a mapping (it holds other content, such as a list or a text), or when `content` already has an error of its own, such as a wrong type.
- Only `pgm check` and `pgm build` report it. `pgm add` gives `E-ADD-CONTENT` instead (doc 11, Editing `pgm.yml`). `pgm fonts` and `pgm doctor` do not need content, so for them such a project has no error.

Rules of `W-PRJ-EMPTY-CONTENT` (D-70):

- A content file is empty when it has nothing but Unicode white space after a byte order mark at the start is ignored. So a file of 0 bytes, one with only white space and one with only a byte order mark are empty.
- A file with only a front matter block, also an empty block, is not empty and gives no such warning (doc 03, Front matter).
- An empty file adds no visible text to the document. A file of 0 bytes, or with only a byte order mark, spaces, tabs or line ends, adds nothing. Other Unicode white space, such as U+00A0, is still parsed as ordinary text and can make a paragraph without visible text.
- As every warning, this one does not stop a build, and `pgm check --strict` turns it into an error.

### Misnamed config files

Rules of `E-PRJ-FILE-NAME` (D-70). The list is fixed; no other name is reported, for example `style.yaml`:

| Misnamed file | Right name | Checked in |
|---|---|---|
| `layout.yaml` | `layout.yml` | the project, and the local template that it uses |
| `styles.yaml`, `style.yml` | `styles.yml` | the project, and the local template that it uses |
| `locales/<lang>.yaml` | `locales/<lang>.yml` | the project, only for the set `language` |

- The right name in the hint is a path relative to the project, for example `layout.yml`, `locales/en.yml` or `templates/x/styles.yml`.
- The error is also reported when the file with the right name exists, because the misnamed one is still not read.
- The names count for files, also through a symbolic link. A directory with such a name is not reported.
- A locale file counts only when `language` has a built-in locale. An unknown language gives only `E-I18N-LANG` (doc 10).
- It is a configuration error: it is reported together with the others and hides none of them. The project's own `layout.yaml`, `styles.yaml` and `style.yml` are reported also when `pgm.yml` has errors. Those of the template, and the locale file, are reported only when the template and the language are known, by the rule for `E-PRJ-TEMPLATE-CONFIG` above.
- `pgm check`, `pgm build` and `pgm fonts` report it, and `pgm doctor` treats it as a config error (doc 09, Environment commands). `pgm init` and `pgm add` do not check these names.
