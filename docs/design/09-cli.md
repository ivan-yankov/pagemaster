# 09. CLI

Binary `pgm`. Stdlib `flag` with a small subcommand dispatcher.

## Command reference

This section is the only list of the commands, their flags and their exit codes. A test reads it and compares it with the help of `pgm` (D-68), so its form is fixed.

Form of a command section, in this order, with a blank line between the parts and nothing else in the section:

1. The heading, level 3: the command in backticks, without arguments.
2. One line that starts with `Purpose: `.
3. One line that starts with `Usage: `, then the usage in backticks.
4. A table with the header `Flag`, `Default`, `Meaning`, one row per flag. The flag is in backticks, with the placeholder of its value if it takes one. A command without flags has the sentence `This command has no flags.` instead of the table.
5. A table with the header `Exit code`, `Meaning`, one row per exit code that the command can return, in ascending order.
6. One line that starts with `Example: `, then one command line in backticks.

Form of a default:

| Default | Used for |
|---|---|
| a value in backticks and nothing else | a flag with a fixed default value |
| `off` without backticks | a flag without a value; it is off unless given |
| `none: ` without backticks, then text | a flag with a value but no fixed default; the text says what happens without the flag |

Every command has `-h` and `--help` (see Help), so they are not in the flag tables. A command that does not exist yet has ` (not available)` after the backticks in its heading. Its section has free text instead of the form, and `pgm` treats its name as an unknown command.

### `pgm init`

Purpose: create a new document project: an article, a book, a presentation or a local template

Usage: `pgm init <type> [dir] [flags]`

| Flag | Default | Meaning |
|---|---|---|
| `--name <name>` | none: the name of the directory | `name` in `pgm.yml`; gives the output file and the default of `--title` |
| `--title <text>` | none: the project name | `title` in `pgm.yml` |
| `--author <text>` | none: `null`, not set | `author` in `pgm.yml` |
| `--lang <language>` | `bg` | document language, for example `bg` or `en` |
| `--template <name>` | none: the same as the type | template to copy `layout.yml` and `styles.yml` from |
| `--force` | off | allow a directory that is not empty; existing files are kept |
| `--overwrite` | off | only with `--force`: replace existing files that the template also has; other files are never touched |
| `--dry-run` | off | print the lines of a normal run, write nothing |

| Exit code | Meaning |
|---|---|
| 0 | the project was created, or with `--dry-run` its files were listed |
| 1 | the template or the directory cannot be used, or a file or directory cannot be created |
| 2 | usage error |
| 4 | internal error |

Example: `pgm init article my-article`

### `pgm add`

Purpose: add a chapter or an appendix to the project in the current directory

Usage: `pgm add chapter|appendix <slug>`

This command has no flags.

| Exit code | Meaning |
|---|---|
| 0 | the content file was created and added to `pgm.yml` |
| 1 | the project has an error, or the file cannot be added |
| 2 | usage error |

Example: `pgm add chapter getting-started`

### `pgm build`

Purpose: check the project and compile it to a PDF in `build/`

Usage: `pgm build [--typst-path <file>] [--allow-typst-mismatch] [--no-raw] [dir]`

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | none: searched in `$PGM_HOME/bin` (by default `~/.pgm/bin`), then in `PATH` | the Typst binary to use |
| `--allow-typst-mismatch` | off | development only: a wrong Typst version is a warning, not an error |
| `--no-raw` | off | report raw Typst blocks as errors |

| Exit code | Meaning |
|---|---|
| 0 | the PDF was built; there may be warnings |
| 1 | the project has an error, `build/` cannot be written, or Typst failed |
| 2 | usage error |
| 3 | Typst is missing or has the wrong version |
| 4 | internal error |

Example: `pgm build my-article`

### `pgm check`

Purpose: validate the configuration, locale, labels, references, citations and image files; no Typst needed

Usage: `pgm check [--strict] [--no-raw] [dir]`

| Flag | Default | Meaning |
|---|---|---|
| `--strict` | off | report warnings as errors |
| `--no-raw` | off | report raw Typst blocks as errors |

| Exit code | Meaning |
|---|---|
| 0 | the project has no errors; there may be warnings |
| 1 | the project has an error, or with `--strict` a warning |
| 2 | usage error |
| 4 | internal error |

Example: `pgm check --strict my-article`

### `pgm fonts`

Purpose: list the fonts visible to the build and report missing families

Usage: `pgm fonts [--typst-path <file>] [--allow-typst-mismatch] [dir]`

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | none: searched in `$PGM_HOME/bin` (by default `~/.pgm/bin`), then in `PATH` | the Typst binary to use |
| `--allow-typst-mismatch` | off | development only: a wrong Typst version is a warning, not an error |

| Exit code | Meaning |
|---|---|
| 0 | the fonts were listed, also when a family is missing |
| 1 | the configuration has an error, or Typst failed |
| 2 | usage error |
| 3 | Typst is missing or has the wrong version |
| 4 | internal error |

Example: `pgm fonts my-article`

### `pgm doctor`

Purpose: report the Typst version, the font directories and the platform

Usage: `pgm doctor [--typst-path <file>]`

| Flag | Default | Meaning |
|---|---|---|
| `--typst-path <file>` | none: searched in `$PGM_HOME/bin` (by default `~/.pgm/bin`), then in `PATH` | the Typst binary to use |

| Exit code | Meaning |
|---|---|
| 0 | the report was printed and Typst is usable |
| 2 | usage error |
| 3 | Typst is missing or has the wrong version |
| 4 | internal error |

Example: `pgm doctor`

### `pgm setup typst`

Purpose: install the pinned Typst version

Usage: `pgm setup typst`

This command has no flags.

| Exit code | Meaning |
|---|---|
| 0 | the pinned Typst was installed, or was already there |
| 2 | usage error |
| 3 | Typst cannot be installed |

Example: `pgm setup typst`

### `pgm version`

Purpose: print the pgm version and the pinned Typst version

Usage: `pgm version`

This command has no flags.

| Exit code | Meaning |
|---|---|
| 0 | the versions were printed |
| 2 | usage error |

Example: `pgm version`

### `pgm watch` (not available)

Optional, future (FW-09).

## Help

`pgm help`, `pgm -h` and `pgm --help` print the command list: every available command in the order of the Command reference with its purpose, then `help`. The list ends by saying how to get the help of one command: `pgm help <command>` or `pgm <command> --help`.

`pgm <command> -h`, `pgm <command> --help` and `pgm help <command>` print the same help of that command:

- Order of the parts: purpose, usage, flags with their defaults, exit codes, example. The texts are those of the Command reference, without the backticks. The usage part may also explain the arguments, as for `pgm init` and `pgm add`.
- For a command without flags, the sentence `This command has no flags.` stands in place of the flags.
- `-h` and `--help` themselves are not listed.

`pgm setup --help`, `pgm setup typst --help`, `pgm help setup` and `pgm help setup typst` print the same text.

`pgm help` has no help text of its own and no section in the Command reference: `pgm help help`, `pgm help -h` and `pgm help --help` print the command list, as `pgm help` does.

All help goes to stdout, with nothing on stderr and exit code 0. It works outside a project and without Typst, and writes no file.

`pgm help` with an unknown command or too many arguments is a usage error: exit code 2, nothing on stdout, and the message names the argument, for example `nosuch` in `pgm help nosuch` and `extra` in `pgm help build extra`.

`-h` and `--help` are read where a flag may stand (see Rules for flags): `pgm init -h` works without a type, `pgm add -h` also after `chapter` or `appendix`, and `pgm setup -h` before and after `typst`.

## Rules for flags

`pgm --version` is the same as `pgm version`: same output, exit code 0. It stands before any command, and an argument after it is a usage error (exit 2). It is not in the command list and has no section in the Command reference.

`--strict` exists today only in `pgm check`. It is not yet available in `pgm build`, where it is a usage error like any unknown flag.

With `--allow-typst-mismatch` a wrong Typst version is the warning `W-TYPST-VERSION` instead of an error (doc 08).

With `--no-raw` every raw Typst block is the error `E-SRC-RAW-DISABLED` at its opening fence, with exit code 1 (doc 03, Raw Typst; D-63). All blocks are reported, in the order of all check messages (see Error format). `pgm build` then stops before it locates Typst, and `pgm check` never runs it (INV-CLI-1). A document without raw blocks is not affected.

The flags of `pgm build`, `pgm check` and `pgm fonts` come before the directory: `pgm check --strict dir`. `pgm check dir --strict` is a usage error (exit 2), because the stdlib `flag` package stops at the first argument.

`pgm init` is the exception: `<type>` and `[dir]` come before the flags. An argument after the flags is a usage error, and the message states the order.

What `pgm check` validates: configuration, file names, content list and encoding in doc 04 (Config validation checklist, Project error codes), locale in doc 10, image files in doc 03 (Figures).

## Errors of `pgm init`

| Exit code | Code | Case |
|---|---|---|
| 2 | none | missing or extra argument; unknown flag; unknown type or template (including `base`, a path, or a type without `scaffold/pgm.yml`); a type with `layout.yml` or `styles.yml` directly in `scaffold/` (the message names the file; doc 11, Templates); a type with an entry in `scaffold/` that is in the way of an embedded font file (the message names the entry; doc 11, Templates); unknown language; invalid name, title or author; `--overwrite` without `--force` (always, even if `dir` is empty) |
| 1 | `E-PRJ-TEMPLATE-CONFIG` | the type or the `--template` template is local and has a `pgm.yml` directly in its directory (doc 04, Project error codes); one error per template, sorted by path |
| 1 | `E-INIT-DIR` | `dir` is not empty and `--force` is missing, or `dir` is not a directory |
| 1 | `E-INIT-WRITE` | a file or directory cannot be created; a file or directory of the template cannot be read; without `--force`, an existing `dir` cannot be read |

Usage errors come first, then `E-PRJ-TEMPLATE-CONFIG`, then the `E-INIT-*` codes; errors of a later group are not printed. So a faulty template and a `dir` that is not empty give only `E-PRJ-TEMPLATE-CONFIG`. One usage error comes later: an entry in the way of an embedded font file is found after the template has been read and before `dir` is checked. So `E-PRJ-TEMPLATE-CONFIG`, and `E-INIT-WRITE` for a template that cannot be read, come before it.

All checks run before the first write, also with `--dry-run`. A missing write permission or a full disk is found only while writing: `--dry-run` does not report it, and after such an error some files may already exist. `init` never follows a symbolic link inside `dir`: a link at or above a path to be created is `E-INIT-WRITE`. Rules for the values: doc 11 (D-66).

## Output and errors of `pgm add`

Rules: doc 11, Adding content files (D-67). Output on success:

```text
create chapters/03-getting-started.md
update pgm.yml
```

Errors of `pgm add`:

| Exit code | Code | Case |
|---|---|---|
| 2 | none | missing or extra argument, a kind other than `chapter` or `appendix`, unknown flag, invalid slug (the message gives the rule and an example) |
| 1 | `E-PRJ-*`, `E-CFG-*`, `E-SRC-*` | no project; invalid `pgm.yml`, or one that cannot be read, for example because it is a directory (`E-CFG-READ`); missing or invalid content files, including duplicate labels and files that are not valid UTF-8 (`E-PRJ-ENCODING`). Never `E-PRJ-NO-CONTENT`: see `E-ADD-CONTENT` |
| 1 | `E-ADD-CONTENT` | `content` is missing or empty, cannot be edited safely, or has no correct place for a chapter |
| 1 | `E-ADD-NUMBER` | no number or letter is left |
| 1 | `E-ADD-WRITE` | a file or directory cannot be created or replaced, or `chapters/` or `appendices/` cannot be read; the target exists; `pgm.yml`, `chapters/` or `appendices/` is a symbolic link; `chapters` or `appendices` is not a directory |

Positions and hints of the `E-ADD-*` codes (no column):

| Code | Case | Position | Hint |
|---|---|---|---|
| `E-ADD-CONTENT` | shape of `content` | `pgm.yml` with the line of the `content` key or of the neighbouring item; only the file if the key is missing | `write content as a block list, one "- path" per line` |
| `E-ADD-CONTENT` | other content before `{appendix}` | the content file with the line of `{appendix}` | `move {appendix} to the start of its own file` |
| `E-ADD-CONTENT` | the chapter would come before a first file with front matter; not reported if the case above applies | the content file with the line of `{appendix}` | `move {appendix} to its own file after the first one` |
| `E-ADD-NUMBER` | no number or letter is left | the directory, `chapters` or `appendices`, no line | `rename the file with the highest number`, or `rename the file with the highest letter` |
| `E-ADD-WRITE` | cannot be read, created or replaced | the path concerned, no line | `check the permissions and the free space` |
| `E-ADD-WRITE` | the target exists, or a path is not of the expected type | the path concerned, no line | `move or rename it` |
| `E-ADD-WRITE` | symbolic link | the path concerned, no line | `replace the link with a real file or directory` |

## Environment commands

`pgm setup typst`: a missing or different argument is a usage error (exit 2). Steps and errors: doc 08, Installing Typst.

`pgm fonts`: config errors exit 1 before Typst is located; Typst problems exit 3. If `typst fonts` fails, the exit code is 1 with `E-TYPST-COMPILE`, as for every failed Typst run; if its output cannot be parsed, that is an internal error (exit 4). Content files are not read, and a project without content is not an error here (doc 04, Missing and empty content). Missing families give exit 0, because warnings do not fail. Output: doc 10, Fonts.

`pgm doctor` takes no directory argument. The report goes to stdout in a fixed order:

```text
pgm: 0.1.0
platform: linux/amd64
pgm home: /home/u/.pgm
typst: 0.15.1 (/home/u/.pgm/bin/typst)
font dir: fonts (found)
```

- Only `E-TYPST-MISSING` and `E-TYPST-VERSION` are problems (exit 3): the line becomes `typst: not usable`, the diagnostic goes to stderr and the remaining lines are still printed.
- `pgm home: not set` when no home directory is known (doc 08).
- One `font dir:` line per `fonts.paths` entry, in configured order, with `(found)` or `(not found)`; an entry that is not a directory (e.g. a file) counts as `(not found)`. This is information only: a missing directory is no error (doc 04).
- `pgm.yml` is read from the current directory. A project without content is not a config error here (doc 04, Missing and empty content); a misnamed config file is one (doc 04, Misnamed config files). When there are no directories to list, one line replaces the `font dir:` lines:

  | Case | Line |
  |---|---|
  | no `pgm.yml` | `font dirs: no project in this directory` |
  | config errors (not printed, exit code unchanged) | `font dirs: not checked, run "pgm check"` |
  | empty `fonts.paths` | `font dirs: none` |

## Error format

```text
chapters/02.md:41:7: error E-REF-UNKNOWN: unknown label "eq:energy2" (hint: did you mean "eq:energy"?)
styles.yml:12:19: error E-CFG-NEGATIVE: style "body": spacing.after_same must not be negative (found -2pt) (hint: use 0 or a positive length, e.g. 0pt)
```

The fix hint is always written as `(hint: ...)`. With `pgm check --strict` a warning is printed as `error` and keeps its `W-` code. Where a code is defined with a line only or with no position (docs 04, 08, 10, and `E-ADD-*` above), the missing parts are left out: `file:line: error ...` or `file: error ...`. A message that belongs to no file has the prefix `pgm` instead: `pgm: error E-TYPST-MISSING: ... (hint: ...)`. Messages from Typst may have no hint (doc 08, Diagnostics).

Order of the messages: `pgm check` and `pgm build` print all messages of the checks, errors and warnings together, sorted by file name, then line, then column. This covers configuration, locale, content files, `resolve.Check` and image files. File names are compared byte by byte as printed, so the order of `content` in `pgm.yml` does not matter: with `content: [z.md, a.md]` the messages for `a.md` come first. A message without a line or column comes before those with one. Messages at the same position keep the order in which the checks report them. The rule does not cover the messages of the later stages of `pgm build` (doc 08: INV-BE-8 and Diagnostics).

For errors on merged styles the file path identifies the layer (D-39); which key is reported is defined in doc 04, "Positions of merged-style errors".

| Layer | File path |
|---|---|
| project | `styles.yml` |
| local template | `templates/<name>/styles.yml` |
| embedded template, including `base` | `(built-in)/templates/<name>/styles.yml`, e.g. `(built-in)/templates/base/styles.yml` |

Exit codes of `pgm` as a whole (those of each command: Command reference): 0 success; 1 user/document errors, including every failed Typst run (doc 08); 2 usage error; 3 environment error (Typst missing or wrong version, or a failed `pgm setup typst`); 4 internal error, including a Typst process that cannot be started after the version check.

- INV-CLI-1: `check` never invokes Typst.
- INV-CLI-2: Output is deterministic: same inputs give same messages in same order. Exception: the random name of a temporary file that `pgm add` could not remove (doc 11, INV-ADD-7).
- INV-CLI-3: Messages are English; the fix hint is always one line.
- INV-CLI-4: `init` obeys INV-INIT-1..7 (doc 11); a freshly initialised project builds without edits.
