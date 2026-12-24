# 052. Inline emphasis output

**Type:** feature  
**Depends on:** 022, 023  
**Read (design docs):** `docs/design/03-source-format.md` (Dialect rules, Elements, Math capture rules), `docs/design/08-typst-backend.md` (Library responsibilities, Emission rules), `docs/design/01-architecture.md` (Dependency rules, Error policy), `docs/design/04-config-and-styles.md` (Styles, Spacing model), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

`*italic*`, `**bold**` and `__underline__`, alone and nested, are printed as such in the PDF. An unterminated emphasis marker is a source error with `file:line:col`, not silent literal text.

## Before starting

Today `internal/md` parses the three forms to `ir.Emphasis`, `ir.Strong` and `ir.Underline`, and the emitter rejects them with `E-EMIT-UNSUPPORTED`. A marker without a partner silently stays literal text (CommonMark), and doc 03 does not define this case: INV-SRC-9 does not list the emphasis markers. The error is therefore a change of the source format.

`doc-keeper` must change the design docs first. Do not start the task until they say the following. The suggestions are not decisions; the owner decides.

- Doc 03, which unmatched `*`, `**`, `_` and `__` are errors and which stay literal. Suggested rule: a run that can open or close emphasis by the CommonMark flanking rules, but has characters left without a partner in its block, is an error; a run that can do neither is literal. The effect of this rule on the cases to decide:

  | Source | Suggested rule gives |
  |---|---|
  | `*a`, `**a`, `_a`, `__a`, `a*`, `a**` | error |
  | `**a*`, `*a**` (partly matched) | error for the characters left over |
  | `5 * 3`, a lone `*` or `**` between spaces, `** a **` | literal |
  | `a_b`, `snake__case`, `snake__case__name` | literal |
  | `5*3`, `*args`, `_name`, `https://x.org/_a` | error, although the author probably means text; confirm or add an exception |
  | `***`, `* * *`, `** *` on a line of their own | literal, as doc 03 says now (CommonMark constructs not in the dialect) |

- Doc 03, also: `\*` and `\_` stay literal; markers in inline code, code blocks and math are content; a marker cannot be closed in another block. Whether `_it_` is a documented form of italic (the parser accepts it, the Elements table lists only `*it*`).
- Doc 03, the error:
  - the code (suggested: a new code `E-SRC-EMPHASIS`, one code per construct as in D-33)
  - the position (suggested: the first character left without a partner, also for a closing marker), and at most one error per run
  - the hint (suggested: close the marker, or write a backslash before each character for literal text)
  - the IR after the error (suggested: the characters stay as literal text and reading continues, as for INV-SRC-9)
  - whether the rule becomes part of INV-SRC-9 or a new invariant
- Doc 08, Emission rules: the Typst form of the three nodes (bold is already decided there: `text(weight: "bold")`, not `strong`), and the names of new library functions, if any. Also the effect inside a style that is already bold, italic or underlined (Typst's `emph` toggles italic, so italic text in an italic style becomes upright).
- Doc 00: a decision log entry for the error rule, with the rejected alternatives.

## Scope

- `internal/md/`: detection of unterminated markers and the new error. The converter cannot tell a leftover marker from other text now: both are `ast.Text`
- `internal/md/*_test.go`: new tests, and existing tests that pin an unmatched marker as text, where doc 03 now says error (for example `$x*y$ b*` in `math_test.go`)
- `internal/emit/emit.go`: output of the three nodes with their children, in a form that task 024 can use for headings; `describe` loses the cases that are no longer reachable
- `internal/emit/escape.go`: `escape` trims white space at both ends, so it cannot be applied to each text node as it is
- `assets/typst/pgm.typ`: only if doc 08 names library functions
- `internal/emit/*_test.go`: `TestNotEmittedYet` loses its `emphasis` case. `TestINV_BE_8` uses a fake node and stays as it is
- `internal/cli/build_test.go`: `TestBuildUnsupportedContent` uses an indented paragraph and a heading, not emphasis; change it only if it is affected
- `testdata/visual/022/format/main.md`: add the nested forms and special characters inside emphasis
- `scripts/visual-022.sh`: `format` must now build to a PDF, and the script prints its path; only `error` must still fail with exit code 1. Update the comment at the top

`scripts/` and `testdata/visual/` were not committed when this task was written. If they are missing, stop and ask the owner.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Block quotes, inline math (the 022 Follow-ups), inline code (task 031), headings (task 024)
- Hard line breaks inside emphasis (task 051)
- The style properties `bold`, `italic` and `underline` of a block (task 023)
- User documentation (task 037)

## Acceptance (each item is a test or a verifiable result)

Output:

- [x] Unit tests: `*a*`, `**a**` and `__a__` each give the Typst form of doc 08, without `E-EMIT-UNSUPPORTED`
- [x] Unit tests for nesting: bold inside italic, italic inside bold, underline with bold and with italic, and all three together
- [x] Typst special characters inside emphasized text, at every nesting level, are printed as text; the round-trip test of INV-BE-1 also covers emphasized text
- [x] Spaces around and between emphasized parts are kept (`a *b* c`, `*a* **b**`), and none is added in `a*b*c`
- [x] Text directly after an emphasized part is printed as text, also when it starts with `(`, `[`, `.` or `;`
- [x] Emphasis across a soft line break stays in one paragraph, and the source map still maps every line of it
- [x] An unsupported node inside emphasis (for example inline code) is still `E-EMIT-UNSUPPORTED`, at the position of that inner node

Unterminated markers:

- [x] Every case that doc 03 lists as an error gives its code, hint and exact `file:line:col`, for each of `*`, `**`, `_` and `__`
- [x] Every case that doc 03 lists as literal gives no error and the same IR as before
- [x] Escaped markers, and markers in inline code, code blocks and math, give no error
- [x] Several unterminated markers in one document are reported together in source order; positions after Cyrillic text count bytes
- [x] `pgm check` and `pgm build` both report the error with exit code 1, without needing Typst

Integration:

- [x] A Bulgarian document with all three forms and nesting builds to a PDF (skipped without Typst)
- [x] `scripts/visual-022.sh` ends with exit code 0, prints the path of the `format` PDF, and still requires `error` to fail with exit code 1 (needs Typst)

## Manual check (owner)

Run `scripts/visual-022.sh` and look at the `format` PDF: italic, bold, underlined and nested text are visible as such.

## Invariants covered

INV-SRC-5, INV-SRC-9 (if doc 03 extends it), INV-BE-1, INV-BE-7, INV-BE-8

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: doc 03 (Emphasis markers; Figures and tables, caption errors) does not say how the `{...}` of a caption line without a table, or of a second caption, is read: "its inline content is read normally" and "the characters of a valid attribute set are not content" can both be applied. The code (`trailingAttrs`, internal/md/attrs.go) reads it as text, so `: _c {#tbl:b_}` gives only `E-SRC-TABLE`, and the unmatched `_` is reported only after that error is fixed. Say it in doc 03 and add a test
- [ ] later: no test covers a run directly before an attribute set (`emphasisParser.Parse`, internal/md/emphasis.go): `# a *{-}` is literal like `# a *`, and `# a*{#x}` is an error. The behaviour follows from doc 03; add both cases to `TestEmphasisAndAttributes`
- [ ] later: no test covers white space at the edge of a block inside emphasis (`markupWriter.String`, internal/emit/escape.go), for example `*a&#32;*`, `*&#32;a*` and `**x *a&#32;***` as whole paragraphs. The output is correct now (the white space is dropped); doc 08 says only that white space at the edges of emphasized parts is kept, and does not name this exception
