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
- INV-CFG-3: Lengths use units `pt mm cm in em`. `em` is relative to the style's own font size. Colours are `#rrggbb` or `#rrggbbaa`.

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
    line_gap: 0.65em            # extra space between lines inside a paragraph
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
```

- INV-STY-4: Missing component = 0. Negative values are config errors (`E-CFG-NEGATIVE`).
- INV-STY-5: The first block of a flow (document, box, list item, cell, page, column start) gets no leading gap. Gaps at a page/column break are dropped (weak spacing; verify in spike S0.3).
- INV-STY-6: Gaps are computed once in Go (`style.Gap(a, b)`) and emitted as explicit weak vertical space. Native Typst block spacing is set to zero. Reason: Typst collapses adjacent spacing by maximum, we require the sum.
- `line_gap` is separate from gaps and is never summed with them.
- Example: `body.after_other=4pt` then `h1.before_other=18pt` gives 22pt.

## Config validation checklist

Unknown key; wrong type; bad unit/colour; negative spacing; missing `body`; parent cycle; margins larger than page; missing referenced file; missing font family (warning, see doc 10); numbering pattern uses unknown token; `valign` misuse.
