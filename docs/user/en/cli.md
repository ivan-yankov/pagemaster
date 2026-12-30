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
  init         create a new document project: an article, a book or a local template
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

The help of one command shows its flags, its exit codes and an example: `pgm help build` or `pgm build --help`.

`pgm check`, `pgm build` and `pgm fonts` take the directory of the project. Without it they work in the current directory. Their flags come before the directory: `pgm check --strict my-article`. For `pgm init` it is the other way round: first the type and the directory, then the flags.

Some flags belong to several commands:

| Flag | Commands | Meaning |
|---|---|---|
| `--typst-path <file>` | `build`, `fonts`, `doctor` | which Typst program to use |
| `--allow-typst-mismatch` | `build`, `fonts` | another version of Typst gives a warning, not an error; only for development |
| `--no-raw` | `build`, `check` | raw Typst blocks are an error |

Without `--typst-path` the program looks for Typst in `~/.pgm/bin` and then in `PATH`. The environment variable `PGM_HOME` sets another directory instead of `~/.pgm`.

## `pgm init`

<!-- snippet: sh -->
```sh
pgm init article my-article --title "Free Fall" --author "Anna Example" --lang en
```

Creates a new project. The type is `article`, `book` or the name of your own template in a directory `templates/`.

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
keep fonts/.gitkeep
keep layout.yml
keep pgm.yml
keep refs.bib
keep styles.yml
```

## `pgm check`

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm check --strict my-article
```

Checks the project without creating a PDF and without Typst: the YAML files, the labels in the document language, the syntax of the text, the labels of elements and the cross-references, the citations, and whether the images exist. If there are no errors, it prints nothing.

| Flag | Meaning |
|---|---|
| `--strict` | warnings are errors |
| `--no-raw` | raw Typst blocks are an error |

An example of an error in the text:

<!-- snippet: markdown error=E-SRC-DIRECTIVE -->
```md
{pagebrake}
```

<!-- snippet: output -->
```text
article.md:1:1: error E-SRC-DIRECTIVE: unknown directive "pagebrake" (hint: use one of: pagebreak, continue, toc, lof, lot, bibliography, index, appendix, pages, layout, colbreak)
```

Mistakes inside a formula are visible only with `pgm build`.

## `pgm build`

<!-- snippet: sh -->
```sh
pgm init article my-article
pgm build my-article
```

Makes the same checks as `pgm check` and then creates the PDF. Here it is `my-article/build/my-article.pdf`. When there is an error, there is no new PDF. Warnings do not stop the build.

The other files in `build/` are intermediate. Do not change them, because every build writes them again.

The command takes the flags `--typst-path`, `--allow-typst-mismatch` and `--no-raw`, described at the beginning. The flag `--strict` is only for `pgm check`.

## `pgm add`

<!-- snippet: sh project=book -->
```sh
pgm add chapter results
```

<!-- snippet: output -->
```text
create chapters/03-results.md
update pgm.yml
```

Creates the file of a new chapter with the next number and writes it in `content` of `pgm.yml`, before the appendices. The file starts a new page and has a heading made from the name: `# Results`. Replace it with your own.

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

Run the command in the directory of the project. The name has lower-case Latin letters and digits, with a hyphen between the words:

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

## `pgm fonts`, `pgm doctor`, `pgm setup typst`, `pgm version`

### `pgm fonts`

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

Shows the fonts that Typst sees, and warns about those that are missing. [Fonts and language](fonts-and-language.md) explains how to read the list.

### `pgm doctor`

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

Shows the environment: versions, system, where Typst is, and whether the font directories of the project exist. Use it first when something does not work.

### `pgm setup typst`

<!-- snippet: sh -->
```sh
pgm setup typst
```

Installs the right version of Typst in `~/.pgm/bin`. It needs the internet. If this version is already there, it changes nothing.

### `pgm version`

<!-- snippet: sh -->
```sh
pgm version
```

<!-- snippet: output -->
```text
pgm ...
typst 0.15.1 (pinned)
```

Shows the version of `pgm` and the version of Typst that it needs.

## Exit codes and error format

<!-- snippet: sh exit=1 -->
```sh
pgm check no-such-dir
```

<!-- snippet: output -->
```text
pgm.yml: error E-PRJ-NO-CONFIG: project directory does not exist (hint: pass the directory that contains pgm.yml, or create a project with pgm init)
```

Every message is on one line: `file:line:column: error CODE: text (hint: advice)`. A warning has `warning` instead of `error`, and its code starts with `W-`. The line and the column are left out when they are not known, as in the example. When the message does not belong to a file, `pgm` stands in the place of the file.

| Exit code | Meaning |
|---|---|
| 0 | success; there may be warnings |
| 1 | an error in the project or the document |
| 2 | a wrong command, flag or argument |
| 3 | Typst is missing, has another version or cannot be installed |
| 4 | an internal error of `pgm` |

The exit code is useful in scripts: everything other than 0 means failure.

After a wrong command, an explanation is printed and then the list of commands:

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

Here the flag must come before the directory.
