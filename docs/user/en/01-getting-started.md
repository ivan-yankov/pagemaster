# Getting started

How to install PageMaster, create your first project and get a PDF.

## Requirements

- Linux or macOS. Windows is not supported, but you can use WSL (Windows Subsystem for Linux).
- Typst, exactly version 0.15.1. One command installs it, see below.
- No fonts to install. `pgm init` puts the fonts that the built-in templates use in every new project. They have Cyrillic letters. For other fonts see [Fonts and language](06-fonts-and-language.md).

## Installation

### The program `pgm`

There are two ways:

- **From a release archive.** Its name is `pgm_<version>_<system>_<processor>.tar.gz`, where the system is `linux` or `darwin` (macOS) and the processor is `amd64` or `arm64`. Unpack it, for example with `tar -xzf`. The program `pgm` is in the directory inside.
- **From the source.** You need Go 1.22 or newer. In the main directory of the PageMaster repository, run:

<!-- snippet: sh -->
```sh
make build  # creates bin/pgm
```

In both cases, copy the file `pgm` to a directory that is in your `PATH`, for example `~/.local/bin`.

### Typst

<!-- snippet: sh -->
```sh
pgm setup typst
```

The command downloads the right version, verifies the downloaded file and saves it in `~/.pgm/bin`. It works on Linux and macOS and needs the programs `tar` and `xz`. On another system, install Typst by hand and put it in `PATH`.

### Check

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

## First article

<!-- snippet: sh -->
```sh
pgm init article my-article --lang en
cd my-article
pgm check
pgm build
```

- `pgm init` creates the directory `my-article` with a small but complete article. Without `--lang en` the document language is Bulgarian. The sample text is always in English.
- `pgm check` looks for mistakes without creating a PDF.
- `pgm build` makes the same check and then creates the PDF: `build/my-article.pdf`.

When everything is right, `pgm check` and `pgm build` print nothing.

Now open `article.md`, replace the text with your own and run `pgm build` again. The title, the author and the name of the PDF are in `pgm.yml`. The title that is printed on the first page is in the text.

## First book

<!-- snippet: sh -->
```sh
pgm init book my-book --lang en
cd my-book
pgm add chapter results
pgm build
```

A book has one file for each chapter. `pgm add` creates the file of a new chapter and adds it to the list `content` in `pgm.yml`. The PDF is `build/my-book.pdf`.

What each file is for is described in [Project structure](02-project-structure.md).

## First presentation

<!-- snippet: sh -->
```sh
pgm init presentation my-slides --title "Free Fall" --author "Anna Example" --lang en
cd my-slides
pgm build
```

The PDF is `build/my-slides.pdf`. Every page is one slide in the 16:9 shape of most screens. The title and the author are already on the title slide.

Now open `presentation.md`, type the date in the place of `YYYY-MM-DD` and replace the sample slides with your own. How to write slides is described in [Source syntax](03-source-syntax.md), in "Slides".

### Showing the slides

Open the PDF in a viewer and turn on the full screen:

| Viewer | Shortcut |
|---|---|
| Evince (GNOME Document Viewer) | F5 |
| Okular | Ctrl+Shift+P |
| Firefox | Ctrl+Alt+P; on macOS Command+Option+P |
| Adobe Acrobat Reader | Ctrl+L |
| Preview on macOS | Control+Command+F |

In Evince, Space, Right or Down shows the next slide, Left or Up the previous one, and Esc ends the presentation. Shortcuts can differ by version, so try yours before the talk.

There are no speaker notes. Keep them in a separate document.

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

All codes for the configuration are in [Configuration](05-configuration.md), and the exit codes are in [Command line](07-cli.md).
