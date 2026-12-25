# 06. Page layout

Covers R-PAGE-*, R-STR-1/5/7.

## layout.yml (sketch)

```yaml
page: { width: 210mm, height: 297mm }    # or a name: a4 (see Page size)
margins: { top: 25mm, bottom: 25mm, left: 25mm, right: 25mm }
layout:
  columns: 1
  indent_step: 1.2em
  scope_indent: true
  header:
    left: ""
    center: ""
    right: ""
    style: header
    first_page: none          # none | same
  footer:
    left: ""
    center: "{page}"
    right: ""
    style: footer
    first_page: same          # none | same
  page_numbering: { format: arabic, start: 1 }   # format: arabic | roman
  page_layouts:
    landscape: { page: { width: 297mm, height: 210mm } }   # example only; base defines no entries
  toc: { depth: 3, leader: dots }
```

All values are those of the base template, where every key is visible, except the `landscape` entry, which is only an example. So base prints an empty header and the page number in the centre of the footer. Running heads with the title or the chapter, such as `left: "{title}"` and `right: "{chapter}"`, belong to the `article` and `book` templates.

## Page size

`page` is a mapping `{ width, height }` or one of these names, in lower case:

| Name | Width x height |
|---|---|
| `a3` | 297mm x 420mm |
| `a4` | 210mm x 297mm |
| `a5` | 148mm x 210mm |
| `b5` (ISO B5) | 176mm x 250mm |
| `letter` | 8.5in x 11in |
| `legal` | 8.5in x 14in |

- A name sets both `width` and `height` in its own layer, so the usual merge applies: over `page: a5` in the template, a project `page: { width: 140mm }` keeps the height of A5.
- There is no keyword for landscape: write `width` and `height`.
- An unknown name is `E-CFG-VALUE`, and the hint lists the names. A number or a list is `E-CFG-TYPE` (doc 04, Positions of page layout errors).

## Page layouts

The document's own layout is the top-level `page` and `margins` and `layout.columns`. `layout.page_layouts` is a map of named layouts, selected with `{layout name}` (doc 03, Context checks; D-49).

- `layout.columns` is a whole number, 1 or more; the base default is 1.
- An entry accepts `columns`, `page` (a mapping or a name, see Page size) and `margins: { top, bottom, left, right }`, with the shape and value checks of the document's own keys. Any other key is `E-CFG-UNKNOWN-KEY`.
- A value the entry does not set, also a single `width` or `top`, comes from the document's own layout, never from the layout that was active before.
- Entries merge by name and by key across base, template and project, like other maps (doc 04, Files). Unset values are filled after the merge.
- An entry with a `null` value (`wide:`) is the same as `wide: {}`: it declares the entry and sets nothing (doc 04, Files).
- `{layout default}` returns to the document's own layout. `default` is a reserved name: an entry called `default`, also with a `null` value, is `E-CFG-VALUE` at that key.
- Error codes and positions: doc 04, Config validation checklist and Positions of page layout errors.

## Headers and footers

`layout.header` and `layout.footer` have the same keys: the texts `left`, `center` and `right`, `style` and `first_page` (D-53).

- `first_page` is `none` (nothing is printed on the first page) or `same` (as on the other pages). The default is `none` for the header and `same` for the footer. It means the first physical page of the document, not the first page of each section.
- `style` names a style of the merged styles that is not `kind: box`; anything else is `E-CFG-VALUE` (doc 04, Positions of page layout errors).

### Placeholders

The texts may contain `{page}`, `{pages}`, `{title}`, `{author}`, `{date}` and `{chapter}`. Names are case-sensitive. An unknown placeholder or an unbalanced `{` or `}` is `E-CFG-PATTERN` (doc 04), so a literal brace cannot be written.

`{page}` is the number of the current page. `{pages}` is the number of the last page of the current section. Both are in the format of that section (see Page numbering). `{pages}` equals the page count when there are no `{pages ...}` directives, `start` is 1 and no title page is left out of the count (INV-PAGE-4).

`{title}`, `{author}` and `{date}` are the values of `title`, `author` and `date` in `pgm.yml` (doc 04, Document metadata). A list of authors is printed in its order, separated by a comma and a space: `A. Author, B. Author`. These values and the literal text of the header and footer are printed as written: `text.smart_quotes` does not change their quotes. A value that is not set prints nothing; the literal text around the placeholder stays, and there is no message.

`{chapter}` (in v1, D-22) is the text of the first level-1 heading that starts on the current page; if no level-1 heading starts on the page, the text of the last level-1 heading before the page; empty before the first level-1 heading. The text is the heading text without the heading number, footnotes and emphasis; a reference or math in the heading is printed as in the heading, and so are quotes (`text.smart_quotes`). Inline code is printed as its plain text, in the style of the header or footer. Implementation: after each level-1 heading the emitter writes this text as `#metadata([<text>])<pm-chapter>` (doc 08, Emission rules), and the header queries `<pm-chapter>` with this rule. The header never renders `heading.body`: a copy of the body duplicates footnotes in the heading and shifts their numbers (backlog 004, S0.10). The rule "last level-1 heading before the top of the page" is wrong when a chapter starts on the page.

### Placement

- The slot decides the alignment: `left`, `center` or `right`. The `align`, `spacing`, `tab_size`, `keep_with_next` and `keep_together` of the style do not apply.
- The column widths depend only on which texts are configured (not empty), not on what they print: one text has the full width; `left` and `right` have half each; `center` with one or both side texts has thirds. The gap between columns is 1em, measured in the font size of the header or footer style. Long text wraps inside its column.
- The header ends 30% of the top margin above the text area, and the footer starts 30% of the bottom margin below it. There is no config key for this in v1.
- Known limit: text too tall for the margin runs off the page.

## Page numbering

`layout.page_numbering` applies from the start of the document; each `{pages format=... start=...}` (doc 03, Block directives) starts a new section with its own format and start.

- `format` is `arabic` or `roman`, in both places; `roman` is upper-case (I, II). The other number styles of doc 05 are not accepted. In `page_numbering` any other name is `E-CFG-VALUE`.
- `start` is a whole number from 1 to 9999, in both places. In `page_numbering` any other whole number is `E-CFG-VALUE` at the value. The limit applies to `start` only; the pages after it can have higher numbers.

## Page invariants

- INV-PAGE-1: Page size and margins always come from the active layout; there is no per-page override other than `{layout name}`.
- INV-PAGE-2: `{pagebreak}` always starts a new page, even on an empty page when explicit (no silent suppression).
- INV-PAGE-3: After `{pages format=... start=...}`, page numbers start again from `start` in the given format (`arabic` or `roman`). It starts a new page only if the current page is not empty, so it gives no blank page at the start of the document or right after `{pagebreak}`. Header/footer placeholders follow it. The library computes the numbers from the start of the section and the physical page; Typst's `counter(page)` is not changed.
- `{pagebreak}`, `{pages}` and `{layout}` are allowed only at the top level of a content file (doc 03, Block directives), because Typst cannot start a page inside a container.
- INV-PAGE-4: The title page (`.titlepage`) has no header/footer and does not consume page number 1 unless `titlepage.counts: true`.
- INV-PAGE-5: `valign` is honoured only for boxes, table cells and the title page (R-STY-6). The title page is a box whose height is the page body.
- INV-PAGE-6: `keep_with_next` and `keep_together` come only from styles (R-PAGE-10). No Markdown syntax for them. Mapping: `keep_with_next` -> `block(sticky: true)`, `keep_together` -> `block(breakable: false)`; both may be set on one block. Exception: a figure whose caption alone is too long for one page stays breakable (doc 03, Figures). Typst headings keep with the next block by default, so heading styles default to `keep_with_next: true`. `{colbreak}` anywhere inside a `keep_together` block is an error (doc 03, Context checks), because Typst ignores a column break in an unbreakable block. The blocks that count are divs (by the style of their class; `.columns` has none), list items (style `list_item`) and blockquotes (style `quote`), with the flattened value, so a `keep_together` inherited through `based_on` counts.
- INV-PAGE-7: `columns > 1` is allowed for the whole document, for a page layout (an entry of `page_layouts`) or for `.columns n=N` divs. Figures and display equations span one column by default. Spanning all columns is possible only as a float at the top or bottom of the page (inside a `.columns` div: of that div), never in-flow at the source position: `figure(placement: top|bottom, scope: "parent")` for figures, `place(top|bottom, scope: "parent", float: true)` for display equations. Floats keep source-order numbers, so the visible order can differ from the numbering (Fig. 2 above Fig. 1 on a page).

Open point (keep rules): a `keep_together` block taller than the page body cannot be honoured. Typst starts it on a new page and the part below the page bottom is lost, without any diagnostic (backlog 004, S0.6). This is a known limitation; whether and how `pgm` can warn about it is not decided. The own block of a figure is not affected: the image is reduced, or the figure breaks across pages (doc 03, Figures). A figure inside another `keep_together` block that is higher than a page is still cut.

## TOC, lists of figures and tables

Placed by `{toc}`, `{lof}`, `{lot}`. Page numbers are computed at render time (INV-PAGE-3). In the table of contents they are shown as `{page}` prints them on the target page, in the format of its section.

Table of contents (D-45):

- Configuration: `layout.toc.depth` (1 to 3, default 3) and `layout.toc.leader` (`dots` or `none`, default `dots`). Invalid values: doc 04, Config validation checklist.
- `{toc}` prints the label `names.contents` (doc 10) in style `toc_title`, then one entry in style `toc_<k>` for every heading of the document with level k <= `depth`, in document order. Without entries, only the title is printed. When `language` is not set, `{toc}` is an error (`E-I18N-LANG`, doc 10).
- Numbers shown in entries are the displayed heading numbers, for a numbered level-1 appendix heading preceded by the appendix word (doc 05 INV-NUM-3). An unnumbered heading has an entry without a number.
- The title is not a heading: it has no number and no entry, opens or closes no scope, and does not clear the list history.
- The table ignores the scope offset. An entry starts at `(k-1) * indent_step` and is laid out like a heading (doc 05), with its own number measured in the entry's style, using `numbering.heading.gap` and `min_width`. `align` of `toc_1..3` works as for headings (doc 05 INV-NUM-7, D-47): `center` and `right` align each line between `marker_x` and the right edge, without hanging indent. The last line is always filled by the leader space and the page number, so `align` shows only on the lines before it; with `center` and `right` the last line starts at `marker_x`, also when `leader` is `none`.
- The page number is at the right edge of the last line, after the leader; with `leader: none` the space is empty. When the last word of the title fits on its line but not together with the page number, the page number goes to a line of its own, at the right edge; it never leaves the text area.
- The leader has a fixed space of 0.3em on each side, to the title and to the page number. `underline: true` in `toc_1..3` underlines the whole entry, also the leader and the page number.
- A hyphen or full stop at a line end can extend up to about 2.2pt past the right edge (probably Typst's default hanging punctuation). The page number is not affected.
- Gaps before, inside and after the table: doc 08 INV-BE-3.

Entries in the table of contents show the heading text, and entries in the lists of figures and tables the caption, without footnotes, for the same reason as `{chapter}` (D-22): a footnote rendered twice takes a second number.

## Title page, abstract, keywords

Title page and abstract are fenced divs with same-named styles. Keywords come from `keywords` in `pgm.yml` (doc 04, Document metadata) and go to the PDF metadata (doc 08). There is no directive that prints them; to show them, write them as text, for example in the `abstract` div.

## Footnotes

Rendered by the engine at page bottom in style `footnote`; numbering arabic, restart per document (config later).

## Out of scope in v1

Odd/even layouts, inner/outer margins, widows/orphans: see future work FW-03, FW-04.
