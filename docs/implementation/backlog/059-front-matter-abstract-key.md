# 059. Front matter key `abstract`

**Type:** change  
**Depends on:** 018, 020, 028, 049  
**Read (design docs):** `docs/design/03-source-format.md` (Front matter, Fenced divs, Classes and keys), `docs/design/00-overview.md` (D-34, D-52, D-54), `docs/design/06-page-layout.md` (Title page, abstract, keywords), `docs/design/01-architecture.md` (Stages and contracts, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-up of task 028. The front matter key `abstract` is parsed but never printed, and there is no message, so its text is lost.

Reproduction (done on 2026-12-26, when the task was requested): `a.md` as the only content file, then `pgm build`.

```text
---
abstract: SECRETTEXT
---
alfa
```

- Actual: exit code 0 and no message about the key (only an unrelated `W-FONT-MISSING`). The PDF text has `alfa` but not `SECRETTEXT`.
- Expected: the text is printed, or an error says that the key is not allowed. No text of the author is lost without a message.

Cause, found by reading the code: `mapping` in `internal/md/frontmatter.go` sets `FrontMatter.Abstract`, and only tests read that field.

An abstract can already be printed with the fenced div `::: {.abstract}` (doc 06), which has the style `abstract` and takes any Markdown.

## Goal

The text of a front matter `abstract` is never lost without a message: the key is rejected, and the docs, the code and the hints agree.

## Before starting

The owner decided on 2026-12-28 (option A, the key is rejected). `doc-keeper` changes the design docs first; tests and code come after that.

### Decisions of the owner

1. The key `abstract` is rejected, with an error that points to the `.abstract` div. It is not printed.
2. Code `E-SRC-FRONTMATTER-KEY` at the key, message `front matter key "abstract" is not allowed`, hint `remove it here and write the text in a "::: {.abstract}" div`.
3. The value is not checked (a null value or a list gives only this error). A repeat gives `E-SRC-FRONT-MATTER`; for all rejected keys its hint no longer says to keep one entry.
4. A front matter block is still recognised and all its rules stay (first file only, must be closed, valid YAML). An empty block is allowed.
5. An unknown key is still the warning `W-SRC-UNKNOWN-KEY`. Its hint says that front matter has no keys and that the document metadata is set in `pgm.yml`, without "did you mean", also for a key like `abstrakt`.

### What the docs must say

- Doc 03, Front matter: the rules for `abstract`, for a block and for unknown keys with their hint. The sentences "Its only key is `abstract`", "`abstract` takes one scalar", "`abstract` and the body are still read" and "The hint offers only `abstract`" change.
- Doc 00: a decision log entry that refines D-34 and D-52. D-52 says "Front matter has only `abstract`", which was an owner decision (task 049), so this changes it.
- Doc 06, Title page, abstract, keywords: the div is the only way to write an abstract.
- Doc 01, Stages and contracts: `md.ParseFiles` returns "front matter"; this changes if nothing is left to return.
- Doc 11: check that INV-INIT-6 and the description of `article.md` agree, because task 033 reads them.

## Scope

- `internal/md/frontmatter.go`, `internal/md/parse.go`: the key, the hints, and the removal of `FrontMatter.Abstract` and of code that nothing uses any more
- Tests in `internal/md`, `internal/project` and `internal/cli`, and in `internal/emit` where a test source has the key. Tests that pin the present behaviour change with doc 03, for example `TestFrontMatterAbstract` and `TestUnknownFrontMatterKeyIsWarning`
- The fixtures that set the key: `internal/md/testdata/frontmatter.md` and, in `internal/project/testdata/`, `doc-errors`, `doc-warnings`, `moved-front-matter-keys`, `multi-file`, `unknown-front-matter-key`, `unnumbered-refs`. Sources in tests that use the key only to have a front matter block need another one

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- The `.abstract` div and the style `abstract`
- The five moved keys, except the hint of a repeat (decision 3)
- Writing the abstract to the PDF metadata
- `pgm init` and the `scaffold/` files (task 033)
- User documentation (task 037)

## Acceptance (each item is a test or a verifiable result)

Always:

- [x] A regression test with the source of the Problem section fails before the change and passes after it: `pgm build` gives the error of doc 03
- [x] The other front matter rules still hold: block in a later file, unclosed block, invalid YAML, content that is not a mapping, byte order mark, CRLF, and the positions of the body
- [x] Each of the five moved keys still gives `E-SRC-FRONTMATTER-KEY` with the hint to set it in `pgm.yml`
- [x] `::: {.abstract}` still prints its text in style `abstract`
- [x] `go vet ./... && go test ./...` is green

A, the key is rejected:

- [x] `abstract` in the front matter of the first file gives the code, message and hint of doc 03 at `file:line:col` of the key; `pgm check` and `pgm build` exit with 1, and `pgm build` writes no PDF
- [x] The hint names the `.abstract` div, and a document changed as the hint says builds and prints the text
- [x] A null value, a list, a multi-line text and a repeated `abstract` give what doc 03 says, and no hint tells the user to keep an entry that is not allowed
- [x] `abstract` together with moved and unknown keys gives one message per key, in source order within errors and within warnings, and errors in the body are still reported
- [x] An empty block, and a block with only YAML comments, give what doc 03 says
- [x] An unknown key, also `abstrakt` and `titel`, gives the code and hint of doc 03, and no hint offers `abstract` or a moved key as a front matter key
- [x] No code or field for a front matter value that nothing reads is left in `internal/md`

## Invariants covered

None.

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a front matter key that is a list or a mapping does not follow doc 03 (Front matter). Doc 03 gives the message `unknown front matter key "<key>" is ignored` for any other key and `E-SRC-FRONT-MATTER` at each repeat of any key; `mapping` in `internal/md/frontmatter.go` prints `unknown front matter key a list is ignored` (or `a mapping`), and `? [a]` written twice gives two warnings and exit code 0, no repeat error. No test has such a key. Say in doc 03 what these keys give (message form, repeats not checked) and add a test, or change the code. Fixed: doc 03 has the rule for these keys; test `TestFrontMatterKeyIsNotScalar`
- [ ] later: three hints still suggest front matter content although no key is allowed (D-65): `write key: value pairs` (content is not a mapping) and `write one "key: value" pair per line, ...` (invalid YAML) in `internal/md/frontmatter.go`, and `move it to the first file, or ...` (block in a later file) in `internal/md/parse.go`. A user who follows them gets the next message, so no text is lost. Doc 03 does not give these hints and the decisions of the owner do not cover them; decide the texts, for example "remove the block", and put them in doc 03
- [ ] later: the open follow-up of task 049 about the hint "keep only one of the entries" for a repeated moved key (`docs/implementation/backlog/049-document-metadata-in-pgm-yml.md`, line 90) is solved by this task (decision 3); tick it there
