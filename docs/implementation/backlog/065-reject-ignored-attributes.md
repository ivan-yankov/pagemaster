# 065. Reject ignored attributes and info string text

**Type:** bug  
**Depends on:** 012, 013, 016, 017, 031, 044  
**Read (design docs):** `docs/design/03-source-format.md` (Elements, Attributes, Labels, Math capture rules, Figures, Tables, Code blocks, Raw Typst), `docs/design/07-math-refs-bibliography.md` (Math), `docs/design/01-architecture.md` (Error policy), `docs/design/00-overview.md` (Decision log: D-32, D-33, D-59), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Finding A5 of `docs/implementation/audit-1.md`. Attributes that have no effect on headings and display math, and text after the language of a code block, are dropped without a message.

Project: `m.md` is the only content file, and `pgm.yml` has only `name: d`, `language: en` and `content: [m.md]`. Put each input in `m.md` and run `pgm build`. The results are those recorded in the audit; they were not run again for this task.

| # | Input | Expected | Actual |
|---|---|---|---|
| 1 | `# U {color=red width=3}` | an error at the heading | exit 0, no message, no effect |
| 2 | `$$ x $$ {.big size=3}` | an error at the opening `$$` | as 1 |
| 3 | a closed code block with the opening line ```` ```python {.numberLines} title="x.py" ```` | an error at the opening fence | as 1 |

Affected components, all in `internal/md`, which already reports the same fault for figures and table captions (`attrsFault` in `inline.go`):

- 1: `parse.go`, where the `ir.Heading` is made from `blockAttrs` (task 013)
- 2: `math.go`, `converter.mathDisplay`, which accepts every well-formed set (task 016)
- 3: `fences.go`, `converter.fenced`, which keeps only the first word (task 012)

The audit names `internal/emit/emit.go:436` and `internal/emit/math.go:18`. They read only `-` and `#id`, which is right once `internal/md` rejects the rest.

## Goal

`pgm check` and `pgm build` report every attribute on a heading or display formula, and all text in the info string of a code block, that would have no effect. Everything that has an effect today keeps working.

## Before starting

The order is fixed: `doc-keeper` first states the rule in doc 03, then come the tests, then the code. Do not start tests or code before that.

Decided by the owner: all three cases are errors. The audit suggests only a warning for the info string; the owner's decision replaces that.

To be settled in the docs. Every "suggested" is a proposal, not a decision:

1. Rule for headings and display math (doc 03, Attributes and Math capture rules; doc 07, Math). The only items are `#id` and `-`, as for table captions. Doc 03 now says only that figures and table captions accept some of the items.
2. Codes. `E-SRC-FIGURE` does not fit: doc 03 and D-33 define it for figures only.
   - Display math: suggested `E-SRC-MATH-SYNTAX`, which already covers wrong text after the closing `$$`. State its place in the order of math errors, of which at most one is reported per formula.
   - Headings: no existing code fits. Suggested: a new `E-SRC-*` code.
   - Info string: `E-SRC-RAW` means a wrong info string that starts with `{`. Suggested: a new `E-SRC-*` code, so that `E-SRC-RAW` keeps its meaning.
3. Number of errors and position. Suggested: one error per element, for the first item that is not allowed, at the start of the element, as for table captions.
4. What stays in the IR. Suggested: the element without its attributes, and the valid `#id` of a rejected set is dropped and not registered, as for figures and table captions. The code block keeps its language and content.
5. Malformed sets on a heading. Doc 03 keeps `# T {#sec:a word}` as literal text without an error for the set. It is printed, so nothing is lost. Suggested: no change.
6. Info string (doc 03, Code blocks: "the first word of the info string").
   - What separates words. Suggested: spaces and tabs. The code splits only at a space, so `python`, TAB, `x` is one unknown language today.
   - `go {=typst}`: the first word is a language, so it falls under the new error.
   - An info string that starts with `{` stays `E-SRC-RAW` only.
   - A block that is also not closed: one error or two. Suggested: only one, and doc 03 says which.
   - A language that Typst does not know, with extra text: the error of `internal/md` stops the pipeline before `resolve.Check`, so `W-SRC-CODE-LANG` appears only after the text is removed. Suggested: state it.
7. Messages and hints. Suggested: the message names the item or text, quoted so that control characters do not reach the terminal; the hint says what is allowed in this place.

`doc-keeper` also adds a decision to doc 00 that refines D-32, D-33 and D-59 where needed, and updates the user docs in both languages: `docs/user/en/source-syntax.md` and `docs/user/bg/source-syntax.md` (Headings; Quotations and program code), `docs/user/en/math.md` and `docs/user/bg/math.md` (labels of formulas).

## Scope

- `internal/md`: `parse.go`, `math.go`, `fences.go`, and `inline.go` if `attrsFault` changes; the new codes
- Tests in `internal/md`, `internal/resolve` and `internal/cli`
- Existing tests and test data that use input which becomes an error. Change them to the new rule; keep what else they check:
  - `internal/md/attrs_test.go`: `TestHeadingAttrs` (`.note`, `.x k=v`), `TestHeadingUnnumbered` (`{- .front}`), `TestHeadingAttrsInlineMarkupInValue` (all cases)
  - `internal/md/emphasis_test.go`: `TestEmphasisAndAttributes` (`# *a {k=b*}`)
  - `internal/md/inv_test.go`: `TestINV_SRC_6` (`{#sec:x .a}`)
  - `internal/md/testdata/labels.md`, line 5 (`.note`), read by `TestHeadingLabelRegistered`
  - `internal/md/math_test.go`: `TestMathDisplayAttrs` (`{.c k=v}`)
  - `internal/md/parse_test.go`: `TestFencedCode` (`python extra`)
  - `internal/md/raw_test.go`: `TestRawTypst` (`go {=typst}`)
  - `internal/resolve/code_language_test.go`: `TestCodeLanguageWarning` (`golang extra words`)

A text search found no such input in `examples/`, `assets/` (templates), `docs/user/`, `testdata/` and `scripts/`. The full test run is the final check.

## Out of scope

- Any change to `docs/design/` or `docs/user/` (`doc-keeper` does it before the tests)
- Giving classes, keys or info string text an effect, for example line numbers or a title for code
- Attributes of figures, table captions, fenced divs and index terms
- `ParseAttrs`: which sets are well formed does not change
- White space after a closing code fence (open follow-up of task 044)
- The other findings of audit 1; A1, A4, A6 and B4 are task 064

## Acceptance (each item is a test or a verifiable result)

- [x] Regression tests that reproduce cases 1, 2 and 3 fail before the fix and pass after
- [x] Doc 03 stated the rule and every code before the tests were written, and each code, position, message and hint in the tests is that of doc 03
- [x] On a heading and on display math, a class alone, a pair alone, and each of them together with `#id` or `-` give the error
- [x] `{-}`, `{- -}`, `{#id}` and `{#id -}` on headings of all six levels and on display math give no error, and the label is registered
- [x] A rejected set leaves in the IR what doc 03 says, including whether its label is registered
- [x] A malformed set on a heading, and other text after display math, behave as doc 03 says
- [x] A display formula with a second math fault gives one math error, the one that doc 03 ranks first
- [x] An info string with one word, with white space around it, and an empty one give no new error, for backtick and tilde fences
- [x] An info string with more text gives the error after a space and after a TAB, for a known and an unknown language, and for `go {=typst}`
- [x] `{=typst}` stays raw Typst; an info string that starts with `{` gives only `E-SRC-RAW`; an unclosed block with extra text gives what doc 03 says
- [x] The errors have the right position in a list item, a block quote, a fenced div and a second content file, and with CRLF line ends
- [x] Several faulty elements are all reported in one run, in source order
- [x] `pgm check` and `pgm build` both exit with 1 for each case, and `pgm build` writes no PDF
- [x] New projects from `pgm init article` and `pgm init book`, both projects in `examples/`, and the snippets of the user docs give no new message
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-6, INV-SRC-7 (existing tests stay green, with the change to `TestINV_SRC_6` named in Scope)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: no test covers "words are separated by spaces and tabs" only (doc 03, Code blocks): `internal/md` and `internal/resolve` tests stay green when `fence.language` (`internal/md/fences.go`) also splits at U+00A0, U+2003, VT, FF and CR. Add such an info string, for example `python`, U+00A0, `x`, to `TestInfoStringOtherResults` as one word.
- [ ] later: `internal/emit/code_test.go:226`, `TestCodeBlockLanguage`: `strings.Cut(..., " ")` has no effect after `strings.TrimSpace`, because no input has a second word any more; remove it.
