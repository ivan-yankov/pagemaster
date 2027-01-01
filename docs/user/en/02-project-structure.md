# Project structure

The files of a project, and how several files make one document.

## An article

`pgm init article my-article` creates:

<!-- snippet: tree -->
```text
my-article/
  .gitignore
  article.md      # the text
  figures/        # the images
    fall.svg
  fonts/          # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  layout.yml
  pgm.yml
  refs.bib
  styles.yml
```

## A book

`pgm init book my-book` creates:

<!-- snippet: tree project=book -->
```text
my-book/
  .gitignore
  appendices/             # the appendices
    a-supplement.md
  chapters/               # the chapters, one file for each
    01-introduction.md
    02-methods.md
  figures/                # the images
  fonts/                  # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  front/                  # the pages before the first chapter
    preface.md
    titlepage.md
  layout.yml
  locales/                # changed labels, for example "Figure"
  pgm.yml
  refs.bib
  styles.yml
  templates/              # your own templates
```

`pgm add chapter <name>` and `pgm add appendix <name>` add more files, see [Command line](07-cli.md).

## A presentation

`pgm init presentation my-presentation` creates:

<!-- snippet: tree project=presentation -->
```text
my-presentation/
  .gitignore
  figures/           # the images
    fall.svg
  fonts/             # fonts for this project only
    DejaVuSansMono/
      DejaVuSansMono-Bold.ttf
      DejaVuSansMono-BoldOblique.ttf
      DejaVuSansMono-Oblique.ttf
      DejaVuSansMono.ttf
      LICENSE
    NotoSans/
      NotoSans-Bold.ttf
      NotoSans-BoldItalic.ttf
      NotoSans-Italic.ttf
      NotoSans-Regular.ttf
      OFL.txt
    NotoSansMono/
      NotoSansMono-Bold.ttf
      NotoSansMono-Regular.ttf
      OFL.txt
    NotoSerif/
      NotoSerif-Bold.ttf
      NotoSerif-BoldItalic.ttf
      NotoSerif-Italic.ttf
      NotoSerif-Regular.ttf
      OFL.txt
  layout.yml
  pgm.yml
  presentation.md    # the slides
  styles.yml
```

There is no file with sources. To cite, add one, see "The bibliography file" below.

## Files and directories

| Name | What it is for |
|---|---|
| `pgm.yml` | the project: title, author, language, list of the content files. The only required file besides the text |
| `layout.yml` | page, headers and footers, numbering, see [Configuration](05-configuration.md) |
| `styles.yml` | fonts, sizes, spacing, see [Configuration](05-configuration.md) |
| the `.md` files | the text, see [Source syntax](03-source-syntax.md) |
| `refs.bib` | the sources that you cite, see below |
| `figures/` | the images. The name is only a habit: the path is in the text |
| `fonts/` | font files for this project, each font with its licence. A new project has the fonts of the built-in templates; you can add others, see [Fonts and language](06-fonts-and-language.md) |
| `locales/` | changed labels, see [Fonts and language](06-fonts-and-language.md) |
| `templates/` | your own templates, see below |
| `.gitignore` | tells Git to leave out `build/` |
| `build/` | appears with the first build and has the PDF. Keep nothing in it: `pgm` overwrites and deletes files there |

Only the names `pgm.yml`, `layout.yml`, `styles.yml`, `locales/`, `templates/` and `build/` are fixed. Every project can have `locales/` and `templates/`.

## Content files

### The name `*.pgm.md`

We recommend names that end in `.pgm.md`, for example `article.pgm.md` or `chapters/01-introduction.pgm.md`. Editors still see a Markdown file and colour it, and the name says that the text has more than ordinary Markdown.

`pgm init` and `pgm add` create files that end only in `.md`. To follow the recommendation, rename the file and change its name in `content`. `pgm` accepts both names, and `pgm add` counts both when it chooses the next number.

### The list `content`

The document has the files in `content` of `pgm.yml`, in this order. The names of the files and their numbers do not matter, and a file that is not in the list is not in the document.

<!-- snippet: yaml file=pgm.yml project=book -->
```yaml
content:
  - front/titlepage.md
  - front/preface.md
  - chapters/01-introduction.md
  - chapters/02-methods.md
  - appendices/a-supplement.md
```

The paths start from the directory of `pgm.yml`.

### One document from several files

| What | How it works across files |
|---|---|
| numbers | headings, figures, tables, equations and footnotes continue from file to file |
| labels | valid in the whole document. `{@sec:methods}` finds a heading in any file, also in a later one. So every label is unique in the whole document |
| footnotes | their names are valid only in their own file, so every chapter can have `[^1]` |
| images | the path starts from the directory of the content file: in `chapters/` it is `../figures/plan.svg`. The image must be in the project directory |
| new page | a new file does not start a new page. Write `{pagebreak}` at the start of the chapter, or set `page_start_levels`, see [Configuration](05-configuration.md) |
| directives | `{pages}`, `{layout}` and `{appendix}` stay in force in the next files |
| `{appendix}`, `{bibliography}` | at most once in the whole document |
| open elements | a paragraph, a table with its caption, and a block with `:::` end in the file in which they start |
| lists | a list at the end of a file and a list of the same kind at the start of the next one are one list. Put a paragraph or a heading between them if you want two |

### Front matter

The YAML block between two lines `---`, which other programs read at the start of a Markdown file, is allowed only in the first content file, and it must have no keys. `title`, `author`, `date` and `keywords` are in `pgm.yml`:

<!-- snippet: markdown error=E-SRC-FRONTMATTER-KEY -->
```md
---
title: Free Fall
---

# Introduction
```

<!-- snippet: output -->
```text
article.md:2:1: error E-SRC-FRONTMATTER-KEY: front matter key "title" is not allowed (hint: remove it here and set it in pgm.yml)
```

## The bibliography file

The sources are in one file in BibTeX format. Its name is in the key `bibliography` of `pgm.yml`. A new presentation has neither the file nor the name: create for example `refs.bib` and write `bibliography: refs.bib`.

<!-- snippet: bibtex -->
```bibtex
@book{petrov2020,
  author    = {Petrov, Ivan},
  title     = {Introduction to Mechanics},
  publisher = {Sample Press},
  address   = {Sofia},
  year      = {2020},
}

@article{ivanova2022,
  author  = {Ivanova, Maria},
  title   = {Measuring Small Lengths},
  journal = {Sample Journal},
  volume  = {12},
  pages   = {34--41},
  year    = {2022},
}
```

The first word of an entry, here `petrov2020`, is the key for the citation in the text: `[@petrov2020]`. A source that is not cited gives the warning `W-CITE-UNUSED` and is not printed.

## Templates

A template is a ready set of `layout.yml` and `styles.yml`. `article`, `book` and `presentation` are built in.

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

### New projects from your own template

Add to the template a directory `scaffold/` with the files of the new project. One of them must be `pgm.yml`. Then, in the directory that contains `templates/`, write `pgm init report my-report`.

In the `.yml` and `.md` files of `scaffold/`, `pgm init` replaces `{{name}}`, `{{title}}`, `{{author}}`, `{{language}}` and `{{template}}` with the values of the new project. In YAML write them without quotes: `title: {{title}}`.

`pgm init` also puts the fonts of the built-in templates in `fonts/` of the new project: Noto Serif, Noto Sans, Noto Sans Mono and DejaVu Sans Mono. Other fonts go in `scaffold/fonts/`. If a file there has the same path as one of the files that `pgm init` adds, the new project gets yours.

We recommend the line `fonts: { paths: [fonts], ignore_system: true }` in `scaffold/pgm.yml`. Then new projects do not use the fonts of the system and look the same on every computer. `pgm init` does not add this line to your template. With it, all other fonts of the template must be in `scaffold/fonts/`.

You can also use only the look of your template: `pgm init article my-article --template report`. Then `pgm.yml` comes from the built-in article and always has `ignore_system: true`, and `scaffold/` of `report` is not used. If the template uses fonts other than these four, copy them into `fonts/` of the new project, see [Fonts and language](06-fonts-and-language.md).

`layout.yml` and `styles.yml` do not belong in `scaffold/`, and a `pgm.yml` directly in `templates/report/` is an error.
