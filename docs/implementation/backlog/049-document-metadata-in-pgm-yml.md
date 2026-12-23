# 049. Document metadata in pgm.yml

**Type:** change  
**Depends on:** 018, 020, 022, 042  
**Read (design docs):** `docs/design/03-source-format.md` (Front matter, INV-SRC-5), `docs/design/04-config-and-styles.md` (Files, merge precedence, pgm.yml, Config validation checklist, Config error codes), `docs/design/08-typst-backend.md` (Generated files, Emission rules), `docs/design/06-page-layout.md` (Placeholders; Title page, abstract, keywords), `docs/design/01-architecture.md` (Stages and contracts, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Problem

Follow-ups of tasks 015 and 018. Document metadata has two sources, and none of it reaches the PDF.

- Doc 03 (Front matter) defines `title`, `subtitle`, `author`, `date` and `keywords` in the front matter; doc 04 defines `title` and `author` in `pgm.yml`. Nothing says which one wins.
- Reproduce: `title: A` in `pgm.yml` and `title: B` in the front matter of the first content file; run `pgm check`.
- Expected: an error at the front matter key that says to set it in `pgm.yml`.
- Actual: no error; both values are kept (`config.PGM.Title` and `md.FrontMatter.Title`).
- `subtitle`, `date` and `keywords` in `pgm.yml` are `E-CFG-UNKNOWN-KEY` (`internal/config/schema.go`).
- No task writes the title, author and keywords to the PDF metadata (R-STR-7, doc 06).

Owner decision: `pgm.yml` is the only source of `title`, `subtitle`, `author`, `date` and `keywords`. The same keys in a front matter are the error `E-SRC-FRONTMATTER-KEY` ("set it in pgm.yml"). Front matter keeps only `abstract`.

## Goal

All five metadata keys are read from `pgm.yml` only, and a front matter that sets one is an error. `title`, `author` and `keywords` are in the metadata of the built PDF. Tasks 027 (header and footer placeholders) and 033 (`pgm init`) find one source of metadata.

## Before starting

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 03, Front matter: `abstract` is the only key. The five moved keys are `E-SRC-FRONTMATTER-KEY`, reported at the key, also when the value in `pgm.yml` is the same or not set. Also whether the value of a moved key is checked (suggested: no) and what a repeated moved key gives (suggested: the existing repeated-key error `E-SRC-FRONT-MATTER` at the repeat). The sentence on PDF metadata and placeholders points to `pgm.yml`.
- Doc 04, pgm.yml: the keys `subtitle`, `date` and `keywords`, and the type of each of the five keys. To decide:
  - `author`: a string or a list of strings, as front matter allows today (suggested: yes)
  - `date`: an unquoted `date: 2026-12-23` is a YAML timestamp, which the strict loader rejects with `E-CFG-TYPE` (suggested: accept any scalar for `date` and keep its text as written, as front matter does today)
  - `title` not set: whether `name` is used, because the sketch calls `name` "used for the output file and title" (suggested: only `pgm init` copies `name` to `title`; without `title` the PDF has none)
- Doc 11: the `--title` and `--author` flags set `pgm.yml`, not front matter; `article.md` in the `init article` structure has no front matter with these keys; INV-INIT-6 agrees with the keys of doc 04. This is the scaffold description that task 033 reads.
- Doc 06, Title page, abstract, keywords: keywords come from `pgm.yml`. Placeholders: `{title}`, `{author}`, `{date}` come from `pgm.yml`, and how a list of authors is printed (for task 027).
- Doc 08: where the PDF metadata is emitted, and that the values are string data, never markup.
- Doc 00: a decision log entry that refines D-34.

## Scope

- `internal/config/schema.go`, `internal/config/decode.go`: `subtitle`, `date`, `keywords`; the types of `author` and `date` as doc 04 says (`author` is added by task 042)
- `internal/md/frontmatter.go`: the new error code, `FrontMatter` with `Abstract` only, the allowed keys in the hint of `W-SRC-UNKNOWN-KEY`
- `internal/emit/` and, if needed, `assets/typst/pgm.typ`: title, author and keywords in the PDF metadata (Typst `set document`)
- Tests in `internal/config`, `internal/md`, `internal/project`, `internal/cli`, `internal/emit`
- Fixtures that set a moved key in front matter: `internal/md/testdata/frontmatter.md` and, in `internal/project/testdata/`, `doc-errors`, `doc-warnings`, `multi-file`, `unknown-front-matter-key`; golden files that change with them

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Header and footer placeholders (task 027)
- `pgm init`, its flags and the `scaffold/` files (task 033)
- Printing the metadata in the document: title page (task 028), a `{keywords}` directive
- Writing `subtitle`, `date` or `abstract` to the PDF metadata; rendering the front matter `abstract`
- User documentation (task 037)

## Acceptance (each item is a test or a verifiable result)

- [ ] Each of `title`, `subtitle`, `author`, `date` and `keywords` in the front matter of the first file is `E-SRC-FRONTMATTER-KEY` at `file:line:col` of the key; the message names the key and the hint says to set it in `pgm.yml`. The test fails before the change
- [ ] The error is the same when `pgm.yml` sets the same value, another value or none
- [ ] Several moved keys in one block give one error each, in source order; `abstract` beside them and the body are still read
- [ ] A moved key with a null or wrong-type value, and a repeated moved key, give what doc 03 says
- [ ] Front matter with only `abstract` gives no error or warning, and its text is kept as written
- [ ] An unknown key such as `titel` is still the warning `W-SRC-UNKNOWN-KEY`, and its hint does not offer a moved key as allowed in front matter
- [ ] The other front matter rules still hold: later file, unclosed block, invalid YAML, byte order mark, positions of the body
- [ ] A `pgm.yml` with all five keys loads without errors, and every value is in the resolved configuration; `author` and `date` accept the forms of doc 04
- [ ] A wrong type for each of the five keys is `E-CFG-TYPE` at its position; a misspelt key such as `keyword` is `E-CFG-UNKNOWN-KEY` with a hint
- [ ] `pgm check` prints `E-SRC-FRONTMATTER-KEY` for a fixture project and exits with 1
- [ ] Golden test: the generated Typst sets title, author (one and several) and keywords; a key that is not set is not emitted
- [ ] Values with `"`, `\`, `#`, `$`, `*`, `]` and Cyrillic text reach the metadata unchanged and are never read as Typst markup or code
- [ ] Integration (skipped without Typst): the PDF built from a project with Cyrillic title, author and keywords holds exactly these values in its metadata; a project without them builds too
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-1, INV-SRC-5 and INV-BE-1 (metadata values)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
