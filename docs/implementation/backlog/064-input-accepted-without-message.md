# 064. Input that loses content without a message

**Type:** bug  
**Depends on:** 010, 018, 020, 030, 034, 036, 043, 061  
**Read (design docs):** `docs/design/04-config-and-styles.md` (Files, Config validation checklist, Config error codes, Project error codes), `docs/design/11-project-layout.md` (Adding content files, Templates, Referenced paths), `docs/design/09-cli.md` (Errors of `pgm add`, Environment commands, Error format), `docs/design/10-fonts-and-i18n.md` (Locale files, Locale error codes), `docs/design/03-source-format.md` (Dialect rules, Front matter, Multi-file content), `docs/design/01-architecture.md` (Dependency rules, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Findings A1, A4, A6 and B4 of `docs/implementation/audit-1.md`. Input with a common mistake is accepted without a message, or reported in the wrong place, and content or settings are lost.

Base project: `m.md` is the only content file, and `pgm.yml` has only `name: d`, `language: en` and `content: [m.md]`. Each case changes only what it names; run `pgm build`, then `pgm check`. The results are those recorded in the audit; they were not run again for this task.

| # | Input | Expected | Actual |
|---|---|---|---|
| 1a | `m.md` with a Cyrillic word in a heading, saved as cp1251 | both commands: an error with the file, the line of the first bad byte and the hint `save the file as UTF-8` | no message, exit 0; `pdftotext` shows replacement characters; `pgm check` passes |
| 1b | `r.bib` saved as cp1251, set as `bibliography`, one entry cited | both commands: the same error as in 1a, at `r.bib` as named in `pgm.yml` | `pgm build`: `m.md:3: error E-TYPST-COMPILE: failed to convert to string (file is not valid UTF-8 in build/bibliography.bib:1:1)`, at the citation and a generated file; `pgm check` finds nothing |
| 2a | an empty `pgm.yml` next to a filled `m.md`; `content` left out; `content: []` | an error at the key | no message, exit 0; the PDF has one page with the text `1` |
| 2b | a listed content file that is empty or has only white space | a warning | as 2a |
| 3a | `layout.yaml` with `page: { size: a5 }` | an error for the file, with "did you mean" and the right name | no message, exit 0; the page stays A4 |
| 3b | `styles.yaml` or `style.yml` | as 3a | the settings are ignored without a message |
| 3c | `locales/en.yaml` with `contents: "MYTOC"` | as 3a | no message, exit 0; the title stays `Contents` |

The sample in 3c is copied from the audit. In a valid locale file the key is `names.contents` (doc 10), so tests use that form.

Affected components:

- 1a, 1b: `internal/project/content.go`, `readFile` (tasks 018, 020, 030)
- 2a: `internal/project/project.go`, `Load` (task 010); 2b: the content files read in `ParseContent` (task 018)
- 3a to 3c: `internal/cli/check.go`, `loadLayer` and `loadLabels`, which only ask whether the file with the right name exists (task 010)

## Goal

`pgm check` and `pgm build` report each of these mistakes at the author's file or key, with a hint that says how to fix it.

## Before starting

The order is fixed by the owner: `doc-keeper` first defines the codes in docs 04 and 11, then come the tests, then the code. Do not start tests or code before that.

Decided by the owner: 1a and 1b are errors, with the line of the first bad byte and the hint `save the file as UTF-8`; 2a is an error at the key; 2b is a warning; 3 is an error with "did you mean". Also:

- The UTF-8 check covers CSL files too.
- `pgm add` keeps `E-ADD-CONTENT` when `content` is empty or missing; `internal/cli/add_errors_test.go` pins it. `pgm fonts` and `pgm doctor` do not need content and stay unchanged. Every other command that loads the project gives the new error.
- An empty content file is one with no text apart from white space.
- The misnamed files that are reported are `layout.yaml`, `styles.yaml`, `style.yml` and `locales/<lang>.yaml`, and nothing else.

To be settled in the docs. Every "suggested" is a proposal, not a decision:

1. Encoding (doc 04, Project error codes; doc 11, Referenced paths)
   - The code, and that the position is a line without a column. Suggested: a new `E-PRJ-*` code, one error per file, for its first bad byte.
   - A bibliography that is not valid UTF-8 also gives no `E-CITE-UNKNOWN`, because its keys are not known. Suggested: yes, as for a bibliography that cannot be read.
2. No content (doc 04, Project error codes or Config validation checklist)
   - The code for 2a, and the position when there is no key (`content` left out, empty `pgm.yml`). Suggested: `pgm.yml` without a line.
   - `content: null` counts as not set (doc 04, Files). Suggested: the same error, at the key.
   - Suggested: no such error when `pgm.yml` has a syntax error, or when `content` has already been reported, for example with a wrong type.
   - Whether it stops the other checks. Suggested: it is reported together with the other configuration errors.
   - State that `pgm add`, `pgm fonts` and `pgm doctor` do not give the new error. All three load the project configuration first, so an error in `project.Load` itself would change them: it would replace `E-ADD-CONTENT` (doc 09; doc 11, Editing `pgm.yml`), `fonts` would fail with exit 1, and `doctor` would print `font dirs: not checked, run "pgm check"` (doc 09).
3. Empty content file (doc 04 or doc 03, Multi-file content)
   - The code and the position. 0 bytes and only white space count as empty (owner). Still to state: only a byte order mark, and only front matter. Doc 03 says that an empty front matter block gives no message.
4. Misnamed config files (doc 04, Files; doc 11, Templates; doc 10, Locale files)
   - The code, and that the file is reported without a line.
   - The names are the owner's fixed list above, not a similarity search.
   - What happens when the file with the right name exists too.
   - Which locale files count. Suggested: only that of the set `language`.
   - Whether the files of the local template that the project uses count. Suggested: yes for `layout.yml` and `styles.yml`, because they are loaded by the same function.

`doc-keeper` also updates every other document that these decisions touch: docs 00 (a new decision), 03, 07, 09 and 10.

## Scope

- `internal/project`: the UTF-8 check, the check for missing or empty `content`, the warning for an empty content file, and the new codes
- `internal/cli/check.go`: the errors for misnamed files
- `internal/cli/fonts.go`, `internal/cli/doctor.go`, `internal/scaffold/add.go`: only what is needed to keep their present behaviour in a project without content
- Tests in these packages; existing tests that load a `pgm.yml` without `content` get a content file

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the tests)
- Converting files from another encoding, or guessing the encoding
- The encoding of `pgm.yml`, `layout.yml`, `styles.yml` and locale files
- `layout.yml` or `styles.yml` that exists but cannot be examined, for example a broken link (open follow-ups of task 061)
- A locale file with only `---` (open follow-up of task 043)
- The other findings of audit 1, including the same file listed twice in `content`

## Acceptance (each item is a test or a verifiable result)

- [x] Regression tests that reproduce cases 1a, 1b, 2a, 2b, 3a, 3b and 3c fail before the fix and pass after
- [x] Docs 04 and 11 defined every new code before the tests were written, and each code, severity, position and hint in the tests is that of the docs
- [x] A content file in cp1251 and one in UTF-16 with a byte order mark give the error in `pgm check` and `pgm build`; the line is right when the first bad byte is on line 1, on a later line, and after CRLF line ends
- [x] The same for the `.bib` file, named as written in `pgm.yml`; no `E-TYPST-COMPILE`, and `E-CITE-UNKNOWN` as the docs say
- [x] The same for a CSL file
- [x] Several files with bad bytes are all reported in one run, one error per file
- [x] Valid UTF-8 gives no new message: Cyrillic text, a byte order mark at the start, and a real U+FFFD character in the text
- [x] An empty `pgm.yml`, a missing `content`, `content:`, `content: null` and `content: []` give the error at the position of the docs, in `pgm check` and `pgm build`
- [x] A syntax error in `pgm.yml` or a wrong type of `content` gives what the docs say about a second error
- [x] An empty content file gives the warning and the build succeeds; `pgm check --strict` exits with 1; every form that the docs count as empty is tested, and one that they do not
- [x] `layout.yaml`, `styles.yaml`, `style.yml` and `locales/<lang>.yaml` each give an error with "did you mean" and the right name; a file outside the list, for example `style.yaml`, is not reported
- [x] A misnamed file next to the right one, a locale file of another language, and a misnamed file in a local template give what the docs say
- [x] In a project without content, `pgm add` still gives `E-ADD-CONTENT` and changes no file, with the tests in `internal/cli/add_errors_test.go` unchanged; `pgm fonts` and `pgm doctor` give the same output and exit code as before
- [x] With an error, `pgm build` stops before it locates Typst and writes no PDF
- [x] New projects from `pgm init article` and `pgm init book`, and both projects in `examples/`, give no new message
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CLI-1, INV-CLI-2, INV-CLI-3, INV-INIT-4, INV-ADD-1, INV-ADD-5 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 04, Missing and empty content, contradicts the code: "An empty file adds nothing to the document", but a file with only U+00A0, U+2003 or U+3000 counts as empty (`isEmpty`, `internal/project/content.go`) and still emits a paragraph (`#pm-p("body")[ ]` in `build/body.typ`); between two paragraphs it moved the second one down by one line (19 pt) in the PDF. Limit the sentence to files without such characters, or make the code add nothing. `TestIntegrationEmptyContentFile` covers only a byte order mark, a space and LF
- [x] (fixed) fix-now: doc 04, Missing and empty content, says that `E-PRJ-NO-CONTENT` is not reported when `pgm.yml` "is not a mapping", but the code reports it for a `pgm.yml` with only `null`, `~` or `---` (`CheckHasContent`, `internal/project/has_content.go`). The code is right, because these files would otherwise pass without a message; say in the doc that they count as empty, and add the case to `noContentCases` (`internal/cli/no_content_test.go`)
- [x] (fixed) fix-now: doc 04, Project error codes and Encoding of referenced files, says one `E-PRJ-ENCODING` and one `W-PRJ-EMPTY-CONTENT` per file, but `content: [m.md, m.md]` prints the same line twice (`ParseContent`, `internal/project/content.go`). Say "per `content` entry" in the doc, or report each file once; whether a repeated entry is allowed at all stays out of scope
- [ ] later: a repeated `content` key gives only `E-CFG-DUPLICATE-KEY`. This fits "`content` already has an error of its own" in doc 04, but the doc does not name the case and no test covers it (`countKey` in `internal/project/has_content.go`); add it to `TestNoContentNotReported`
- [ ] later: doc 04, Misnamed config files, does not say what happens with a misnamed file that is a broken link. The code reports nothing, because `os.Stat` fails (`misnamedFiles`, `internal/cli/check.go`); there is no test
- [ ] later: doc 04, Misnamed config files, says that the project's own misnamed files are reported "also when `pgm.yml` has errors", but not that a missing `pgm.yml` gives only `E-PRJ-NO-CONFIG`, as the code does (`loadConfig`, `internal/cli/check.go`); there is no test
- [ ] later: the comment of `checkProject` in `internal/cli/check.go` is not wrapped like the rest of the file (one line of more than 100 characters)
