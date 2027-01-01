# 06. Page layout

Covers R-PAGE-*, R-STR-1/5/6/7.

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
  page_start_levels: []     # heading levels that start a new page, e.g. [1, 2] (see Headings that start a page)
  page_layouts:
    landscape: { page: { width: 297mm, height: 210mm } }   # example only; base defines no entries
  toc: { depth: 3, leader: dots }
  titlepage: { counts: false }   # true: title pages use page numbers
```

All values are those of the base template, where every key is visible, except the `landscape` entry, which is only an example. So base prints an empty header and the page number in the centre of the footer. Running heads with the title or the chapter, such as `left: "{title}"` and `right: "{chapter}"`, belong to the `article` and `book` templates. The `presentation` template prints no header, and the page number at the right of the footer (doc 11, The template `presentation`).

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
- `width` and `height` must be greater than 0: a negative value is `E-CFG-NEGATIVE`, and 0 is `E-CFG-VALUE`. A negative margin is `E-CFG-NEGATIVE`; a margin of 0 is valid.
- Smallest text area (D-64): `width - left - right` and `height - top - bottom` must each be at least 5em, measured in the `body` font size (55pt, about 19.4mm, at 11pt). Exactly 5em is valid; less is `E-CFG-VALUE`, one error per direction. This is checked after the merge, with `em` converted to `pt`.
- For this limit and the smallest column width (INV-PAGE-7), lengths are compared in `pt` with a tolerance of 0.001pt, so rounding in unit conversion never rejects a layout that is exactly at the limit.

## Page layouts

The document's own layout is the top-level `page` and `margins` and `layout.columns`. `layout.page_layouts` is a map of named layouts, selected with `{layout name}` (doc 03, Context checks; D-49).

- `layout.columns` is a whole number, 1 or more; the base default is 1. The width of the columns sets the upper limit (INV-PAGE-7).
- An entry accepts `columns`, `page` (a mapping or a name, see Page size) and `margins: { top, bottom, left, right }`, with the shape and value checks of the document's own keys. Any other key is `E-CFG-UNKNOWN-KEY`.
- A value the entry does not set, also a single `width` or `top`, comes from the document's own layout, never from the layout that was active before.
- Entries merge by name and by key across base, template and project, like other maps (doc 04, Files). Unset values are filled after the merge.
- The smallest text area (Page size) and the smallest column width (INV-PAGE-7) hold for the document's own layout and for every filled entry, also one that no `{layout}` uses. One mistake gives one error (D-64):
  - An entry that takes all values of a direction (`left`, `right` and `width`, or `top`, `bottom` and `height`) from the document gives no error for that direction; only the document's error is reported.
  - An entry that takes `columns`, `left`, `right` and `width` from the document gives no error for its columns.
  - When the text area of a layout is too narrow, the columns of that layout are not checked.
- An entry with a `null` value (`wide:`) is the same as `wide: {}`: it declares the entry and sets nothing (doc 04, Files).
- `{layout default}` returns to the document's own layout. `default` is a reserved name: an entry called `default`, also with a `null` value, is `E-CFG-VALUE` at that key.
- `{layout name}` starts a new page only if the current page is not empty, also when the named layout is already active. So there is no blank page at the start of the document or directly after `{pagebreak}`, `{pages}` or another `{layout}`; the empty page gets the new layout. Exception: a page with a raw Typst block is never empty (INV-PAGE-3). Directly after a title page there is one break. `{pagebreak}` directly after `{layout}` leaves an empty page in the new layout (INV-PAGE-2). A `{layout}` that ends the document starts an empty last page, like `{pages}`.
- Error codes and positions: doc 04, Config validation checklist and Positions of page layout errors.

## Headings that start a page

`layout.page_start_levels` is a list of heading levels, whole numbers from 1 to 6 in any order, each at most once. The default is the empty list: no heading starts a page. A heading of a listed level starts a new page (INV-PAGE-8, D-76). Errors: doc 04, Config validation checklist.

- The setting applies to numbered and unnumbered headings, in the main part and in the appendix. It does not depend on `numbering.heading.enabled`. A listed level does not include the levels above or below it.
- It applies only at the top level of the document body, and only while the active layout has one column. A heading in a fenced div (also a title page or a `.columns` div), a block quote or a list item, or in a document or page layout with `columns` above 1, ignores it: the heading stays where it is, without a message. After a `{layout}` that returns to one column the setting applies again.
- The break comes only if the current page is not empty, by the same rules as for `{pages}` and `{layout}` (INV-PAGE-3). So there is no blank page at the start of the document, after a title page, or after `{pagebreak}`, `{pages}` or `{layout}`. A page with a raw Typst block is never empty, so after one on the same page there is always a break, also when the block prints nothing.
- Two such headings in a row give a page with only the first one. `keep_with_next` of the block before the break has no effect across it.
- The heading is the first block on its page, so there is no gap above it (doc 04 INV-STY-5). Its offset and scope do not change.
- The page layout stays active, and the page numbers go on: the break starts no section. On the new page `{chapter}` follows its usual rule (Placeholders).
- The table of contents and the titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` are not affected: entries and these titles are not headings and start no page.
- The list holds for the whole document and is not allowed in an entry of `page_layouts` (`E-CFG-UNKNOWN-KEY`).

## Headers and footers

`layout.header` and `layout.footer` have the same keys: the texts `left`, `center` and `right`, `style` and `first_page` (D-53).

- `first_page` is `none` (nothing is printed on the first page) or `same` (as on the other pages). The default is `none` for the header and `same` for the footer. It means the first physical page of the document, not the first page of each section. If the first page is a title page, `first_page` has no visible effect; the page after it is not a first page.
- `style` names a style of the merged styles that is not `kind: box`; anything else is `E-CFG-VALUE` (doc 04, Positions of page layout errors).

### Placeholders

The texts may contain `{page}`, `{pages}`, `{title}`, `{author}`, `{date}` and `{chapter}`. Names are case-sensitive. An unknown placeholder or an unbalanced `{` or `}` is `E-CFG-PATTERN` (doc 04), so a literal brace cannot be written.

`{page}` is the number of the current page. `{pages}` is the number of the last page of the current section, without the title pages that are not counted (INV-PAGE-4). Both are in the format of that section (see Page numbering). `{pages}` equals the page count when there are no `{pages ...}` directives, `start` is 1 and no title page is left out of the count (INV-PAGE-4).

`{title}`, `{author}` and `{date}` are the values of `title`, `author` and `date` in `pgm.yml` (doc 04, Document metadata). A list of authors is printed in its order, separated by a comma and a space: `A. Author, B. Author`. These values and the literal text of the header and footer are printed as written: `text.smart_quotes` does not change their quotes, and a line break in a value (`title: "A\nB"`) is kept. A value that is not set prints nothing; the literal text around the placeholder stays, and there is no message.

`{chapter}` (in v1, D-22, D-69) is the text of the first chapter title that starts on the current page; if no chapter title starts on the page, the text of the last one before the page; empty before the first one. A chapter title is a level-1 heading or the title printed by `{toc}`, `{lof}`, `{lot}`, `{index}` or `{bibliography}`, also in a fenced div. These five titles count like a level-1 heading for `{chapter}` only; they are not headings (see the sections on these directives). A directive whose locale label is an empty string prints no title, so it does not count, and the previous chapter title stays in force. So the title of a table of contents stays in the header on its next pages, and in the text after it, until the next chapter title.

For the title of a directive, the text is its locale label, for example `names.contents` (doc 10), and its page is the one on which the title is printed. For a heading, the text is the heading text without the heading number, footnotes, citations and emphasis; a reference or math in the heading is printed as in the heading, and so are quotes (`text.smart_quotes`). Inline code is printed as its plain text, in the style of the header or footer. Implementation: after each level-1 heading the emitter writes this text as `#metadata([<text>])<pm-chapter>`, and the library marks the title of a directive with `<pm-title>` (doc 08, Emission rules, Chapter text). The header queries the level-1 headings, `<pm-chapter>` and `<pm-title>`, and applies this rule to them. The page of a heading text is that of its heading, because Typst can put the metadata after a heading on the next page (`spike/027-page-sections`). The header never renders `heading.body`: a copy of the body duplicates footnotes in the heading and shifts their numbers (backlog 004, S0.10). The rule "last chapter title before the top of the page" is wrong when a chapter starts on the page.

### Placement

- The slot decides the alignment: `left`, `center` or `right`. The `align`, `spacing`, `tab_size`, `keep_with_next` and `keep_together` of the style do not apply. So the `align: center` of the base style `header`, which `footer` inherits, has no effect here.
- The column widths depend only on which texts are configured (not empty), not on what they print: one text has the full width; `left` and `right` have half each; `center` with one or both side texts has thirds. The gap between columns is 1em, measured in the font size of the header or footer style. Long text wraps inside its column. When the texts of the header have different numbers of lines, their last lines are at the same height.
- The header ends 30% of the top margin above the text area, and the footer starts 30% of the bottom margin below it. There is no config key for this in v1.
- Known limit: text too tall for the margin runs off the page.

## Page numbering

`layout.page_numbering` applies from the start of the document; each `{pages format=... start=...}` (doc 03, Block directives) starts a new section with its own format and start.

- `format` is `arabic` or `roman`, in both places; `roman` is upper-case (I, II). The other number styles of doc 05 are not accepted. In `page_numbering` any other name is `E-CFG-VALUE`.
- `start` is a whole number from 1 to 9999, in both places. In `page_numbering` any other whole number is `E-CFG-VALUE` at the value. The limit applies to `start` only; the pages after it can have higher numbers.

The number of a page (INV-PAGE-3, INV-PAGE-4):

```text
number = section.start + (page - section.page)
         - (uncounted title pages from section.page to page, inclusive)
```

`page` is the physical page and `section.page` the physical page on which the section starts. A title page that continues on more pages counts here with each of them. `{pages}` uses the same formula on the last physical page of the section, so it gives the last counted number. Examples for a title page of one page:

| Case | Number of the next page, `counts: false` | `counts: true` |
|---|---|---|
| title page on page 1, `start` 1 | 1 | 2 |
| title page on page 1, `start` 5 | 5 | 6 |
| `{pages ... start=1}` directly before the title page | 1 | 2 |
| `{pages ... start=1}` directly after the title page | 1 | 1 |
| title page after page 3 of a section | 4 | 5 |

## Page invariants

- INV-PAGE-1: Page size and margins always come from the active layout; there is no per-page override other than `{layout name}`.
- INV-PAGE-2: `{pagebreak}` always starts a new page, even on an empty page when explicit (no silent suppression).
- INV-PAGE-3: After `{pages format=... start=...}`, page numbers start again from `start` in the given format (`arabic` or `roman`). It starts a new page only if the current page is not empty, so it gives no blank page at the start of the document or right after `{pagebreak}`. `{appendix}` prints nothing, so a page that holds only `{appendix}` is empty, for `{pages}` and for `{layout}`. Exception: a raw Typst block (doc 03, Raw Typst) always counts as content of the page, also when it is empty or prints nothing, because `pgm` cannot know what it prints. So `{pages}` or `{layout}` after a raw block at the start of the document starts a new page, and the first page can be blank. Header/footer placeholders follow it. The library computes the numbers from the start of the section and the physical page, without the title pages that are not counted (INV-PAGE-4); Typst's `counter(page)` is not changed.
- `{pagebreak}`, `{pages}` and `{layout}` are allowed only at the top level of a content file (doc 03, Block directives), because Typst cannot start a page inside a container.
- INV-PAGE-4: A title page has no header and no footer. With `layout.titlepage.counts: false` its pages have no number and the numbers skip them: the next page has the number the title page would have had. With `true` they are counted like other pages, but the number is not printed on them. This holds in every section, for `{page}`, `{pages}`, the table of contents, the lists of figures and tables and the index. An entry for a heading, figure or table on a title page that is not counted shows no page number (the leader stays). The index leaves out occurrences on title pages that are not counted.
- INV-PAGE-5: `valign` is honoured only for boxes, table cells and the title page (R-STY-6). The title page is a box whose height is the page body, or the part of it above the footnotes (Title page). A box other than the title page is as high as its content, so its `valign` changes nothing visible. It is still required (doc 04 INV-STY-9), and there is no warning.
- INV-PAGE-6: `keep_with_next` and `keep_together` come only from styles (R-PAGE-10). No Markdown syntax for them. Mapping: `keep_with_next` -> `block(sticky: true)`, `keep_together` -> an unbreakable block (doc 08, How blocks are drawn); both may be set on one block. Exceptions for figures, one with a very long caption and one with a footnote in its caption: doc 05, Captions. Typst headings keep with the next block by default, so heading styles default to `keep_with_next: true`. `{colbreak}` anywhere inside a `keep_together` block is an error (doc 03, Context checks), because Typst ignores a column break in an unbreakable block. The blocks that count are divs (by the style of their class; `.columns` has none), list items (style `list_item`) and blockquotes (style `quote`), with the flattened value, so a `keep_together` inherited through `based_on` counts. The flags of a div apply to the whole div, not to the paragraphs in it (doc 04, Spacing model). This and all other rules for divs in this document hold for block quotes too (doc 05, Layout model; D-61). A div with `keep_with_next` and without `keep_together` moves to the next page as a whole when its end and the next block do not fit on the page, also when it is longer than a page, and leaves the rest of the page empty. `keep_with_next` of a block works only towards the next block of the same flow. A block that is the last one in a `.columns` div or in any other fenced div can end a page alone, also a heading, although the block after a `.columns` div sees its style for the gap (D-55). This is a limit of Typst: 0.15.1 has no reliable way to keep a heading at the end of a div with the text after the div. Put the heading after the div to keep it with the text that follows. A heading directly before a tall image can also stay alone on its page (doc 03, Figures, Height).
- INV-PAGE-7: `columns > 1` is allowed for the whole document, for a page layout (an entry of `page_layouts`) or for `.columns n=N` divs. Each column must be at least 5em wide, measured in the `body` font size: with n columns its width is `(text width - (n - 1) * gap) / n`, where the gap is 1.5em of `body` (next bullet). Exactly 5em is valid. There is no other upper limit for n. With the base margins and an 11pt `body`, at most 6 columns fit on A4 and 4 on A5. Too many columns are `E-CFG-VALUE` for `layout.columns` and for the `columns` of an entry (doc 04, Positions of page layout errors), and `E-SRC-DIV-KEY` for a `.columns` div (doc 03, Classes and keys, which also says which text width counts there). Figures, tables and display equations span one column. v1 has no syntax or configuration for spanning all columns (FW-18). A later version can do it only as a float at the top or bottom of the page (inside a `.columns` div: of that div), never in-flow at the source position: `figure(placement: top|bottom, scope: "parent")` for figures, `place(top|bottom, scope: "parent", float: true)` for display equations. Floats keep source-order numbers, so the visible order can differ from the numbering (Fig. 2 above Fig. 1 on a page).
- INV-PAGE-8: A heading whose level is in `layout.page_start_levels`, at the top level of the document body and in an active layout with one column, is the first block on its page. It starts a new page only if the current page is not empty (INV-PAGE-3), so it never causes a blank page, except after a raw Typst block that prints nothing. Every other heading starts no page: one of another level, in a container (fenced div, block quote, list item), or in a layout with several columns. It gives no message, and no content is lost.
- Columns are equally wide. The gap between them is 1.5em, measured in the `body` font size and emitted in `pt`, for the document, page layouts and `.columns` divs. There is no config key for this in v1. Columns are filled in order and are not balanced, also at the end of a `.columns` div and on the last page. Text that fits in the first column leaves the others empty; `{colbreak}` divides it.

Open point (keep rules): a `keep_together` block taller than the page body cannot be honoured. Typst starts it on a new page and the part below the page bottom is lost, without any diagnostic (backlog 004, S0.6). This is a known limitation; whether and how `pgm` can warn about it is not decided. The own block of a figure is not affected: the image is reduced, or the figure breaks across pages (doc 03, Figures). A figure inside another `keep_together` block that is higher than a page is still cut. Example: a tall image in a block quote with `keep_together` fits when it is the only block of the quote; with other blocks the quote is higher than a page and is cut. Without `keep_together` the image is reduced to one page and stands on its own page.

## TOC, lists of figures and tables

Placed by `{toc}`, `{lof}`, `{lot}`. Page numbers are computed at render time (INV-PAGE-3). In all three they are shown as `{page}` gives them for the target page, in the format of its section; for title pages see INV-PAGE-4.

Table of contents (D-45):

- Configuration: `layout.toc.depth` (1 to 3, default 3) and `layout.toc.leader` (`dots` or `none`, default `dots`). Invalid values: doc 04, Config validation checklist.
- `{toc}` prints the label `names.contents` (doc 10) in style `toc_title`, then one entry in style `toc_<k>` for every heading of the document with level k <= `depth`, in document order. Without entries, only the title is printed. When `language` is not set, `{toc}` is an error (`E-I18N-LANG`, doc 10).
- Numbers shown in entries are the displayed heading numbers, for a numbered level-1 appendix heading preceded by the appendix word (doc 05 INV-NUM-3). An unnumbered heading, with `{-}` or because heading numbers are off (doc 05 INV-NUM-1), has an entry without a number.
- The title is not a heading: it has no number and no entry, opens or closes no scope, and does not clear the list history. It does set `{chapter}` (Placeholders; D-69).
- The table ignores the scope offset. An entry starts at `(k-1) * indent_step`, in a fenced div counted from the left edge of its content (doc 05, Layout model), and is laid out like a heading (doc 05), with its own number measured in the entry's style, using `numbering.heading.gap` and `min_width`. `align` of `toc_1..3` works as for headings (doc 05 INV-NUM-7, D-47): `center` and `right` align each line between `marker_x` and the right edge, without hanging indent. The last line is always filled by the leader space and the page number, so `align` shows only on the lines before it; with `center` and `right` the last line starts at `marker_x`, also when `leader` is `none`.
- The page number is at the right edge of the last line, after the leader; with `leader: none` the space is empty. When the last word of the title fits on its line but not together with the page number, the page number goes to a line of its own, at the right edge; it never leaves the text area.
- The leader has a fixed space of 0.3em on each side, to the title and to the page number. `underline: true` in `toc_1..3` underlines the whole entry, also the leader and the page number.
- A hyphen or full stop at a line end can extend up to about 2.2pt past the right edge (probably Typst's default hanging punctuation). The page number is not affected.
- Gaps before, inside and after the table: doc 08 INV-BE-3.

Lists of figures and tables (D-55):

- `{lof}` prints the label `names.list_of_figures`, `{lot}` prints `names.list_of_tables` (doc 10), in style `toc_title`. Like the title of the table of contents, it is not a heading, but sets `{chapter}`. When `language` is not set, the directive is an error (`E-I18N-LANG`).
- Every entry has the style `toc_2` and starts at offset 0, in a fenced div at the left edge of its content. The scope offset is ignored.
- An entry is the label word and number, the caption, the leader and the page number: `Figure 1.1 Caption ..... 5`. There is no `caption_sep`. The label word and number together take the place of the heading number in a TOC entry: `numbering.heading.gap` and `min_width`, hanging indent, wrapping, `align`, `underline` and the place of the page number work as there.
- `layout.toc.leader` applies to these lists too; `layout.toc.depth` does not.
- The page number is what `{page}` gives for the page of the element, in the format of its section. For an element on a title page that is not counted it is empty (INV-PAGE-4).
- `{lof}` lists every numbered figure, `{lot}` every numbered table, in document order, also in containers, title pages and the appendix. An element without a caption has an entry with only the label word and number. An element with `{-}` has no entry.
- Schemes are in neither list; v1 has no list of schemes.
- Without entries, only the title is printed.

Entries in the table of contents show the heading text, and entries in the lists of figures and tables the caption, without footnotes and citations, for the same reason as `{chapter}` (D-22): a footnote rendered twice takes a second number, and a citation in a list at the start of the document would come first in the order of a numeric citation style (D-57). In the heading and the caption themselves citations are printed. Known limit: the space before a removed citation stays. `# Title [@a].` is `Title .` in the table of contents, and `# Title [@a] end` has two spaces in the PDF bookmark.

## Alphabetical index

Placed by `{index}` (D-56). It may be used more than once; each one prints the whole index of the document.

Entries:

- Two terms are one entry when their texts are equal after emphasis is removed, every run of white space, including line ends and hard line breaks (doc 03), becomes one space, and the ends are trimmed. Case counts: `Matrix` and `matrix` are two entries. Unicode forms are not normalised.
- The entry shows this text, without emphasis, and is sorted by it. `text.smart_quotes` applies as in the text.

Order, computed in Go:

- Texts are compared character by character in lower case; a text that is the beginning of another comes first.
- Character groups, in this order: space; other characters; digits (every Unicode decimal digit, not only `0` to `9`); letters. With `language: bg` the letters are Cyrillic, Latin, others; with any other language Latin, Cyrillic, others.
- Inside a group the order is that of the code points, which for `а` to `я` is the Bulgarian alphabet. `ѝ` is compared as `и`. Numbers are compared digit by digit (`10` before `2`).
- If two texts are still equal, the code points of the original texts decide (`Matrix` before `matrix`).
- Known limit: other letters outside `a` to `z` and `а` to `я` come after `z` or `я` (`Müller` after `mz`).

Page numbers:

- An occurrence counts on the page where the printed term ends. Copies of a term do not count: in the table of contents, the lists of figures and tables, `{chapter}`, and a table header repeated on a later page.
- Pages are in the order of the physical pages, each page once, as `{page}` shows them in the format of their section. There are no ranges. Two pages with the same number in different sections are both printed.
- An occurrence on a title page that is not counted is left out (INV-PAGE-4). An entry with no other occurrence shows only its text.

Listing:

- `{index}` prints the label `names.index` (doc 10) in style `toc_title`. Like the title of the table of contents, it is not a heading, but sets `{chapter}`. When `language` is not set, the directive is an error (`E-I18N-LANG`).
- Each entry is one block in style `toc_2`: the text, then `, ` and the page number for each page. Each page number is a link to the place of the term. A line can break after a comma, so a page number can start a line. `underline: true` in `toc_2` underlines the whole entry, also the commas and the page numbers.
- An entry starts at offset 0, in a fenced div at the left edge of its content. The scope offset is ignored. Lines after the first are indented by `layout.indent_step`; with `align: center` or `right` there is no hanging indent.
- There is no leader and there are no letter headings; `layout.toc` does not apply.
- The index uses the columns around it. For two columns put it in `::: {.columns n=2}` or use `{layout}`.
- Without entries, only the title is printed, with the warning `W-SRC-INDEX-EMPTY` (doc 03).

## Bibliography

Placed by `{bibliography}` (D-57), at most once per document (doc 03, Context checks). Input, citation styles and known limits: doc 07.

- `{bibliography}` prints the label `names.bibliography` (doc 10) in style `toc_title`. Like the title of the table of contents, it is not a heading: it has no number and no entry in the table of contents. It does set `{chapter}`. When `language` is not set, the directive is an error (`E-I18N-LANG`).
- The list is one block in style `bibliography`. It starts at offset 0, in a fenced div at the left edge of its content. The scope offset is ignored.
- The hanging indent and the number column of the entries come from the citation style, not from the configuration.
- Gaps, also between the entries: doc 08 INV-BE-3.
- Without citations, only the title is printed.

## Title page, abstract, keywords

Title page and abstract are fenced divs with same-named styles. The `::: {.abstract}` div is the only way to write an abstract; the front matter key `abstract` is an error (doc 03, Front matter; D-65). Keywords come from `keywords` in `pgm.yml` (doc 04, Document metadata) and go to the PDF metadata (doc 08). There is no directive that prints them; to show them, write them as text, for example in the `abstract` div.

Title page (D-54):

- A document can have any number of title pages, at any position at the top level of a content file (doc 03, Classes and keys). Only the class name `titlepage` makes a title page; a div whose style is based on `titlepage` is an ordinary box.
- `layout.titlepage.counts` is a boolean, base default `false`: whether title pages use page numbers (INV-PAGE-4, Page numbering). It holds for the whole document and is not allowed in an entry of `page_layouts`. Errors: doc 04, Config validation checklist.
- A title page starts a new page unless the current one is empty (a page with a raw Typst block is never empty, INV-PAGE-3). What follows it starts on the next page. A title page that ends the document gives no blank page after it.
- `{pagebreak}` or `{pages}` directly after a title page makes that one break, so there is no blank page between the title page and what follows. INV-PAGE-2 still holds, because the title page is not empty. Exception: when that directive is the last thing in the document, it starts an empty last page, as it does after ordinary text.
- A title page has one column and the full text width, whatever the number of columns of the active layout. The page size and margins are those of the active layout, and its columns apply again after it.
- Footnotes of a title page stand at the bottom of the same page, and `valign` places the content in the space above them. They give no blank page. Exception: when text and notes together are slightly too tall for the page, a note in a block directly after a heading can come on a page of its own (Footnotes, known limits).
- Content that is too tall for one page, together with its footnotes, continues on the next pages, all without header and footer; `valign` then has no effect:
  - Without footnotes, the box is split like any other box (doc 04, Spacing model), and on its last page the border and the background end with the content, not at the bottom of the page body. With `keep_together: true` the known limit under Page invariants (Open point) applies.
  - With footnotes, the content is drawn without the box: no border, padding or background, and `keep_together` has no effect. This is a known limit, because Typst loses lines of a box that breaks across pages and has a long note (`spike/031-footnotes-code/lost.typ`).
- An empty title page prints nothing, not even a page (doc 04, Spacing model).

A heading in a title page, or in any other div, is an ordinary heading: it is numbered, has a TOC entry, sets `{chapter}` (level 1) and clears the list history (doc 05 INV-NUM-11). `{-}`, or `numbering.heading.enabled: false`, removes only the number. A heading in a div never starts a page (INV-PAGE-8).

## Footnotes

Syntax: doc 03, Footnotes. Decision: D-59.

- A note stands at the bottom of the page: a superscript arabic number, then the text, both in style `footnote`, without hanging indent. The line above the notes is Typst's own separator, 30% wide and 0.5pt thick. Gaps: doc 08 INV-BE-3.
- One sequence of numbers runs through the whole document, in source order. Exception: a table caption is printed above the table, so its notes come before those in the table.
- A copy of a text never creates a note and never changes the numbers. The table of contents, `{lof}`, `{lot}` and `{chapter}` show the text without the note. A table header repeated on a later page shows the number of the first one, and the note is printed once.
- In a page layout with several columns, each note stands at the bottom of its own column, at column width. A note in a `.columns` div stands at the bottom of the page at full text width, or at the bottom of the page column that holds the div.
- Title pages: see Title page.
- In a paragraph or list item with a note, a single line can stand alone at the end or the start of a page. Typst's rule against such lines (widows and orphans) is switched off there, because it would move lines to the next page after their note is placed. This holds only for text drawn as a plain paragraph (doc 08, How blocks are drawn); text without notes keeps the rule.

A note stands on the page of its marker, also when the marker is near the end of the page (doc 08, How blocks are drawn). To make this possible, a heading with a note can move to the next page up to 16pt earlier than needed when text follows it.

Known limit: when no text follows such a heading on its page, it can move earlier by its whole reserve (doc 08, How blocks are drawn), and a note of several lines can continue on an extra page earlier by the same amount.

- This holds directly before `{pagebreak}`, `{pages}`, `{layout}`, `{colbreak}` or a title page, and at the end of the document.
- The reserve is the gap to the next block, also to one after the break, and three lines of `body`. In the base template it is about 67pt for a level-2 heading before `{pagebreak}` and a level-1 heading. In `spike/069-page-starts/out/results.txt` a reserve of 48pt moved the heading 48pt earlier.
- It does not hold directly before a heading that starts a page (INV-PAGE-8): there the heading has no reserve. In a fenced div or block quote it keeps the reserve also there.

Known limits, where Typst 0.15.1 can still put the note on the page before or after the marker (`spike/031-footnotes-code/out/1-library.txt`, `out/1-after-heading.txt`):

- a note in a table row, in a fenced div or in a `.columns` div;
- a note in a paragraph or list item that is drawn as a block because its style has `font.background`, `kind: box` or `keep_with_next`, or because it has `align: center` or `right` and an offset that is not 0;
- a note in any list item with `align: center` or `right`; with `keep_together` in the style `list_item` the note is on the right page;
- a note in a table caption (it can come on the page before);
- a note in the caption of a figure that is the first block of a list item, or whose caption takes half a page or more;
- a note in the caption of an image that nearly fills the page (it comes on the next page, because the image is reduced to fit together with its caption only, not with the note);
- two or more notes on one line near the page end: when only the first ones fit, a later one can stand on the next page;
- a block with a note, in any of its lines, directly after a heading or another block with `keep_with_next`;
- a heading with a note directly before a figure, a table, a code block, a `keep_together` block, another heading, or text with a note of its own (the note can come on the page before).

Known limit for very long notes: when a note does not fit on the page of its marker, and the marker is in text that is drawn as a block that can break across pages, Typst can stop with `internal error: parent group`, which `pgm` reports as `E-TYPST-COMPILE`.

- In plain Typst this happened in 48 of 360 tested combinations of text and note length (`out/1-lost-plain.txt`). It never happened with a plain paragraph.
- In an ordinary paragraph of a `pgm` document it no longer happens: 0 of 1001 tested documents, against 26 of 1001 when the paragraph is a block (`out/1-lost-library.txt`).
- It remains possible in text that is still a block, for example with a background, in a fenced div, or directly after a heading (not measured with `pgm.typ`). Shorten the note or move its marker.

## Out of scope in v1

Odd/even layouts, inner/outer margins, widows/orphans: see future work FW-03, FW-04.
