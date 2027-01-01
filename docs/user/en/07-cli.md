# Command line

All `pgm` commands.

## Overview

<!-- snippet: sh -->
```sh
pgm help
```

<!-- snippet: output -->
```text
Usage: pgm <command> [arguments]

Commands:
  init         create a new document project: an article, a book, a presentation or a local template
  add          add a chapter or an appendix to the project in the current directory
  build        check the project and compile it to a PDF in build/
  check        validate the configuration, locale, labels, references, citations and image files; no Typst needed
  fonts        list the fonts visible to the build and report missing families
  doctor       report the Typst version, the font directories and the platform
  setup typst  install the pinned Typst version
  version      print the pgm version and the pinned Typst version
  help         print this list, or the help of one command

Run "pgm help <command>" or "pgm <command> --help" for the help of one command.
```

The help of one command shows its flags, its exit codes and an example: `pgm help build` or `pgm build --help`. The short flag is `-h`.

- `[dir]` is the directory of the project. Without it the command works in the current directory.
- Flags come before the directory: `pgm check --strict my-article`. For `pgm init` it is the other way round: first the type and the directory, then the flags.
- A flag without a value is off unless you write it.

`pgm` looks for Typst in `~/.pgm/bin` and then in `PATH`. The environment variable `PGM_HOME` sets another directory instead of `~/.pgm`.

## `pgm init`

`pgm init <type> [dir] [flags]` creates a new project. The type is `article`, `book`, `presentation` or the name of your own template in a directory `templates/`. Without `[dir]` the flag `--name` is required, and the directory gets this name.

<!-- snippet: sh -->
```sh
pgm init article my-article --title "Free Fall" --author "Anna Example" --lang en
```

| Flag | Default | Meaning |
|---|---|---|
| `--name <name>` | the name of the directory | name of the project and of the PDF |
| `--title <text>` | the name of the project | title |
| `--author <text>` | not set | author |
| `--lang <language>` | `bg` | language of the document: `bg` or `en` |
| `--template <name>` | the same as the type | template for `layout.yml` and `styles.yml` |
| `--force` | off | allows a directory that is not empty; the existing files are kept |
| `--overwrite` | off | only together with `--force`: replaces the existing files that the template also has |
| `--dry-run` | off | only shows what would be created |

Exit codes: 0, 1, 2, 4.

### Why it does not overwrite

So that you do not lose your work, `pgm init` refuses a directory that already has files:

<!-- snippet: sh exit=1 -->
```sh
pgm init article my-article
pgm init article my-article
```

<!-- snippet: output -->
```text
my-article: error E-INIT-DIR: the directory is not empty (hint: choose another directory, or use --force to add the missing files and keep the existing ones)
```

With `--force` only the missing files are added. The lines with `keep` show the files that are kept:

<!-- snippet: sh project=article -->
```sh
pgm init article . --force
```

<!-- snippet: output -->
```text
keep .gitignore
keep article.md
keep figures/fall.svg
keep fonts/DejaVuSansMono/DejaVuSansMono-Bold.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono-BoldOblique.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono-Oblique.ttf
keep fonts/DejaVuSansMono/DejaVuSansMono.ttf
keep fonts/DejaVuSansMono/LICENSE
keep fonts/NotoSans/NotoSans-Bold.ttf
keep fonts/NotoSans/NotoSans-BoldItalic.ttf
keep fonts/NotoSans/NotoSans-Italic.ttf
keep fonts/NotoSans/NotoSans-Regular.ttf
keep fonts/NotoSans/OFL.txt
keep fonts/NotoSansMono/NotoSansMono-Bold.ttf
keep fonts/NotoSansMono/NotoSansMono-Regular.ttf
keep fonts/NotoSansMono/OFL.txt
keep fonts/NotoSerif/NotoSerif-Bold.ttf
keep fonts/NotoSerif/NotoSerif-BoldItalic.ttf
keep fonts/NotoSerif/NotoSerif-Italic.ttf
keep fonts/NotoSerif/NotoSerif-Regular.ttf
keep fonts/NotoSerif/OFL.txt
keep layout.yml
keep pgm.yml
keep refs.bib
keep styles.yml
```

## `pgm add`

`pgm add chapter <name>` and `pgm add appendix <name>` add a content file to the project in the current directory.

<!-- snippet: sh project=book -->
```sh
pgm add chapter results
```

<!-- snippet: output -->
```text
create chapters/03-results.md
update pgm.yml
```

The new chapter gets the next number and a line in `content` of `pgm.yml`, before the appendices. The file starts a new page and has a heading made from the name: `# Results`. Replace it with your own.

An appendix is added at the end and gets the next letter:

<!-- snippet: sh project=book -->
```sh
pgm add appendix tables
```

<!-- snippet: output -->
```text
create appendices/b-tables.md
update pgm.yml
```

The name has lower-case Latin letters and digits, with a hyphen between the words:

<!-- snippet: sh project=book exit=2 -->
```sh
pgm add chapter "New chapter"
```

<!-- snippet: output -->
```text
pgm: add: invalid slug "New chapter": use lower-case ASCII letters and digits, with single hyphens between words, for example getting-started
...
```

In `pgm.yml` the list `content` must have one file on each line, as `pgm init` creates it.

This command has no flags. Exit codes: 0, 1, 2.

## `pgm check`

`pgm check [--strict] [--no-raw] [dir]` checks the project without creating a PDF and without Typst: the YAML files, the labels in the document language, the syntax of the text, the labels of elements and the cross-references, the citations, and whether the images exist. If there are no errors, it prints nothing.

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm check --strict my-article
```

| Flag | Default | Meaning |
|---|---|---|
| `--strict` | off | warnings are errors |
| `--no-raw` | off | raw Typst blocks are an error |

Exit codes: 0, 1, 2, 4.

An example of an error in the text:

<!-- snippet: markdown error=E-SRC-DIRECTIVE -->
```md
{pagebrake}
```

<!-- snippet: output -->
```text
article.md:1:1: error E-SRC-DIRECTIVE: unknown directive "pagebrake" (hint: use one of: pagebreak, continue, toc, lof, lot, bibliography, index, appendix, pages, layout, colbreak)
```

Mistakes inside a formula and missing fonts are visible only with `pgm build`.

## `pgm build`

`pgm build [flags] [dir]` makes the same checks as `pgm check` and then creates the PDF.

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm build my-article
```

Here the PDF is `my-article/build/my-article.pdf`. When there is an error, there is no new PDF. Warnings do not stop the build. The other files in `build/` are intermediate, and every build writes them again.

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | Typst from `~/.pgm/bin` or `PATH` | which Typst program to use |
| `--allow-typst-mismatch` | off | another version of Typst gives a warning, not an error; only for development |
| `--no-raw` | off | raw Typst blocks are an error |

The flag `--strict` is only for `pgm check`. Exit codes: 0, 1, 2, 3, 4.

## `pgm fonts`

`pgm fonts [flags] [dir]` shows the fonts that Typst sees, and warns about those that are missing.

<!-- snippet: sh project=article -->
```sh
pgm fonts
```

<!-- snippet: output -->
```text
...
Libertinus Serif
  normal 400 100% (embedded)
...
```

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | Typst from `~/.pgm/bin` or `PATH` | which Typst program to use |
| `--allow-typst-mismatch` | off | another version of Typst gives a warning, not an error; only for development |

Exit codes: 0 (also when a font is missing), 1, 2, 3, 4. [Fonts and language](06-fonts-and-language.md) explains how to read the list.

## `pgm doctor`

`pgm doctor [--typst-path <file>]` shows the environment: versions, system, where Typst is, and whether the font directories of the project in the current directory exist. Use it first when something does not work.

<!-- snippet: sh project=article -->
```sh
pgm doctor
```

<!-- snippet: output -->
```text
pgm: ...
platform: ...
pgm home: ...
typst: 0.15.1 (...)
font dir: fonts (found)
```

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | Typst from `~/.pgm/bin` or `PATH` | which Typst program to use |

Exit codes: 0, 2, 3, 4.

## `pgm setup typst`

Installs the right version of Typst in `~/.pgm/bin`. It needs the internet. If this version is already there, it changes nothing.

<!-- snippet: sh -->
```sh
pgm setup typst
```

This command has no flags. Exit codes: 0, 2, 3.

## `pgm version`

Shows the version of `pgm` and the version of Typst that it needs. `pgm --version` prints the same.

<!-- snippet: sh -->
```sh
pgm version
```

<!-- snippet: output -->
```text
pgm ...
typst 0.15.1 (pinned)
```

This command has no flags. Exit codes: 0, 2.

## Exit codes

| Exit code | Meaning |
|---|---|
| 0 | success; there may be warnings |
| 1 | an error in the project or the document |
| 2 | a wrong command, flag or argument |
| 3 | Typst is missing, has another version or cannot be installed |
| 4 | an internal error of `pgm` |

The exit code is useful in scripts: everything other than 0 means failure.

After a wrong command, an explanation is printed and then the list of commands. Here the flag must come before the directory:

<!-- snippet: sh exit=2 -->
```sh
pgm init article my-article
pgm check my-article --strict
```

<!-- snippet: output -->
```text
pgm: check: unexpected argument "--strict"
...
```

## Messages

<!-- snippet: sh exit=1 -->
```sh
pgm check no-such-dir
```

<!-- snippet: output -->
```text
pgm.yml: error E-PRJ-NO-CONFIG: project directory does not exist (hint: pass the directory that contains pgm.yml, or create a project with pgm init)
```

Every message is on one line: `file:line:column: error CODE: text (hint: advice)`. A warning has `warning` instead of `error`, and its code starts with `W-`. The line and the column are left out when they are not known, as in the example. When the message does not belong to a file, `pgm` stands in the place of the file.
