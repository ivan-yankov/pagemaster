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

Placeholders: `{page}`, `{pages}`, `{title}`, `{author}`, `{date}`, `{chapter}` (text of the current level-1 heading). Unknown placeholders are errors.

- INV-PAGE-1: Page size and margins always come from the active layout; there is no per-page override other than `{layout name}`.
- INV-PAGE-2: `{pagebreak}` always starts a new page, even on an empty page when explicit (no silent suppression).
- INV-PAGE-3: `{pages format=... start=...}` starts a new page and restarts the counter; roman/arabic switch. Header/footer placeholders follow it.
- INV-PAGE-4: The title page (`.titlepage`) has no header/footer and does not consume page number 1 unless `titlepage.counts: true`.
- INV-PAGE-5: `valign` is honoured only for boxes, table cells and the title page (R-STY-6). The title page is a box whose height is the page body.
- INV-PAGE-6: `keep_with_next` and `keep_together` come only from styles (R-PAGE-10). No Markdown syntax for them.
- INV-PAGE-7: `columns > 1` is allowed for the whole document or `.columns n=N` divs; figures and display equations span one column unless style says otherwise (spike item).

## TOC, lists of figures and tables

Placed by `{toc}`, `{lof}`, `{lot}`. Entry styles `toc_1..toc_3`, title style `toc_title`. Numbers shown in entries are the displayed heading numbers. Page numbers come from Typst. Depth configurable.

## Title page, abstract, keywords

Title page and abstract are fenced divs with same-named styles. Keywords come from front matter and can be inserted with the directive `{keywords}` (renders in style `abstract`), optional in v1.

## Footnotes

Rendered by the engine at page bottom in style `footnote`; numbering arabic, restart per document (config later).

## Out of scope in v1

Odd/even layouts, inner/outer margins, widows/orphans: see future work FW-03, FW-04.
