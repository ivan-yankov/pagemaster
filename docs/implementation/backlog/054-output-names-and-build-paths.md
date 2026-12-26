# 054. Output names and source files in build/

**Type:** bug  
**Depends on:** 010, 018, 020, 022, 026  
**Read (design docs):** `docs/design/04-config-and-styles.md` (pgm.yml defaults, Output name, Config error codes, Project error codes), `docs/design/11-project-layout.md` (Referenced paths), `docs/design/08-typst-backend.md` (Generated files), `docs/design/01-architecture.md` (Dependency rules, Stages and contracts, Error policy), `docs/design/09-cli.md`, `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of task 022. The results below were recorded during 022 and compared with the current code by reading only; reproduce each one before changing it.

| # | Reproduction | Expected | Actual |
|---|---|---|---|
| 1 | `output.file` with a NUL character (`"a\0b.pdf"`), or 130 Cyrillic letters and `.pdf` (264 bytes in UTF-8) | an error for the name when the project is loaded, so in `pgm check` too | `pgm check` passes; `pgm build` fails with `E-BUILD-WRITE` and a hint about permissions and free space |
| 2 | `output.file` with a line end (`"a\nb.pdf"`) | the same kind of error as in 1 | accepted; a file with such a name is written |
| 3 | `content: [build/body.typ]`, with a content file of that name | an error before anything is written; the file is unchanged | `pgm build` overwrites the file without a message |

Rows 1 and 2 also apply to the default output name, computed from `name`.

Causes:

- `validOutputName` (`internal/project/output_name.go`) checks only `/`, `\` and the extension.
- `project.Load` checks only that a content or bibliography file exists. `writeBuildDir` (`internal/cli/builddir.go`) then removes and rewrites `resolved.typ`, `body.typ`, `main.typ`, `pgm.typ` and `sourcemap.json`, and removes the old PDF.

Other files that a build can overwrite or delete, found by reading the code:

| File | At risk | In this task |
|---|---|---|
| `bibliography` in `build/` | yes, like `content` | yes |
| image in `build/` | yes: `![x](build/report.pdf)` with the output name `report.pdf` is deleted before Typst reads it | no: task 031, with the function of this task |
| content or bibliography file outside `build/` that is a symbolic link to a file in it | yes: the target is replaced | yes |
| font in a `fonts.paths` directory inside `build/` | no: no generated file has the name of a font file | no |
| `pgm.yml`, `layout.yml`, `styles.yml`, locale and template files | only when they are symbolic links into `build/` | no |

## Goal

An output name that cannot be used is reported when the project is loaded, and `pgm build` never overwrites or deletes a content or bibliography file.

## Before starting

`doc-keeper` must change the design docs first. Do not start the task until they say (the owner has approved every point marked "decided"):

- Doc 04, Output name:
  - which characters are not allowed (decided: all Unicode control characters, that is U+0000 to U+001F and U+007F to U+009F, and the line separators U+2028 and U+2029);
  - the longest name (decided: 255 bytes in UTF-8 including `.pdf`, the same on every platform, so that `pgm check` does not depend on the file system). A file system with a lower limit still gives `E-BUILD-WRITE`;
  - the code (decided: `E-CFG-VALUE`, as D-41 says for every other invalid name);
  - the hints for `output.file` and `name`. The present ones do not fit: the hint for `name` speaks only of `/` and `\`. Also what is reported when a name breaks several rules (decided: one error).
- Doc 04, checklist and Config error codes: the same rule.
- Doc 11, Referenced paths: files in `build/` of the project cannot be used as `content` or `bibliography`. Decided:
  - all of `build/`, or only the names that `pgm` writes (decided: all of it, because the directory is git-ignored and the hint of `E-BUILD-WRITE` tells the user to delete it);
  - what counts as inside (decided: the path as written, after cleaning and made absolute, or the file it leads to after symbolic links are resolved; so `./build/x.md`, `chapters/../build/x.md`, an absolute path, and a link into `build/` all count);
  - a path in `build/` to a file that does not exist (decided: only the new error, because the hint "create the file" of `E-PRJ-MISSING-FILE` would be wrong);
  - `build` itself being a symbolic link (decided: nothing new for files in its target; `pgm build` already refuses it, D-51).
- Doc 04, Project error codes: the code and position for these paths (decided: a new code `E-PRJ-BUILD-PATH`; for `content` and `bibliography` at the key, one error per file in content order, like `E-PRJ-MISSING-FILE`). Task 031 uses the same code for images.
- Note from task 030 (D-57): the rule for paths in `build/` must also cover a CSL path in `bibliography_style`. A build also writes `build/bibliography.bib` and `build/bibliography.csl`, so until this task is done a user file with one of these names is overwritten.
- Doc 00: a decision log entry that refines D-28 and D-41.

## Scope

- `internal/project/output_name.go`: the new rules and hints, for the set and the default name. Keep one function for the rule: `pgm init --name` (task 033) must satisfy it too (doc 11)
- `internal/project/project.go`: the check of `content` and `bibliography` paths in `Load`. Keep one function that says whether a path leads into `build/`: task 031 uses it for images
- Tests in `internal/project` and `internal/cli`, including the hints in `internal/project/output_name_test.go`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- `pgm init --name` (task 033)
- All checks of images: in `build/`, missing, or outside the project (task 031)
- Names that are reserved or not allowed only on Windows
- Fonts, configuration, locale and template files in `build/` (see the table above)
- The text of `E-BUILD-WRITE` for real write errors
- Other follow-ups of 022

## Acceptance (each item is a test or a verifiable result)

- [ ] Regression tests that reproduce rows 1, 2 and 3 of the first table fail before the fix and pass after

Output name:

- [ ] A name with NUL, line feed, carriage return, TAB, ESC, U+007F, U+0085, U+2028 or U+2029 gives what doc 04 says, for `output.file` at its key and for the default name at `name`
- [ ] A name of exactly the longest allowed length passes and one byte more is an error, with Latin and with Cyrillic letters; for the default name, `.pdf` counts
- [ ] A name that breaks several rules gives what doc 04 says
- [ ] `pgm check` and `pgm build` print the error on one line, without raw control characters, and exit with 1; `pgm build` writes nothing
- [ ] `name` is still not checked when `output.file` is set, and all names in `TestOutputNameValid` stay valid

Files in `build/`:

- [ ] A `content` file in `build/` gives the error of doc 04 in `pgm check` and `pgm build`, with exit code 1. After `pgm build` the file is byte-identical and no file in `build/` was added, changed or removed
- [ ] The same holds for `bibliography`
- [ ] The spellings `build/x.md`, `./build/x.md`, `chapters/../build/x.md`, an absolute path, a symbolic link to a file in `build/` and a path through a linked directory give what doc 11 says; also when the project directory is given as `.`, as a relative path and through a symbolic link
- [ ] Several such files give one error each, in content order, together with the other errors of `pgm.yml`
- [ ] A path in `build/` to a file that does not exist gives what doc 11 says
- [ ] These stay valid: `builds/x.md`, `chapters/build/x.md`, `../other/build/x.md`, and a project whose own directory is named `build`
- [ ] A second `pgm build` of a valid project still succeeds
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CLI-1, INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
