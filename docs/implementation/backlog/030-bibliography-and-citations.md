# 030. Bibliography and citations

**Depends on:** 026, 004, 020, 050  
**Read (design docs):** `docs/design/01-architecture.md` (Dependency rules, Stages and contracts, Generated files), `docs/design/03-source-format.md` (Block directives, Context checks, Citations), `docs/design/04-config-and-styles.md` (pgm.yml defaults, Spacing model, Project error codes), `docs/design/06-page-layout.md` (Placeholders, TOC, Bibliography), `docs/design/07-math-refs-bibliography.md`, `docs/design/08-typst-backend.md`, `docs/design/10-fonts-and-i18n.md` (Locale error codes), `docs/design/11-project-layout.md` (Referenced paths)  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> design-reviewer

## Goal

Citations and the bibliography list.

## Scope

- Emit `[@key]` citations and `{bibliography}`; BibTeX input; citation styles through `bibliography_style`: only Typst built-in styles or the user's own CSL file, nothing is bundled (D-57)

## Acceptance (each item is a test or a verifiable result)

- [x] Citations with several keys render
- [x] Bibliography appears with localized title and style `bibliography`
- [x] Cyrillic entries sort acceptably (as found in task 004)
- [x] Missing key is caught earlier by `check`
- [x] `check` reports the new errors of D-57: `E-CITE-NO-BIBLIOGRAPHY` once, at the first citation, and not when `bibliography` is not set; `E-SRC-DIRECTIVE` for `{bibliography}` without `bibliography` in `pgm.yml` (the first one only) and for every later `{bibliography}`, naming the first; `E-I18N-LANG` for `{bibliography}` without `language`
- [x] `bibliography_style`: the default, another built-in name and a CSL path work; a missing or unreadable CSL file is reported by `check` and `build`, also when `bibliography` is not set; an unknown name is `E-TYPST-COMPILE` at the line of `{bibliography}`
- [x] A `.bib` file outside the project builds; a Typst error in it is reported at the file named in `pgm.yml`, at the same line and column
- [x] The gaps between title and list and between entries are exactly those of `style.Gap`, with a numeric and with an author-date style
- [x] With a table of contents before the text and a citation in a heading, numeric citations are numbered in the order of the text; the copies in the table of contents, `{lof}`, `{lot}` and `{chapter}` show no citation

## Invariants covered

INV-REF-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (doc applied) later: doc 03 (Context checks) does not state the order of `E-I18N-LANG` and `E-SRC-DIRECTIVE` at the same `{bibliography}`; code and tests put `E-I18N-LANG` first, as doc 03 says for `{index}`. Doc 07 does not state the order of `E-CITE-NO-BIBLIOGRAPHY` and `E-CITE-UNKNOWN` at the same `[` either
- [x] (doc applied) later: no doc says that `bibliography: ""` counts as not set (`hasBibliography` in `internal/resolve/citations.go`), or that the ending `.csl` is case-sensitive: `own.CSL` is taken as a style name, and the build says "file not found (searched at .../build/own.CSL)". `bibliography_style: ""` gives "unknown style: " without a name, only in `pgm build`
- [x] (doc applied) later: doc 07 (Known limits of the citation styles) is incomplete for the recommended styles. Seen in the output with `lang: bg`: English `p.`, `Online`, `Accessed` and `Available from`; with `iso-690-author-date` also `Сайт. . Online.` for a web page, the year printed twice and no hanging indent. The Language item of doc 07 names "с." and "том" as localized terms, which these two styles do not print
- [x] (doc applied) later: a citation removed from a copy leaves the space before it: `# Title [@a].` is `Title .` in the table of contents, and `# Title [@a] end` has two spaces in the PDF bookmark. Say in doc 06 whether this is accepted, or remove the space
- [x] (doc applied) later: doc 08 does not cite `spike/030-bibliography` for the paragraph and block spacing between entries and for `show cite: none`, and the list of spikes in doc 02 (line 48) lacks 030 (also 027, 028, 029 and 032)
- [x] (doc applied) later: Typst also groups citations that are separated only by white space: `[@alfa] [@bravo]` is printed as `(1, 2)`, like `[@alfa; @bravo]`. Doc 07 describes grouping only for keys in one citation; add it there and to the user guide (037)
- [x] (doc applied) later: a `.bib` key equal to a mangled label (`pm-fig-x` with a reference `{@fig:x}`) passes `pgm check`, and `pgm build` reports the clash at `build/pgm.typ:273:10`, not at a source file. Doc 08 (Diagnostics, Mapping) says that no Markdown source is known to cause an error there; name this case in doc 07 or 08
- [x] (code: reported) later: the comment of `TestGoldenBibliography` in `internal/emit/bibliography_test.go` (line 300) still says that the golden files are written "when the feature exists"; they exist
