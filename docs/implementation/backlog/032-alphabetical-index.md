# 032. Alphabetical index (optional)

**Depends on:** 026  
**Read (design docs):** `docs/design/00-overview.md` (D-56), `docs/design/03-source-format.md`, `docs/design/06-page-layout.md`, `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Index terms marked inline and an `{index}` directive.

## Scope

- Syntax `[term]{.idx}` handled in the front end; Go collects, groups and sorts the entries; the library finds their pages and prints the listing with page numbers (D-56)

## Out of scope

Skip if time is short; it is SHOULD in the requirements (R-STR-6).

## Acceptance (each item is a test or a verifiable result)

- [x] Terms collected from several files
- [x] Sorting handles Cyrillic as far as task 004 allows
- [x] `{index}` without terms gives a warning

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 03 contradicts itself. Index terms says that a `{...}` after the `]` of a `[^`, `[@` or `![` marker is the attribute set of the heading or caption, "otherwise literal text", but INV-SRC-9, Cross-references and D-56 make `{@...}` a cross-reference there. The code and the tests do the latter and are right; add the exception to that line in Index terms. No code change
- [x] (doc applied) later: doc 03 (Index terms) does not state these behaviours of the code: an escaped `[` leaves a following set to the heading (`# T \[a]{#sec:a}` has the label); a faulty marker or faulty inner term does not make the outer term invalid; white space is space, tab and line end, so `[&nbsp;]{.idx}` is a valid term that looks empty in the index; "empty" is judged on the decoded text (`[&#32;]{.idx}` is an error); the brackets count as the edges of the block for emphasis markers in a term; a faulty term does not limit emphasis (`[b *c]{.x} d*` pairs)
- [x] (doc applied) later: doc 06 (Alphabetical index, Order) says "digits" without a definition; the code takes every Unicode decimal digit (`unicode.IsDigit`), not only `0` to `9`
- [x] (doc applied) later: doc 06 (Alphabetical index, Page numbers) says "Pages are in document order", but `pm-draw-index` sorts by physical page. They differ only when a long footnote runs past the page of later text, which cannot happen before 031, because footnotes are `E-EMIT-UNSUPPORTED`. Say "in the order of the physical pages", and test it in 031
- [x] (doc applied) later: doc 06 (Alphabetical index, Listing) does not say that a line may break between the comma and a page number, so a page number may start a line
- [x] (doc applied) later: an index mark switches off kerning between the term and the character directly after it, so the text is up to about 1pt wider there at 11pt (`[Tokyo]{.idx},` 0.11pt, `[A]{.idx}VATAR` 1.2pt), and a line can break one word earlier than without the mark. It is a limit of Typst (plain `#metadata` does the same); a term followed by a space changes nothing (tried with all four alignments). Doc 08 (Index terms) and `spike/032-index` do not mention it; add it as a known limit
- [x] (doc applied) later: doc 10 (Locale files) gives only the Bulgarian `names.index`; the English label `Index` is only in `assets/locales/en.yml`. This is the same for the other labels except `names.section`
- [x] (doc applied) later: the list of `spike/` directories in doc 02 has no 027, 028, 029 and 032
- [x] (code: reported) later: the comment of `TestGoldenIndex` (`internal/emit/index_test.go`, line 149) still says that the golden files are written "when the feature exists"; it exists now
