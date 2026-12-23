# 06. Page layout

Covers R-PAGE-*, R-STR-1/5/7.

## layout.yml (sketch)

```yaml
layout:
  page: { size: A4, margins: { top: 25mm, right: 20mm, bottom: 25mm, left: 20mm } }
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
    landscape: { size: A4, orientation: landscape }
  toc: { depth: 3, leader: dots }
```

Placeholders: `{page}`, `{pages}`, `{title}`, `{author}`, `{date}`, `{chapter}`. Unknown placeholders are errors.

`{chapter}` (in v1, D-22) is the text of the first level-1 heading that starts on the current page; if no level-1 heading starts on the page, the text of the last level-1 heading before the page; empty before the first level-1 heading. The text is the heading text without footnotes and without the heading number. Implementation: after each level-1 heading the emitter writes `#metadata(<plain text without footnotes>)<pm-chapter>`, and the header queries `<pm-chapter>` with this rule. The header never renders `heading.body`: a copy of the body duplicates footnotes in the heading and shifts their numbers (backlog 004, S0.10). The rule "last level-1 heading before the top of the page" is wrong when a chapter starts on the page.

- INV-PAGE-1: Page size and margins always come from the active layout; there is no per-page override other than `{layout name}`.
- INV-PAGE-2: `{pagebreak}` always starts a new page, even on an empty page when explicit (no silent suppression).
- INV-PAGE-3: `{pages format=... start=...}` starts a new page and restarts the counter; roman/arabic switch. Header/footer placeholders follow it.
- `{pagebreak}`, `{pages}` and `{layout}` are allowed only at the top level of a content file (doc 03, Block directives), because Typst cannot start a page inside a container.
- INV-PAGE-4: The title page (`.titlepage`) has no header/footer and does not consume page number 1 unless `titlepage.counts: true`.
- INV-PAGE-5: `valign` is honoured only for boxes, table cells and the title page (R-STY-6). The title page is a box whose height is the page body.
- INV-PAGE-6: `keep_with_next` and `keep_together` come only from styles (R-PAGE-10). No Markdown syntax for them. Mapping: `keep_with_next` -> `block(sticky: true)`, `keep_together` -> `block(breakable: false)`; both may be set on one block. Typst headings keep with the next block by default, so heading styles default to `keep_with_next: true`.
- INV-PAGE-7: `columns > 1` is allowed for the whole document or `.columns n=N` divs. Figures and display equations span one column by default. Spanning all columns is possible only as a float at the top or bottom of the page (inside a `.columns` div: of that div), never in-flow at the source position: `figure(placement: top|bottom, scope: "parent")` for figures, `place(top|bottom, scope: "parent", float: true)` for display equations. Floats keep source-order numbers, so the visible order can differ from the numbering (Fig. 2 above Fig. 1 on a page).

Open point (keep rules): a `keep_together` block taller than the page body cannot be honoured. Typst starts it on a new page and the part below the page bottom is lost, without any diagnostic (backlog 004, S0.6). This is a known limitation; whether and how `pgm` can warn about it is not decided.

## TOC, lists of figures and tables

Placed by `{toc}`, `{lof}`, `{lot}`. Entry styles `toc_1..toc_3`, title style `toc_title`. Numbers shown in entries are the displayed heading numbers. Page numbers come from Typst. Depth configurable. Entries in the lists of figures and tables show the caption without footnotes, for the same reason as `{chapter}` (D-22): a footnote rendered twice takes a second number.

## Title page, abstract, keywords

Title page and abstract are fenced divs with same-named styles. Keywords come from front matter and go to the PDF metadata (doc 03). There is no directive that prints them; to show them, write them as text, for example in the `abstract` div.

## Footnotes

Rendered by the engine at page bottom in style `footnote`; numbering arabic, restart per document (config later).

## Out of scope in v1

Odd/even layouts, inner/outer margins, widows/orphans: see future work FW-03, FW-04.
