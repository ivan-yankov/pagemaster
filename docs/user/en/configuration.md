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
| `locales/bg.yml` | changed labels, see [Fonts and language](fonts-and-language.md) |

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

| Key | Meaning |
|---|---|
| `name` | name of the project; the PDF is `build/<name>.pdf` |
| `title` | title, for the headers and footers and the properties of the PDF |
| `subtitle` | subtitle; it is not printed anywhere yet |
| `author` | one author or a list of authors |
| `date` | date for the headers and footers, as free text |
| `keywords` | keywords, for the properties of the PDF |
| `language` | language of the document: `bg` or `en` |
| `template` | template: `article`, `book` or your own |
| `content` | the content files, in the order of the document |
| `bibliography` | `.bib` file with the sources |
| `bibliography_style` | style of the citations and the bibliography |
| `output` | `file`: another name for the PDF; `pdf_standard`: `null` (the default) for an ordinary PDF, or `a-2b`, `a-2u`, `a-3b`, `a-3u` or `a-4` for an archival PDF/A |
| `text` | `smart_quotes`: typographic quotes, see [Fonts and language](fonts-and-language.md); `edge_probe_extra`: a text with unusual characters, for example `"Ẩ⇶"`, that overlap the neighbouring block when the spacing is 0pt; `pgm` then makes room for them; `""` (the default) adds none |
| `fonts` | directories with fonts, see [Fonts and language](fonts-and-language.md) |

`title` and `author` do not print a title on the first page. Write it in the text, as in the `article.md` of a new project.

A number in the place of a text needs quotes: `title: "2026"`. Only `date` does not need them.

### Citation style

`bibliography_style` is one of two things:

- the name of a style that is built into Typst, for example `iso-690-numeric` (the default) or `iso-690-author-date`;
- the path of a `.csl` file in the project, for example `styles/journal.csl`.

`pgm check` checks that the `.csl` file exists. An unknown style name is found only by `pgm build`. The two `iso-690` styles print some words, such as `Vol.` and `Available from`, in English also in a Bulgarian document.

The default style `iso-690-numeric` prints citations as "(1)". In a new article the numbers of the equations look the same, because their format is `({n})`. To tell them apart, choose another style: `bibliography_style: ieee` prints "[1]".

## Page and headers/footers

<!-- snippet: yaml file=layout.yml -->
```yaml
page: a5
margins: { top: 20mm, bottom: 20mm, left: 18mm, right: 18mm }
layout:
  header:
    left: "{title}"
    right: "{chapter}"
    first_page: none
  footer:
    center: "{page} / {pages}"
```

`page` is the name of a size, or `{ width: 210mm, height: 297mm }`. The names are `a3`, `a4`, `a5`, `b5`, `letter` and `legal`.

`header` and `footer` each have three texts: `left`, `center` and `right`. An empty text `""` prints nothing.

| You write in the text | It prints |
|---|---|
| `{page}` | the number of the page |
| `{pages}` | the number of the last page with the same page numbering |
| `{title}`, `{author}`, `{date}` | the value from `pgm.yml` |
| `{chapter}` | the first level-1 heading on the page, else the last one before it; nothing before the first one. The titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` count too |

With `first_page: none` the header or footer is missing on the first page, and with `same` it is there too. The styles `header` and `footer` set the font. With the key `style` you can choose another style, but not a box.

### Roman and arabic page numbers

The page numbering is changed in the text, with the directive `{pages}`:

<!-- snippet: markdown -->
```md
{pages format=roman start=1}

# Preface {-}

This page has the number I.

{pages format=arabic start=1}

# Introduction

This page has the number 1.
```

The numbering before the first `{pages}` is set by `page_numbering: { format: arabic, start: 1 }` in the part `layout`. A title page is not counted, unless you set `titlepage: { counts: true }`.

### Another layout for a part of the document

<!-- snippet: yaml file=layout.yml -->
```yaml
layout:
  page_layouts:
    landscape:
      page: { width: 297mm, height: 210mm }
    two_columns: { columns: 2 }
```

In the text, write `{layout landscape}`, and to return to the usual layout, `{layout default}`. Every layout can have `page`, `margins` and `columns`. The rest is as in the whole document. For columns in the whole document, write `columns: 2` directly in the part `layout`.

### Table of contents

`toc: { depth: 2, leader: none }` in the part `layout` shows two levels of headings and removes the dots before the page number. `depth` is from 1 to 3.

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

| Style | What it is for |
|---|---|
| `body` | paragraphs |
| `h1` to `h6` | headings |
| `list_item` | items of a list |
| `figure`, `table`, `equation`, `code` | figures, tables, display formulas, program code |
| `caption` | captions below figures and above tables |
| `table_header`, `table_cell` | header row and cells of a table |
| `quote` | quotation with `>` |
| `footnote` | footnotes |
| `header`, `footer` | header and footer |
| `toc_title`, `toc_1`, `toc_2`, `toc_3` | title and levels of the table of contents |
| `bibliography` | bibliography |
| `titlepage`, `abstract` | title page and abstract |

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

With these settings the headings are "I." and "I.1.", and the first figure in the first chapter is "Figure 1.1 – Caption".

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

### Reset

With `reset_on: h1` the numbers of equations, figures, tables or schemes start again in every chapter. With `reset_on: never` they run through the whole document. A new article uses `never`, and a new book uses `h1`. The key for schemes is `scheme`.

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

- `indent_step` is the offset for each further level. A level-2 heading starts 2em further in than a level-1 heading. The same holds for nested lists.
- `scope_indent: true` (the default) puts the text below a heading at the offset of the heading. With `false` the paragraphs start at the left margin.
- `min_width` in `heading` is the smallest space for the number. If it is large enough, the titles of one level start on one line.
- `marker_min_width` is the smallest space for the number or the bullet in a list. When a number is wider, the whole list moves.
- `gap`, in `heading` and in `list`, is the space between the number or the bullet and the text. The default is `0.5em`.

With `scope_indent: true` the result looks like this:

- "1. Heading" and the text below it start at the left margin;
- "1.1. Subheading" and the text below it start one `indent_step` further in.

List items and headings have a hanging indent: the next lines start below the text, not below the number. This does not depend on the spaces in the source text.

## Templates

A template is a ready set of `layout.yml` and `styles.yml`. `article` and `book` are built in.

<!-- snippet: sh -->
```sh
pgm init article my-article --template book
```

This is an article with the look of a book. `pgm init` copies the `layout.yml` and `styles.yml` of the template into the project. Change the copies directly.

If you later change `template` in `pgm.yml`, the copied files still win. To see the new template, delete from them the keys that must come from it.

### Your own template

1. Create the directory `templates/report/` in the project.
2. Put `layout.yml` and `styles.yml` in it. One of the two files is enough.
3. Write `template: report` in `pgm.yml`.

Your own template with the name of a built-in one replaces it.

To create new projects from the template, add to it a directory `scaffold/` with the files of the new project. One of them must be `pgm.yml`. Then, in the directory that contains `templates/`, write `pgm init report my-report`. A `pgm.yml` directly in `templates/report/` is an error.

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
