# Getting started

How to install PageMaster, create your first project and get a PDF.

## What PageMaster is

You write the text in Markdown:

<!-- snippet: markdown -->
```md
# Introduction {#sec:intro}

Force, mass and acceleration are related by **Newton's second law**:

$$ F = m a $$ {#eq:newton}

From equation {@eq:newton} it follows that $a = F/m$.
```

The command `pgm build` turns this text into a PDF. The heading and the equation get numbers, and the cross-reference in the last sentence shows the number of the equation.

The look of the document (page, fonts, spacing, numbering) is described separately, in a few YAML files. The pages are laid out by the program Typst, which `pgm` runs for you.

## Requirements

- Linux or macOS. Windows is supported only as far as possible.
- Typst, exactly version 0.15.1. One command installs it, see the next section.
- A font with Cyrillic letters for Bulgarian text. New projects use Noto Serif. If your computer does not have it, see [Fonts and language](fonts-and-language.md).
- Go 1.22 or newer, to build the program `pgm` itself.

When `pgm` is installed, check your environment like this:

<!-- snippet: sh -->
```sh
pgm doctor
```

<!-- snippet: output -->
```text
pgm: ...
platform: ...
pgm home: ...
typst: 0.15.1 (...)
font dirs: no project in this directory
```

If the line `typst:` says `not usable`, Typst is missing or has another version. The error message tells you what to do.

## Installation

There are no ready-made packages yet: you build `pgm` from the PageMaster repository. In its main directory, run:

<!-- snippet: sh -->
```sh
make build  # creates bin/pgm
```

Copy the file `bin/pgm` to a directory that is in your `PATH`, for example `~/.local/bin`. Then install Typst:

<!-- snippet: sh -->
```sh
pgm setup typst
```

The command downloads the right version, verifies the downloaded file and saves it in `~/.pgm/bin`. It works on Linux and macOS and needs the programs `tar` and `xz`. On another system, install Typst by hand and put it in `PATH`.

Finally, check the versions:

<!-- snippet: sh -->
```sh
pgm version
```

<!-- snippet: output -->
```text
pgm ...
typst 0.15.1 (pinned)
```

## First project

<!-- snippet: sh -->
```sh
pgm init article my-article
```

<!-- snippet: output -->
```text
create .gitignore
create article.md
create figures/fall.svg
create fonts/.gitkeep
create layout.yml
create pgm.yml
create refs.bib
create styles.yml
```

The command creates the directory `my-article` with a small but complete article. The sample text is in English. Replace it with your own.

| File | What it is for |
|---|---|
| `article.md` | the text of the article |
| `pgm.yml` | the project: title, author, language, list of the content files |
| `layout.yml` | page, headers and footers, numbering |
| `styles.yml` | fonts, sizes, spacing |
| `refs.bib` | the sources that you cite |
| `.gitignore` | instructions for Git, if you use it |

The language of a new project is Bulgarian. For an English document, add `--lang en`. For a book, write `pgm init book my-book`.

## Project structure

An article:

<!-- snippet: tree -->
```text
my-article/
  .gitignore
  article.md      # the text
  figures/        # the images
    fall.svg
  fonts/          # fonts for this project only
  layout.yml
  pgm.yml
  refs.bib
  styles.yml
```

A book:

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

The directory `build/` appears with the first build. Keep nothing in it: `pgm` overwrites and deletes files there.

The order of the chapters does not depend on the file names, but on the list `content` in `pgm.yml`.

## First build

<!-- snippet: sh -->
```sh
pgm init article my-article
cd my-article
pgm check
pgm build
```

`pgm check` looks for mistakes without creating a PDF. `pgm build` makes the same check and then creates `build/my-article.pdf`. When everything is right, both commands print nothing.

The name of the PDF file comes from the key `name` in `pgm.yml`.

## When something goes wrong

All messages have the same form: `file:line:column`, the code of the error, an explanation, and advice after `hint`. Here are the three most common errors.

### A cross-reference to a label that does not exist

<!-- snippet: markdown error=E-REF-UNKNOWN -->
```md
$$ E = m c^2 $$ {#eq:energy}

{@eq:enrgy} is the most famous equation in physics.
```

<!-- snippet: output -->
```text
article.md:3:1: error E-REF-UNKNOWN: unknown label "eq:enrgy" (hint: did you mean "eq:energy"?)
```

The error is in the file `article.md`, at line 3, column 1. The hint shows the right label.

### A missing image

<!-- snippet: markdown error=E-PRJ-MISSING-FILE -->
```md
![Distance of a free fall](figures/fal.svg){#fig:fall}
```

<!-- snippet: output -->
```text
article.md:1:1: error E-PRJ-MISSING-FILE: image "figures/fal.svg" does not exist (hint: create the image or fix the path, which is relative to the content file)
```

The path of an image starts from the directory of the content file, not from the project directory.

### A wrong key in a YAML file

<!-- snippet: yaml file=layout.yml error=E-CFG-UNKNOWN-KEY -->
```yaml
margin: { left: 30mm }
```

<!-- snippet: output -->
```text
layout.yml:1:1: error E-CFG-UNKNOWN-KEY: unknown key "margin" at top level (hint: did you mean "margins"?)
```

All codes for the configuration are in [Configuration](configuration.md), and the exit codes are in [Command line](cli.md).
