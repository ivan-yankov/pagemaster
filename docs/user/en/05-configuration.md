# Configuration

How to configure layout, styles and numbering.

## Files

Here is a whole `layout.yml` that changes only the margins:

<!-- snippet: yaml file=layout.yml -->
```yaml
margins: { left: 30mm, right: 20mm }
```

Everything that is not written keeps its value from the template. So the files can have only what you change.

| File | What it is for |
|---|---|
| `pgm.yml` | the project: name, title, author, language, template, content files, sources, fonts |
| `layout.yml` | page, margins, columns, headers and footers, numbering, offsets, cross-references |
| `styles.yml` | the styles of text and boxes |
| `locales/bg.yml` | changed labels, see [Fonts and language](06-fonts-and-language.md) |

The values in `layout.yml` and `styles.yml` are collected from three places. Each one overrides the one before it:

1. the built-in defaults;
2. the template chosen in `pgm.yml`;
3. the files of your project.

A list, such as `levels`, is replaced as a whole. The value `null` means "not set" and keeps the value from the place before.

Lengths are written with a unit: `pt`, `mm`, `cm`, `in` or `em`. In a style, `em` is the font size of the same style, and in `layout.yml` it is the font size of the style `body`. Colours are written in quotes: `"#1f3a5f"`.

## The project: `pgm.yml`

<!-- snippet: yaml file=pgm.yml -->
```yaml
name: free-fall
title: "Free Fall"
author: ["Anna Example", "Boris Example"]
date: 2026-12-23
keywords: [mechanics, measurement]
language: en
template: article
content:
  - article.md
bibliography: refs.bib
bibliography_style: iso-690-numeric
output: { file: report.pdf }
```

| Key | Default | Meaning |
|---|---|---|
| `name` | not set | name of the project; the PDF is `build/<name>.pdf` |
| `title` | not set | title, for the headers and footers and the properties of the PDF |
| `subtitle` | not set | subtitle; it is not printed anywhere |
| `author` | not set | one author or a list of authors |
| `date` | not set | date for the headers and footers, as free text |
| `keywords` | not set | keywords, for the properties of the PDF |
| `language` | not set; `pgm init` writes `bg` | language of the document: `bg` or `en` |
| `template` | not set | template: `article`, `book`, `presentation` or your own, see [Project structure](02-project-structure.md) |
| `content` | required | the content files, in the order of the document, see [Project structure](02-project-structure.md) |
| `bibliography` | not set | `.bib` file with the sources |
| `bibliography_style` | `iso-690-numeric` | style of the citations and the bibliography |
| `output.file` | `<name>.pdf` | another name for the PDF in `build/` |
| `output.pdf_standard` | `null` | `null` for an ordinary PDF; `a-2b`, `a-2u`, `a-3b`, `a-3u` or `a-4` for an archival PDF/A |
| `text.smart_quotes` | `false` | typographic quotes, see [Fonts and language](06-fonts-and-language.md) |
| `text.edge_probe_extra` | `""` | unusual characters that overlap the neighbouring block when the spacing is 0pt, for example `"Ẩ⇶"`; `pgm` then makes room for them |
| `fonts.paths`, `fonts.ignore_system` | `[fonts]`, `false`; a new project has `[fonts]`, `true` | directories with fonts, and whether to leave out the fonts of the system, see [Fonts and language](06-fonts-and-language.md) |

`title` and `author` do not print a title on the first page. Write it in the text, as in the `article.md` of a new project.

A number in the place of a text needs quotes: `title: "2026"`. Only `date` does not need them.

### Citation style

`bibliography_style` is one of two things:

- the name of a style that is built into Typst, for example `iso-690-numeric` (the default) or `iso-690-author-date`;
- the path of a `.csl` file in the project, for example `styles/journal.csl`.

`pgm check` checks that the `.csl` file exists. An unknown style name is found only by `pgm build`. The two `iso-690` styles print some words, such as `Vol.` and `Available from`, in English also in a Bulgarian document.

The default style `iso-690-numeric` prints citations as "(1)". In a new article or presentation the numbers of the equations look the same, because their format is `({n})`. To tell them apart, choose another style: `bibliography_style: ieee` prints "[1]".

## Page, margins and columns

<!-- snippet: yaml file=layout.yml -->
```yaml
page: a5
margins: { top: 20mm, bottom: 20mm, left: 18mm, right: 18mm }
layout:
  columns: 2
```

`page` is the name of a size, or `{ width: 210mm, height: 297mm }`. The names are `a3`, `a4`, `a5`, `b5`, `letter` and `legal`. For a landscape page, write the width and the height.

The columns have the same width, and the space between them is 1.5em. Figures, tables and equations take one column. The text and every column must be at least 5em wide, otherwise you get the error `E-CFG-VALUE`. For columns in a part of the text only, use the block `.columns`, see [Source syntax](03-source-syntax.md).

### All keys and defaults

These are the keys of `layout.yml` for the page. The keys for numbers and offsets are in "Numbering" and "Offsets".

| Key | Built-in | In a new article | In a new book | In a new presentation |
|---|---|---|---|---|
| `page` | A4 | A4 | A4 | `{ width: 254mm, height: 143mm }` |
| `margins` | 25mm on all sides | the same | the same, but `left: 30mm` | `{ top: 12mm, bottom: 16mm, left: 16mm, right: 16mm }` |
| `layout.columns` | `1` | `1` | `1` | `1` |
| `layout.page_start_levels` | `[]` | `[]` | `[]` | `[1, 2]` |
| `layout.header.left` | `""` | `"{author}"` | `"{title}"` | `""` |
| `layout.header.center` | `""` | `""` | `""` | `""` |
| `layout.header.right` | `""` | `"{title}"` | `"{chapter}"` | `""` |
| `layout.header.first_page` | `none` | `none` | `none` | `none` |
| `layout.header.style` | `header` | `header` | `header` | `header` |
| `layout.footer.left` | `""` | `""` | `""` | `""` |
| `layout.footer.center` | `"{page}"` | `"{page}"` | `"{page}"` | `""` |
| `layout.footer.right` | `""` | `""` | `""` | `"{page}"` |
| `layout.footer.first_page` | `same` | `same` | `same` | `same` |
| `layout.footer.style` | `footer` | `footer` | `footer` | `footer` |
| `layout.page_numbering` | `{ format: arabic, start: 1 }` | the same | the same | the same |
| `layout.toc` | `{ depth: 3, leader: dots }` | the same | the same | the same |
| `layout.titlepage.counts` | `false` | `false` | `false` | `true` |
| `layout.page_layouts` | none | none | none | none |

### Another layout for a part of the document

<!-- snippet: yaml file=layout.yml -->
```yaml
layout:
  page_layouts:
    landscape:
      page: { width: 297mm, height: 210mm }
    two_columns: { columns: 2 }
```

In the text, write `{layout landscape}`, and to return to the usual layout, `{layout default}`. Both start a new page. You choose the names. Every layout can have `page`, `margins` and `columns`. The rest is as in the whole document.

### Headings that start a page

<!-- snippet: yaml file=layout.yml -->
```yaml
layout:
  page_start_levels: [1]
```

Now every level-1 heading starts a new page, and you do not need `{pagebreak}` before each one. The list can have the levels from 1 to 6, each at most once. Without it no heading starts a page. It works in every type of document, for headings with and without a number, and also after `{appendix}`.

- There is no empty page when the current page is still empty, for example after `{pagebreak}` or a title page.
- Two such headings in a row give a page with only the first one.
- A heading in a list, a quotation or a block, and a heading on a page with several columns, stays where it is, without a message.
- The titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` start no page.

## Headers and footers

The header and the footer are described once, in `layout.yml`. In the text you do not write them, but the text changes what they print: the headings change `{chapter}`, and the directive `{pages}` changes `{page}` and `{pages}`.

<!-- snippet: yaml file=layout.yml -->
```yaml
layout:
  header:
    left: "{title}"
    right: "{chapter}"
    first_page: none
  footer:
    center: "{page} / {pages}"
```

Each of them has three texts: `left`, `center` and `right`. An empty text `""` prints nothing.

| In these texts you write | It prints |
|---|---|
| `{page}` | the number of the page |
| `{pages}` | the number of the last page with the same page numbering |
| `{title}`, `{author}`, `{date}` | the value from `pgm.yml` |
| `{chapter}` | the first level-1 heading on the page, without its number; if there is none, the last one before it; nothing before the first one. The titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` count too |

- `first_page: none` leaves out the header or the footer on the first page of the document, and `same` prints it there too. This is not the first page of each chapter.
- The styles `header` and `footer` set the font. With the key `style` you can choose another style, but not a box.
- The header stands in the top margin and the footer in the bottom margin. Long texts continue on a new line in their part of the width. If they do not fit, make the margin larger.

### Page numbers from the text

This text changes from roman to arabic page numbers:

<!-- snippet: markdown -->
```md
{pages format=roman start=1}

# Preface {-}

This page has the number I.

{pages format=arabic start=1}

# Introduction

This page has the number 1.

{pagebreak}

This page has the number 2.
```

With the `layout.yml` above and the title "Free Fall" in `pgm.yml`, the pages have:

| Page of the PDF | Header | Footer |
|---|---|---|
| first | nothing, because of `first_page: none` | I / I |
| second | Free Fall on the left, Introduction on the right | 1 / 2 |
| third | Free Fall on the left, Introduction on the right | 2 / 2 |

The numbering before the first `{pages}` is set by `page_numbering: { format: arabic, start: 1 }` in the part `layout`.

### Title page

The title page is a block `.titlepage` in the text, see [Source syntax](03-source-syntax.md). It never has a header or a footer. Its style is `titlepage`:

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  titlepage:
    font: { size: 16pt }
    align: center
    valign: top
```

`valign` places the text on the page: `top`, `center` (the default) or `bottom`.

The title page is not counted: the page after it has the number 1. With `titlepage: { counts: true }` in the part `layout` of `layout.yml`, that page has the number 2. A new presentation has this setting, so the slide numbers match the pages in the PDF viewer.

### Table of contents

`toc: { depth: 2, leader: none }` in the part `layout` shows two levels of headings and removes the dots before the page number. `depth` is from 1 to 3. `leader` also holds for `{lof}` and `{lot}`. The styles are `toc_title`, `toc_1`, `toc_2` and `toc_3`.

## Styles

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  body:
    font: { family: "Noto Serif", size: 12pt }
    align: left
  h1:
    font: { size: 18pt, color: "#1f3a5f" }
  note:
    kind: box
    based_on: body
    font: { size: 10pt, background: "#eef3f9" }
    border: { width: 0.5pt }
    padding: 6pt
    valign: top
    spacing: { before_other: 8pt, after_other: 12pt }
```

`body` and `h1` are built-in styles, which are changed here. `note` is new. Use it as a block: `::: {.note}`.

### Inheritance

A style takes from the style in `based_on` every property that it does not set itself. In the example, `note` has the font of `body`, but with the size 10pt. So a new font in `body` changes the whole document, except program code, which has a font of its own.

Every new style must have `based_on`. Only `body` has none.

### Properties

| Property | Meaning |
|---|---|
| `font` | `family` (font), `size`, `color`, `background` |
| `bold`, `italic`, `underline` | `true` or `false` |
| `align` | `left`, `center`, `right` or `justify` |
| `spacing` | spacing, see the next section |
| `line_gap` | clear space between the lines of a paragraph |
| `tab_size` | first-line indent, when the paragraph starts with a tab |
| `keep_with_next` | `true`: stays on one page with the next block |
| `keep_together` | `true`: is not split between two pages. The block must fit on one page, otherwise its end is lost |
| `kind` | `paragraph` or `box` |
| `border`, `padding` | only for a box: the border and the distance to the text |
| `valign` | for a box and a table cell: `top`, `center` or `bottom` |

A new box must have `border`, `padding` and `valign`, its own or inherited from another box, for example with `based_on: code`.

### Built-in styles

The last column has the most important values in a new article and a new book. What is not listed comes from `body`. The values of a presentation are below the table.

| Style | What it is for | Default |
|---|---|---|
| `body` | paragraphs | Noto Serif 11pt, black, `align: justify`, `line_gap: 0.17em`, `tab_size: 1.5em`, 6pt after |
| `h1`, `h2`, `h3` | headings | bold; 14pt, 12pt, 11pt in an article; 20pt, 14pt, 12pt in a book |
| `h4`, `h5`, `h6` | headings | 11pt; `h5` and `h6` are italic, `h6` is not bold |
| `list_item` | items of a list | 2pt between the items |
| `figure`, `table`, `equation` | figures, tables, display formulas | centred |
| `code` | program code | a box: DejaVu Sans Mono 9pt, border 0.5pt, padding 2pt |
| `caption` | captions below figures and above tables | 10pt, centred |
| `table_header`, `table_cell` | header row and cells of a table | 10pt; the header is bold |
| `quote` | quotation with `>` | italic |
| `footnote` | footnotes | 9pt |
| `header`, `footer` | header and footer | 9pt |
| `toc_title` | titles of the table of contents, the lists, the index and the bibliography | like `h1` |
| `toc_1`, `toc_2`, `toc_3` | levels of the table of contents; `toc_2` also for the lists and the index | `toc_1` is bold |
| `bibliography` | bibliography | 10pt |
| `titlepage` | title page | a box without a border, 14pt, centred, `valign: center` |
| `abstract` | abstract | 10pt |

A new presentation has larger type, for a slide that is read from a distance: `body` is Noto Sans 28pt with `align: left`, `h1` 48pt, `h2` 40pt, `h3` 32pt, `code` Noto Sans Mono 20pt, `table_cell` 24pt, `caption` 20pt, `footnote` 16pt, and the slide number 14pt.

A new project also has the styles `doctitle` and `docauthor` in `styles.yml`, for the title and the author that you write in the text.

## Spacing between paragraphs

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  body:
    spacing: { after_same: 6pt, after_other: 4pt }
  h1:
    spacing: { before_other: 18pt }
```

The spacing between two neighbouring blocks is the sum of "after" of the first one and "before" of the second one. Here a paragraph and a level-1 heading after it have 4pt + 18pt = 22pt between them.

Every style has four values:

| Value | When it is used |
|---|---|
| `before_same` | before the block, when the previous one has the same style |
| `before_other` | before the block, when the previous one has another style |
| `after_same` | after the block, when the next one has the same style |
| `after_other` | after the block, when the next one has another style |

Two styles are the same when their names are the same.

- There is one rule for all blocks: text, figures, tables, equations and boxes. Nothing is added to the sum.
- At the start of a page and a column there is no spacing.
- `line_gap` is a different thing: the clear space between the lines inside one paragraph. It is never added to the spacing between blocks.

Negative values are not allowed, neither for the spacing nor for `line_gap`:

<!-- snippet: yaml file=styles.yml error=E-CFG-NEGATIVE -->
```yaml
styles:
  body:
    spacing: { after_same: -2pt }
```

<!-- snippet: output -->
```text
styles.yml:3:28: error E-CFG-NEGATIVE: style "body": spacing.after_same must not be negative (found -2pt) (hint: use 0 or a positive length, e.g. 0pt)
```

## Numbering

<!-- snippet: yaml file=layout.yml -->
```yaml
numbering:
  heading:
    levels: ["{h1:roman}.", "{h1:roman}.{h2}.", "{h1:roman}.{h2}.{h3}."]
  appendix: { pattern: "{n:alpha_upper}" }
  equation: { pattern: "({h1}.{n})", reset_on: h1 }
  figure: { pattern: "{h1}.{n}", reset_on: h1, caption_sep: " – " }
  list:
    ordered: ["{n}.", "{n:alpha})"]
    bullets: ["●", "–"]
refs:
  heading: "§ {number}"
```

The numbers in a new project are `1.`, `1.1.` and `1.1.1.` for headings (a presentation has none), and `A`, `B` for appendices. Figures, tables and schemes have the numbers 1, 2, 3 in an article and a presentation and 1.1, 1.2 in a book, and the numbers of equations are in parentheses. Nested lists have `1.`, `a)`, `i)` and the bullets `●`, `○`, `–`, in a presentation `•`, `–`. `caption_sep` is `". "`.

With the settings in the example the headings are "I." and "I.1.", and the first figure in the first chapter is "Figure 1.1 – Caption".

### Number formats

In a format, `{h1}` to `{h6}` are the numbers of the headings, and `{n}` is the number of the element itself. All other characters are printed as written: `({n})` gives "(3)".

After a colon you can write the kind of number:

| Kind | Example |
|---|---|
| `{n}` or `{n:arabic}` | 1, 2, 3 |
| `{n:roman}` | I, II, III |
| `{n:roman_lower}` | i, ii, iii |
| `{n:alpha}` | a, b, c |
| `{n:alpha_upper}` | A, B, C |

The letters are Latin.

- `levels` has one format for each level of headings, at most six. A heading of a level without a format must have `{-}`.
- `ordered` and `bullets` have one entry for each level of nested lists. In `ordered` you can use only `{n}`.
- `caption_sep` is the text between the number and the caption.

### Headings without numbers

<!-- snippet: yaml file=layout.yml -->
```yaml
numbering:
  heading: { enabled: false }
  equation: { pattern: "({n})", reset_on: never }
  figure: { pattern: "{n}", reset_on: never }
  table: { pattern: "{n}", reset_on: never }
  scheme: { pattern: "{n}", reset_on: never }
```

`enabled: false` removes the numbers of all headings in every type of document, as if each one had `{-}`. The default is `true`, but a new presentation has `false`.

- The headings stay in the table of contents, without a number. A cross-reference to one is the error `E-REF-UNNUMBERED`.
- Headings after `{appendix}` keep their numbers.
- Formats with `{h1}` then print 0, for example "Figure 0.1", without a message. So in a book also write the other four lines of the example.

### Reset

With `reset_on: h1` the numbers of equations, figures, tables or schemes start again in every chapter. With `reset_on: never` they run through the whole document. A new article and a new presentation use `never`, and a new book uses `h1`. The key for schemes is `scheme`.

### Appendices

After the directive `{appendix}`, the level-1 headings use the format in `appendix`. It must have `{n}`. In the places with `{h1}`, the number of the appendix is printed, for example "Figure A.1".

### Cross-references

`refs` sets the look of the cross-references. The keys are `heading`, `appendix`, `equation`, `figure`, `table` and `scheme`. `{name}` is the word, for example "Figure", and `{number}` is the number, which is required. The default format is `"{name} {number}"`, and for equations only `"{number}"`.

## Offsets

<!-- snippet: yaml file=layout.yml -->
```yaml
layout:
  indent_step: 2em
  scope_indent: false
numbering:
  heading: { min_width: 3em }
  list: { marker_min_width: 2em }
```

- `indent_step` (default `1.2em`) is the offset for each further level. A level-2 heading starts 2em further in than a level-1 heading. The same holds for nested lists.
- `scope_indent: true` (the default) puts the text below a heading at the offset of the heading. With `false` the paragraphs start at the left margin.
- `min_width` in `heading` (default `0pt`) is the smallest space for the number. If it is large enough, the titles of one level start on one line.
- `marker_min_width` (default `1.5em`) is the smallest space for the number or the bullet in a list. When a number is wider, the whole list moves.
- `gap`, in `heading` and in `list`, is the space between the number or the bullet and the text. The default is `0.5em`.

A new presentation has a smaller `indent_step` and `marker_min_width`, both `0.8em`, and `gap: 0.35em` for lists.

With `scope_indent: true` the result looks like this:

- "1. Heading" and the text below it start at the left margin;
- "1.1. Subheading" and the text below it start one `indent_step` further in.

List items and headings have a hanging indent: the next lines start below the text, not below the number. This does not depend on the spaces in the source text.

## Common errors

<!-- snippet: yaml file=pgm.yml error=E-CFG-UNKNOWN-KEY -->
```yaml
titel: "Free Fall"
```

<!-- snippet: output -->
```text
pgm.yml:1:1: error E-CFG-UNKNOWN-KEY: unknown key "titel" at top level (hint: did you mean "title"?)
```

| Code | What it means |
|---|---|
| `E-CFG-UNKNOWN-KEY` | there is no such key |
| `E-CFG-DUPLICATE-KEY` | the key is written twice in one place |
| `E-CFG-TYPE` | the value is of another type, for example a number instead of a text |
| `E-CFG-VALUE` | the value is not allowed for this key |
| `E-CFG-UNIT` | the unit of a length is missing or wrong; `font.size` cannot be in `em` |
| `E-CFG-COLOR` | a wrong colour, or a colour without quotes |
| `E-CFG-NEGATIVE` | a negative length |
| `E-CFG-PATTERN` | a mistake in the format of a number, a cross-reference, a header or a footer |
| `E-CFG-PARENT` | `based_on` is missing, or the style in it does not exist |
| `E-CFG-BOX` | a border or `padding` in a style that is not a box, or an incomplete box |
| `E-CFG-VALIGN` | `valign` in a style that is neither a box nor a table cell |
| `E-CFG-SYNTAX` | the file is not valid YAML |
| `E-CFG-READ` | the file cannot be read |
| `E-PRJ-FILE-NAME` | the file has a wrong name, for example `layout.yaml` instead of `layout.yml`, and is not read |
| `E-PRJ-NO-CONTENT` | `content` in `pgm.yml` is missing or empty |
| `E-PRJ-ENCODING` | a content file, the `.bib` file or the `.csl` file is not saved as UTF-8 |
| `W-PRJ-EMPTY-CONTENT` | warning: a content file is empty |
