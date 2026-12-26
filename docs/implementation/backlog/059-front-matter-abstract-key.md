# 059. Front matter key `abstract`

**Type:** change  
**Depends on:** 018, 020, 028, 049  
**Read (design docs):** `docs/design/03-source-format.md` (Front matter, Fenced divs, Classes and keys), `docs/design/00-overview.md` (D-34, D-52, D-54), `docs/design/06-page-layout.md` (Title page, abstract, keywords), `docs/design/01-architecture.md` (Stages and contracts, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer (if the owner decides that the abstract is printed: test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer)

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

The text of a front matter `abstract` is never lost without a message: the key is either rejected or printed, as the owner decides, and the docs, the code and the hints agree.

## Before starting

The decision is open. The owner decides the points below, then `doc-keeper` changes the design docs. Do not start tests or code before that. "Suggested by the owner" and "suggested" (a proposal of this task) are not decisions.

### Decisions of the owner

1. Is the key rejected or printed?
   - (A, suggested by the owner) Rejected, with a clear error that points to the `.abstract` div.
   - (B) Printed in style `abstract`.

If A:

2. Code and texts. Suggested: `E-SRC-FRONTMATTER-KEY` at the key, with the existing message `front matter key "abstract" is not allowed`, and a hint of its own, for example `remove it here and write the text in a "::: {.abstract}" div`. The hint of the moved keys ("set it in pgm.yml") would be wrong here.
3. Value and repeats. Suggested: the rules of the moved keys (doc 03). The value is not checked, so a null value or a list gives only this error, and a repeat gives `E-SRC-FRONT-MATTER`. The hint of that repeat is now "keep only one of the entries", which is wrong for a key that is not allowed at all (open follow-up of 049 for the moved keys). Suggested: correct it for all rejected keys.
4. Front matter then has no allowed key. What does a block mean?
   - (a, suggested) The block is still recognised, and all its rules stay (first file only, must be closed, valid YAML). An empty block stays allowed. Its only purpose is a precise message for each key, for example in a file that comes from another tool.
   - (b) Every block is one error, also an empty one. Simpler to explain, but the messages per key are lost or must be combined with it.
   - Reading `---` on line 1 as text is not proposed: D-34 rejects it, because the block would be printed in the document.
5. Unknown keys. If 4a:
   - Is `W-SRC-UNKNOWN-KEY` still a warning, or an error now that no key is valid? Suggested: still a warning, because it is a message and D-34 decided so.
   - The hint cannot offer `abstract` any more. Suggested: say that front matter has no keys and that the document metadata is set in `pgm.yml`, without "did you mean".
   - A key that looks like `abstract` (`abstrakt`). Suggested: the same hint as for other unknown keys.

If B:

6. Where it is printed: at the start of the document, or after a title page that comes first. The `.abstract` div already allows any place.
7. Whether the value is plain text or Markdown. Doc 03 keeps it as written, so `*b*` and `$d$` would print literally as plain text. For Markdown, the positions of errors inside a YAML value must be defined.
8. What happens when the document also has an `.abstract` div, and what an empty value prints.
9. Whether the label `names.abstract` is printed above it. The `.abstract` div prints no label.

### What the docs must say

- Doc 03, Front matter: the rules for `abstract`, for a block and for unknown keys with their hint. The sentences "Its only key is `abstract`", "`abstract` takes one scalar", "`abstract` and the body are still read" and "The hint offers only `abstract`" change if A.
- Doc 00: a decision log entry that refines D-34 and D-52. D-52 says "Front matter has only `abstract`", which was an owner decision (task 049), so A changes it.
- Doc 06, Title page, abstract, keywords: if A, that the div is the only way to write an abstract; if B, place and look.
- Doc 01, Stages and contracts: `md.ParseFiles` returns "front matter"; this changes if A leaves nothing to return.
- Doc 10, only if B prints the label: `{names.abstract}` in the list of elements that need `language`.
- Doc 11: check that INV-INIT-6 and the description of `article.md` agree, because task 033 reads them.

## Scope

- `internal/md/frontmatter.go`, `internal/md/parse.go`: the key, the hints, and, if A, the removal of `FrontMatter.Abstract` and of code that nothing uses any more
- Only if B: `internal/emit/` and, if needed, `internal/resolve/` and `assets/typst/pgm.typ`
- Tests in `internal/md`, `internal/project` and `internal/cli`, and in `internal/emit` where a test source has the key. Tests that pin the present behaviour change with doc 03, for example `TestFrontMatterAbstract` and `TestUnknownFrontMatterKeyIsWarning`
- If A, the fixtures that set the key: `internal/md/testdata/frontmatter.md` and, in `internal/project/testdata/`, `doc-errors`, `doc-warnings`, `moved-front-matter-keys`, `multi-file`, `unknown-front-matter-key`, `unnumbered-refs`. Sources in tests that use the key only to have a front matter block need another one

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- The `.abstract` div and the style `abstract`
- The five moved keys, except the hint of a repeat (decision 3)
- Writing the abstract to the PDF metadata
- `pgm init` and the `scaffold/` files (task 033)
- User documentation (task 037)

## Acceptance (each item is a test or a verifiable result)

Before the start, remove the group (A or B) that the owner did not choose.

Always:

- [ ] A regression test with the source of the Problem section fails before the change and passes after it: `pgm build` either gives the error of doc 03 (A) or prints the text (B)
- [ ] The other front matter rules still hold: block in a later file, unclosed block, invalid YAML, content that is not a mapping, byte order mark, CRLF, and the positions of the body
- [ ] Each of the five moved keys still gives `E-SRC-FRONTMATTER-KEY` with the hint to set it in `pgm.yml`
- [ ] `::: {.abstract}` still prints its text in style `abstract`
- [ ] `go vet ./... && go test ./...` is green

A, the key is rejected:

- [ ] `abstract` in the front matter of the first file gives the code, message and hint of doc 03 at `file:line:col` of the key; `pgm check` and `pgm build` exit with 1, and `pgm build` writes no PDF
- [ ] The hint names the `.abstract` div, and a document changed as the hint says builds and prints the text
- [ ] A null value, a list, a multi-line text and a repeated `abstract` give what doc 03 says, and no hint tells the user to keep an entry that is not allowed
- [ ] `abstract` together with moved and unknown keys gives one message per key, in source order within errors and within warnings, and errors in the body are still reported
- [ ] An empty block, and a block with only YAML comments, give what doc 03 says
- [ ] An unknown key, also `abstrakt` and `titel`, gives the code and hint of doc 03, and no hint offers `abstract` or a moved key as a front matter key
- [ ] No code or field for a front matter value that nothing reads is left in `internal/md`

B, the key is printed:

- [ ] The text is in the PDF exactly once, at the place of doc 06 and in style `abstract`, with and without a title page, and with several content files (integration, skipped without Typst)
- [ ] Characters that are special in Typst or Markdown, and Cyrillic text, print as doc 03 says and are never read as Typst markup
- [ ] An empty value, a null value, a multi-line text, and an `.abstract` div in the same document give what the docs say
- [ ] The hint for unknown keys still offers only `abstract`

## Invariants covered

If B: INV-SRC-5, INV-BE-1. If A: none.

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
