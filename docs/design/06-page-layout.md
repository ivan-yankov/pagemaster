# 06. Page layout

Covers R-PAGE-*, R-STR-1/5/7.

## layout.yml (sketch)

```yaml
page: { width: 210mm, height: 297mm }    # A4
margins: { top: 25mm, bottom: 25mm, left: 25mm, right: 25mm }
layout:
  columns: 1
  indent_step: 1.2em
  scope_indent: true
  header:
    left: "{title}"
    center: ""
    right: "{chapter}"
    style: header
    first_page: none          # none | same
  footer:
    center: "{page}"
    style: footer
  page_numbering: { format: arabic, start: 1 }
  page_layouts:
    landscape: { page: { width: 297mm, height: 210mm } }   # example; base defines no entries
  toc: { depth: 3, leader: dots }
```

## Page layouts

The document's own layout is the top-level `page` and `margins` and `layout.columns`. `layout.page_layouts` is a map of named layouts, selected with `{layout name}` (doc 03, Context checks; D-49).

- `layout.columns` is a whole number, 1 or more; the base default is 1.
- An entry accepts `columns`, `page: { width, height }` and `margins: { top, bottom, left, right }`, with the shape and value checks of the document's own keys. Any other key is `E-CFG-UNKNOWN-KEY`.
- A value the entry does not set, also a single `width` or `top`, comes from the document's own layout, never from the layout that was active before.
- Entries merge by name and by key across base, template and project, like other maps (doc 04, Files). Unset values are filled after the merge.
- An entry with a `null` value (`wide:`) is the same as `wide: {}`: it declares the entry and sets nothing (doc 04, Files).
- `{layout default}` returns to the document's own layout. `default` is a reserved name: an entry called `default`, also with a `null` value, is `E-CFG-VALUE` at that key.
- Error codes and positions: doc 04, Config validation checklist and Positions of page layout errors.

Placeholders: `{page}`, `{pages}`, `{title}`, `{author}`, `{date}`, `{chapter}`. Unknown placeholders are errors.

`{title}`, `{author}` and `{date}` are the values of `title`, `author` and `date` in `pgm.yml` (doc 04, Document metadata). A list of authors is printed in its order, separated by a comma and a space: `A. Author, B. Author`. `{date}` is the text as written.

`{chapter}` (in v1, D-22) is the text of the first level-1 heading that starts on the current page; if no level-1 heading starts on the page, the text of the last level-1 heading before the page; empty before the first level-1 heading. The text is the heading text without footnotes and without the heading number. Implementation: after each level-1 heading the emitter writes `#metadata(<plain text without footnotes>)<pm-chapter>`, and the header queries `<pm-chapter>` with this rule. The header never renders `heading.body`: a copy of the body duplicates footnotes in the heading and shifts their numbers (backlog 004, S0.10). The rule "last level-1 heading before the top of the page" is wrong when a chapter starts on the page.

- INV-PAGE-1: Page size and margins always come from the active layout; there is no per-page override other than `{layout name}`.
- INV-PAGE-2: `{pagebreak}` always starts a new page, even on an empty page when explicit (no silent suppression).
- INV-PAGE-3: `{pages format=... start=...}` starts a new page and restarts the counter; roman/arabic switch. Header/footer placeholders follow it.
- `{pagebreak}`, `{pages}` and `{layout}` are allowed only at the top level of a content file (doc 03, Block directives), because Typst cannot start a page inside a container.
- INV-PAGE-4: The title page (`.titlepage`) has no header/footer and does not consume page number 1 unless `titlepage.counts: true`.
- INV-PAGE-5: `valign` is honoured only for boxes, table cells and the title page (R-STY-6). The title page is a box whose height is the page body.
- INV-PAGE-6: `keep_with_next` and `keep_together` come only from styles (R-PAGE-10). No Markdown syntax for them. Mapping: `keep_with_next` -> `block(sticky: true)`, `keep_together` -> `block(breakable: false)`; both may be set on one block. Exception: a figure whose caption alone is too long for one page stays breakable (doc 03, Figures). Typst headings keep with the next block by default, so heading styles default to `keep_with_next: true`. `{colbreak}` anywhere inside a `keep_together` block is an error (doc 03, Context checks), because Typst ignores a column break in an unbreakable block. The blocks that count are divs (by the style of their class; `.columns` has none), list items (style `list_item`) and blockquotes (style `quote`), with the flattened value, so a `keep_together` inherited through `based_on` counts.
- INV-PAGE-7: `columns > 1` is allowed for the whole document, for a page layout (an entry of `page_layouts`) or for `.columns n=N` divs. Figures and display equations span one column by default. Spanning all columns is possible only as a float at the top or bottom of the page (inside a `.columns` div: of that div), never in-flow at the source position: `figure(placement: top|bottom, scope: "parent")` for figures, `place(top|bottom, scope: "parent", float: true)` for display equations. Floats keep source-order numbers, so the visible order can differ from the numbering (Fig. 2 above Fig. 1 on a page).

Open point (keep rules): a `keep_together` block taller than the page body cannot be honoured. Typst starts it on a new page and the part below the page bottom is lost, without any diagnostic (backlog 004, S0.6). This is a known limitation; whether and how `pgm` can warn about it is not decided. The own block of a figure is not affected: the image is reduced, or the figure breaks across pages (doc 03, Figures). A figure inside another `keep_together` block that is higher than a page is still cut.

## TOC, lists of figures and tables

Placed by `{toc}`, `{lof}`, `{lot}`. Page numbers come from Typst.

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
