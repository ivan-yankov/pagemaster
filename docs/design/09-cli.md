# 09. CLI

Binary `pgm`. Stdlib `flag` with a small subcommand dispatcher.

| Command | Purpose |
|---|---|
| `pgm init <type> [dir]` | create a new document project (article, book, or local template); flags in doc 11 |
| `pgm add chapter\|appendix <slug>` | optional: add a content file to the project in the current directory and register it in `pgm.yml` (doc 11) |
| `pgm build [--typst-path <file>] [--allow-typst-mismatch] [--no-raw] [dir]` | validate, emit, compile to PDF |
| `pgm check [--strict] [--no-raw] [dir]` | validate config, locale (doc 10), labels, refs, citations, image files (doc 03, Figures); no Typst needed |
| `pgm fonts [--typst-path <file>] [--allow-typst-mismatch] [dir]` | list fonts visible to the build; report missing families |
| `pgm doctor [--typst-path <file>]` | report Typst presence/version, fonts dirs, platform |
| `pgm version` | version, pinned Typst version |
| `pgm setup typst` | install the pinned Typst (doc 08, Installing Typst) |
| `pgm watch` | optional, future (FW-09) |

Common flags: `--strict`, `--verbose`, `--typst-path`, `--out`, `--keep-build`.

`pgm build` and `pgm fonts` also take `--allow-typst-mismatch` (development only): a wrong Typst version is the warning `W-TYPST-VERSION` instead of an error (doc 08).

`pgm build` and `pgm check` take `--no-raw`: every raw Typst block is the error `E-SRC-RAW-DISABLED` at its opening fence, with exit code 1 (doc 03, Raw Typst; D-63). All blocks are reported, in the order of all check messages (see Error format). `pgm build` then stops before it locates Typst, and `pgm check` never runs it (INV-CLI-1). A document without raw blocks is not affected.

The flags of `pgm build` and `pgm check` come before the directory: `pgm check --strict dir`. `pgm check dir --strict` is a usage error (exit 2), because the stdlib `flag` package stops at the first argument.

`pgm init` is the exception: `<type>` and `[dir]` come before the flags. An argument after the flags is a usage error, and the message states the order. `pgm init -h` works without a type.

## Errors of `pgm init`

| Exit code | Code | Case |
|---|---|---|
| 2 | none | missing or extra argument; unknown flag; unknown type or template (including `base`, a path, or a type without `scaffold/pgm.yml`); a type with `layout.yml` or `styles.yml` directly in `scaffold/` (the message names the file; doc 11, Templates); unknown language; invalid name, title or author; `--overwrite` without `--force` (always, even if `dir` is empty) |
| 1 | `E-INIT-DIR` | `dir` is not empty and `--force` is missing, or `dir` is not a directory |
| 1 | `E-INIT-WRITE` | a file or directory cannot be created |

All checks run before the first write, also with `--dry-run`. `init` never follows a symbolic link inside `dir`: a link at or above a path to be created is `E-INIT-WRITE`. Flags and values: doc 11 (D-66).

## Output and errors of `pgm add`

Optional (doc 11, Adding content files; D-67). `pgm add` has no flags except `-h`, which also works after `chapter` or `appendix` and exits 0. Output on success:

```text
create chapters/03-getting-started.md
update pgm.yml
```

Errors of `pgm add`:

| Exit code | Code | Case |
|---|---|---|
| 2 | none | missing or extra argument, a kind other than `chapter` or `appendix`, unknown flag, invalid slug (the message gives the rule and an example) |
| 1 | `E-PRJ-*`, `E-CFG-*`, `E-SRC-*` | no project; invalid `pgm.yml`, or one that cannot be read, for example because it is a directory (`E-CFG-READ`); missing or invalid content files, including duplicate labels |
| 1 | `E-ADD-CONTENT` | `content` cannot be edited safely, or has no correct place for a chapter |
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

For every command here, `-h` prints the usage of the command and exits 0, as for the other commands.

`pgm setup typst` takes no flags except `-h`, not even the common ones; a missing or different argument is a usage error (exit 2). Steps and errors: doc 08, Installing Typst.

`pgm fonts`: config errors exit 1 before Typst is located; Typst problems exit 3. If `typst fonts` fails, the exit code is 1 with `E-TYPST-COMPILE`, as for every failed Typst run; if its output cannot be parsed, that is an internal error (exit 4). Content files are not parsed. Missing families give exit 0, because warnings do not fail. Output: doc 10, Fonts.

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
- `pgm.yml` is read from the current directory. When there are no directories to list, one line replaces the `font dir:` lines:

  | Case | Line |
  |---|---|
  | no `pgm.yml` | `font dirs: no project in this directory` |
  | config errors (not printed, exit code unchanged) | `font dirs: not checked, run "pgm check"` |
  | empty `fonts.paths` | `font dirs: none` |

## Error format

```text
chapters/02.md:41:7: error E-REF-UNKNOWN: unknown label "eq:energy2" (hint: did you mean "eq:energy"?)
styles.yml:12:19: error E-CFG-NEGATIVE: spacing.after_same must be >= 0 (hint: use 0 or a positive length, e.g. 0pt)
```

The fix hint is always written as `(hint: ...)`. With `--strict` a warning is printed as `error` and keeps its `W-` code. Where a code is defined with a line only or with no position (docs 04, 08, 10, and `E-ADD-*` above), the missing parts are left out: `file:line: error ...` or `file: error ...`. A message that belongs to no file has the prefix `pgm` instead: `pgm: error E-TYPST-MISSING: ... (hint: ...)`. Messages from Typst may have no hint (doc 08, Diagnostics).

Order of the messages: `pgm check` and `pgm build` print all messages of the checks, errors and warnings together, sorted by file name, then line, then column. This covers configuration, locale, content files, `resolve.Check` and image files. File names are compared byte by byte as printed, so the order of `content` in `pgm.yml` does not matter: with `content: [z.md, a.md]` the messages for `a.md` come first. A message without a line or column comes before those with one. Messages at the same position keep the order in which the checks report them. The rule does not cover the messages of the later stages of `pgm build` (doc 08: INV-BE-8 and Diagnostics).

For errors on merged styles the file path identifies the layer (D-39); which key is reported is defined in doc 04, "Positions of merged-style errors".

| Layer | File path |
|---|---|
| project | `styles.yml` |
| local template | `templates/<name>/styles.yml` |
| embedded template, including `base` | `(built-in)/templates/<name>/styles.yml`, e.g. `(built-in)/templates/base/styles.yml` |

Exit codes: 0 success; 1 user/document errors, including every failed Typst run (doc 08); 2 usage error; 3 environment error (Typst missing or wrong version, or a failed `pgm setup typst`); 4 internal error, including a Typst process that cannot be started after the version check.

- INV-CLI-1: `check` never invokes Typst.
- INV-CLI-2: Output is deterministic: same inputs give same messages in same order.
- INV-CLI-3: Messages are English; the fix hint is always one line.
- INV-CLI-4: `init` obeys INV-INIT-1..7 (doc 11); a freshly initialised project builds without edits.
