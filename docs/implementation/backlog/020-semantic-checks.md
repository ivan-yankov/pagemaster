# 020. Semantic checks and `pgm check` (document)

**Depends on:** 017, 018, 019, 009  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/07-math-refs-bibliography.md`, `docs/design/09-cli.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Validate the whole document before any rendering.

## Scope

- `internal/resolve/`: label existence and kind, citation keys against the `.bib` file (key extraction only), `{continue}` resolution with scope history, appendix state
- Wire into `pgm check`

## Acceptance (each item is a test or a verifiable result)

- [x] Unknown label, wrong kind, duplicate label give errors with positions and did-you-mean hints
- [x] Missing citation key is an error; unused entry is a warning
- [x] `{continue}` continues the previous ordered list with the same parent and no heading in between; without predecessor gives `E-NUM-CONTINUE`
- [x] Every heading, of any level, numbered or not, clears list history
- [x] `--strict` turns warnings into errors
- [x] `pgm check` parses the content files and prints their source errors as errors and front matter warnings as warnings

## Invariants covered

INV-REF-3, INV-REF-5, INV-NUM-11, INV-NUM-12

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) new-task: directive context checks in `resolve.Check` (doc 03, Block directives): unknown `{layout}` name, `{colbreak}` without columns, and `{pagebreak}`, `{pages}`, `{layout}`, `{appendix}` in a container, all `E-SRC-DIRECTIVE`. Depends on 020. Clarify `page_layouts` columns in doc 06 first. Must be done before 026 (`{appendix}`), 027 (`{pagebreak}`, `{pages}`) and 029 (`{layout}`, `{colbreak}`).
- [x] (fixed) fix-now: `%` comments in a `.bib` file are read as entries (internal/resolve/bib.go, `BibEntries`), but Typst 0.15.1 skips them. With `% @book{a, title={x}}`, `[@a]` passes `pgm check` (exit 0) and Typst then fails with "citation key `a` is not present" (INV-REF-5); if `a` is not cited, a false `W-CITE-UNUSED` makes `--strict` exit 1. `%` starts a comment between entries and between fields, but is literal inside a braced value (`{50% off}`). Add cases to `TestBibEntries`.
- [x] (fixed) fix-now: escaped delimiters in `.bib` values are counted as real ones (internal/resolve/bib.go, `skipBody`: "a backslash escapes nothing"), unlike Typst 0.15.1. After `@book{a, title={x \{ y}}` every later entry is lost: citing one gives a false `E-CITE-UNKNOWN`, and unused ones give no warning (`--strict` exits 0). `title="x \" y"` does the same. Typst compiles both files. Add cases to `TestBibEntries`.
- [x] (fixed) fix-now: design docs disagree on the number of `.bib` files. Doc 07 (Citations and bibliography: "BibTeX file(s) listed"; the new code table: "not in any `.bib` file") allows several; doc 04 (`bibliography: refs.bib`), internal/config/schema.go and `pgm check` accept one string (a list is `E-CFG-TYPE`). Correct doc 07 to one file, or decide to support a list.
- [x] (code: reported) new-task: references to unnumbered elements. `{@sec:a}` with `# A {#sec:a -}` (also `{#eq:b -}`) passes `pgm check`, but there is no number to show, and a native Typst reference to such a heading fails with "cannot reference heading without numbering". Doc 07, Cross-references does not define this case. Decide it (error in `resolve`, or show the title) before 026.
- [x] (code: reported) new-task: an entry used only through `crossref` or `xdata` of a cited entry gets `W-CITE-UNUSED`, so `--strict` fails, and the hint "remove it" is harmful: Typst then silently drops the inherited year, book title and publisher. Doc 07 INV-REF-5 should define such parents as used; `BibEntries` then has to read these two fields.
- [x] (doc applied) later: malformed or duplicate `.bib` entries pass `pgm check` without a message, but Typst rejects the whole file (duplicate key, `@book(...)` in parentheses, no comma after the key, entry not closed). `TestBibEntries` even expects the parentheses form to work. Doc 07 should say that `check` leaves these to Typst, or define an error for them; a duplicate key is cheap to detect.
- [x] (code: reported) later: a second `{appendix}` is accepted and does nothing; doc 03, Block directives does not say whether it is allowed. Decide it together with the directive context checks. Until those exist, `{appendix}` inside a blockquote or div is accepted and switches the rest of the document to appendix label kinds.
- [x] (doc applied) later: `pgm check dir --strict` is a usage error (exit 2, "unexpected argument "--strict""), because stdlib `flag` stops at the first argument. This does not contradict doc 09, but doc 09 does not say that flags come before the directory. State it there and in the command synopsis, and add a hint to the message.
- [x] (doc applied) later: doc 07, code table: "one error per missing key" can be read as one per document. The code reports each citation that has the key, and a key repeated within one citation once. State that.
- [x] (doc applied) later: doc 01 (Error policy) says every error has an `E-...` code and a fix hint, but with `--strict` (doc 09) an error can carry a `W-` code, and the second example in doc 09 (Error format) has no hint. Align the two docs.
- [x] (code: reported) later: `config.Suggest` (internal/config/suggest.go) allows two edits whatever the length of the word, so a short citation key or label gets a meaningless hint (`no` suggests `p`). Limit the distance by length; config errors use the same helper.
