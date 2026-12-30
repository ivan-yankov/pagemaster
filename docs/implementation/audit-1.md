# Audit 1: inconsistencies in the whole project

Date: 2026-12-31. Audited commit: `130065f`. Read-only: nothing was changed except for this new file.

Classes: **A** = wrong output, lost content, crash, or exit 0 on invalid input. **B** = code and docs disagree. **C** = cosmetic, wording, missing test of a rare case.

## Summary

| Pass | A | B | C | Total |
|---|---|---|---|---|
| 1. Requirements -> design | 0 | 3 | 2 | 5 |
| 2. Requirements and invariants -> tests | 0 | 0 | 1 | 1 |
| 3. Design -> code | 0 | 2 | 1 | 3 |
| 4. Design -> behaviour | 0 | 0 | 0 | 0 |
| 5. Docs among themselves | 0 | 0 | 5 | 5 |
| 6. Silent failures | 8 | 2 | 5 | 15 |
| **Total** | **8** | **7** | **14** | **29** |

- The mechanical parts agree: requirement IDs, error codes, config keys, CLI help, backlog table and links. The full test suite passes.
- All A findings are input that `pgm build` accepts without a message. No crash was found.
- Problems that already stand in the Follow-ups of the backlog are left out. Among them: no test for INV-ARCH-2 (046), `font.size` of 0 or below is accepted, the first figure of appendix 1 has the same number as that of chapter 1 with the default pattern, two open acceptance boxes in 038.

In the evidence, `m.md` is the only content file, and `pgm.yml` has only `name: d`, `language: en` and `content: [m.md]`, unless stated otherwise.

## A findings

### A1. A content file that is not UTF-8 is printed as replacement characters
- Where: `internal/project/content.go:62` (`readFile`). Only front matter and scaffold values are checked for UTF-8.
- What: a file saved as Windows-1251 (likely for Bulgarian authors), Latin-1 or UTF-16 loses its non-ASCII text. `pgm check` passes too.
- Evidence: `m.md` = a heading with a Cyrillic word, in cp1251; `pgm build` -> no message, exit 0; `pdftotext` -> `1. ��������`
- Fix: check `utf8.Valid` after reading a content file, and report an error with the line of the first bad byte and the hint "save the file as UTF-8".

### A2. A long word in a table cell is printed over the neighbouring cells
- Where: `pm-draw-table`, `assets/typst/pgm.typ:514` (all columns get equal treatment, no width check).
- What: words that do not fit their column overprint the next cells, and the last column runs out of the table. Neither the design nor the user docs mention it.
- Evidence: a table with 6 columns, headers such as `MeasuredValueMillimetres | StandardDeviation | InstrumentIdentifier`; exit 0, no message; `pdftotext -bbox` -> the first is at x 152..289, the second starts at x 227
- Fix: allow breaks inside words that are wider than the cell, or document the limit; the owner decides whether to warn (Typst has no user warnings, D-19).

### A3. A wide display equation is printed over its own number
- Where: `pm-equation`, `assets/typst/pgm.typ:350` and `:908`.
- What: an equation wider than the text column overlaps its number and leaves the column on both sides. It happens easily with two columns. Not documented.
- Evidence: `layout: { columns: 2 }`, a quadratic formula plus a power series on one line, `{#eq:a}`; exit 0; in the rendered page `(0.1)` stands on top of `x_0)^k`
- Fix: document in `math.md` that long equations must be split with `\`, and put the number on its own line when equation and number do not fit.

### A4. A config file with a slightly wrong name is ignored
- Where: `internal/cli/check.go:295` and `:304` (`exists(layout.yml)`, `exists(styles.yml)`); the locale file is looked up the same way.
- What: with `layout.yaml`, `styles.yaml`, `style.yml` or `locales/en.yaml`, all settings of the file are lost without a message.
- Evidence: `layout.yaml` with `page: { size: a5 }` -> exit 0, `pdfinfo` -> `595.276 x 841.89 pts (A4)`; `locales/en.yaml` with `contents: "MYTOC"` -> the title is still `Contents`
- Fix: warn about `*.yaml` and near-miss names of `layout.yml`, `styles.yml` and `locales/<lang>.yml`, with "did you mean".

### A5. Attributes on headings, equations and code blocks are dropped without a message
- Where: `internal/emit/emit.go:436`, `internal/emit/math.go:18` (only `-` and `#id` are read); `docs/design/03-source-format.md:133` and `:344`.
- What: figures, table captions and divs report attributes that they do not accept; headings and display math do not. Text after the language of a code block is dropped too.
- Evidence: `# U {color=red width=3}`, `$$ x $$ {.big size=3}` and `` ```python {.numberLines} title="x.py" `` -> exit 0, no message, no effect
- Fix: reject `.class` and `key=value` on headings and display math as for figures, warn about extra text in the info string, and state it in doc 03.

### A6. A project without content builds a blank PDF
- Where: `internal/project/project.go:81` (`Load`); `docs/design/04-config-and-styles.md` has no rule.
- What: a missing `content` key, `content: []`, an empty `pgm.yml` or an empty content file give a page with only a page number.
- Evidence: empty `pgm.yml` next to a filled `m.md` -> `pgm check` and `pgm build` exit 0, no message; the PDF has one page with the text `1`
- Fix: make missing or empty `content` an error at the key, and an empty content file a warning.

### A7. A character that no font has is printed as an empty box
- Where: `docs/design/10-fonts-and-i18n.md:6` and `:22` cover only a missing family, not a missing glyph.
- What: with `fonts.ignore_system: true`, which doc 10 recommends for reproducible builds, characters outside the project fonts become boxes. There is an error only with `output.pdf_standard`.
- Evidence: `see 𒀀 and 漢字 end` with `ignore_system: true` -> exit 0, no message; the rendered page shows three crossed boxes
- Fix: report characters that no available font covers (`W-FONT-GLYPH`), or document the limit in doc 10 and `fonts-and-language.md`.

### A8. A long word or address runs out of the text area and off the page
- Where: paragraphs (`pm-p`, `assets/typst/pgm.typ`). Doc 03 states this limit only for words in code.
- What: a hash, a file name or a long part of a web address is not broken; its end is lost at the page edge.
- Evidence: `x https://example.org/abcdefghij...` (one long path segment) -> exit 0, no message; `pdftotext -bbox` -> xMax 597.8 on a page 595.3 wide
- Fix: insert break opportunities in words longer than the line, or extend the known limit in doc 03 and tell authors in `source-syntax.md`.

## B findings

### B1. Typographic quotes are "future work" in the requirements, but they are implemented
- Where: R-I18N-3 (`docs/requirements/requirements.en.md:136`, same line in BG), FW-02 (`future-work.en.md:8`), D-07 (`00-overview.md:32`), `10-fonts-and-i18n.md:54`.
- What: `text.smart_quotes: true` works, is tested (`TestIntegrationSmartQuotes`) and is described in docs 04, 06, 08 and in the user docs. The code is right.
- Fix: say "straight by default, typographic with `text.smart_quotes: true`" in R-I18N-3 (EN and BG), D-07 and doc 10, and remove FW-02.

### B2. R-STR-3 asks for cross references to paragraphs; the design has none
- Where: `docs/requirements/requirements.en.md:81` and BG `:81`, against the label kinds `sec app eq fig tbl sch` in `05-numbering-and-lists.md:57`.
- What: a paragraph cannot have a label, and no document says that this part of a MUST is left out. "Paragraphs" may mean numbered sections (`§`).
- Fix: owner decides; most likely change the wording to "chapters, sections, ..." in both languages.

### B3. The user docs do not say that a tall `keep_together` block loses text
- Where: `docs/user/en/configuration.md:188` and `docs/user/bg/configuration.md:188`, against the Open point in `docs/design/06-page-layout.md:134`.
- What: doc 06 records the loss as a known limit, but the author reads only "is not split between two pages". The design is right, the user docs are incomplete.
- Evidence: a div with `keep_together: true` and 90 short paragraphs -> exit 0, no message; `line 89` is not in the PDF
- Fix: add a sentence to both files: the block must fit on one page, otherwise its end is lost.

### B4. Errors in the encoding of the `.bib` file point to the wrong place
- Where: R-TOOL-2 (errors point to the source file and line), against the diagnostics of `pgm build`; `internal/project/content.go:62`.
- What: the message names the line of the citation and a generated file, not the author's `r.bib`. `pgm check` finds nothing. The requirement is right.
- Evidence: `r.bib` in cp1251 -> `m.md:3: error E-TYPST-COMPILE: failed to convert to string (file is not valid UTF-8 in build/bibliography.bib:1:1)`
- Fix: use the UTF-8 check of A1 for the bibliography too.

### B5. Negative `padding`, `border.width` and `tab_size` are accepted
- Where: `internal/config/negative.go:11` (`nonNegativeKeys`) and `docs/design/04-config-and-styles.md`.
- What: spacing, `line_gap`, margins and layout lengths give `E-CFG-NEGATIVE`; these three do not, and doc 04 has no rule for them. Text then prints across its own frame.
- Evidence: `code: { padding: -10pt, border: { width: -3pt }, tab_size: -5pt }` -> `pgm check` exit 0
- Fix: owner decides; suggested: add the three keys to the list and to doc 04, together with the open follow-up on `font.size`.

### B6. The key `text.edge_probe_extra` is not in the user docs
- Where: `docs/design/04-config-and-styles.md:47` and the schema, against `docs/user/{en,bg}/configuration.md`.
- What: it is the only configuration key that the user docs do not mention. Authors need it when unusual characters overlap at a gap of 0pt.
- Fix: add a row to the `pgm.yml` table in both languages, or say in doc 04 that the key is left out on purpose.

### B7. Two "hooks already reserved" for future work do not exist
- Where: `docs/requirements/future-work.en.md:9-10` and BG, against `internal/config/schema.go`.
- What: FW-04 says that the style properties for widows and orphans are reserved by name, but no such name is in the code or in doc 04. For FW-03 no `inner`/`outer` margin is reserved either. (`{pagebreak odd}` is reserved correctly.)
- Evidence: `body: { widows: 2 }` -> `error E-CFG-UNKNOWN-KEY: unknown key "widows" in styles.body`
- Fix: change the hook text to "unknown keys are errors, so the names can be added later".

## C findings

1. Pass 1: 60 of the 72 `R-*` IDs are never named one by one in `docs/design/` (some are covered by a range such as `R-NUM-1..10`); the content is covered, but a trace table is missing.
2. Pass 1: FW-03 still lists "running head by chapter" as future work, but `{chapter}` is in v1 (D-22).
3. Pass 2: `TestINV_I18N_1` checks only that a missing key is an error, not that no visible label is hard-coded in Go or Typst.
4. Pass 3: `internal/typst/verify.go:27` takes the second word of any output as the version, so `--typst-path /bin/ls --allow-typst-mismatch` passes the check and fails later with "unrecognized option '--root'".
5. Pass 5: `docs/design/00-overview.md:37-38` has D-13 before D-12.
6. Pass 5: `docs/README.md:25-26` is out of date ("take the first task that is `todo`", "appear as task 037 is done").
7. Pass 5: `docs/README.md:17` and `docs/design/02-repository-structure.md:17` list four slash commands; `followups`, `gitmsg` and `gittaskmsg` are missing.
8. Pass 5: the invariants index in doc 00 leaves out `INV-ARCH-*` (doc 01) and `INV-I18N-*` (doc 10).
9. Pass 5: doc 10 does not say that the locale words `chapter`, `abstract` and `keywords` are never printed; the user docs do.
10. Pass 6: a misspelled field name in the `.bib` file (`tilte`, `yaer`) is dropped without a message, and the entry prints as "[no date]".
11. Pass 6: a very large `layout.indent_step` (120mm) moves level-3 headings and their text off the page without a message; the width check of D-64 does not count offsets.
12. Pass 6: a paragraph that starts with `2024. Was good` becomes the list item `2024)` (CommonMark rule); the user docs do not warn about it.
13. Pass 6: the same file twice in `content` is printed twice without a warning.
14. Pass 6: `family: "Arial, Times"` gives only `W-FONT-MISSING`; the hint does not say that a style takes one family.

## What was checked, and how

### Pass 1
- IDs and priorities: `grep -oE '^\| R-[A-Z0-9]+-[0-9]+' docs/requirements/requirements.{en,bg}.md`, then `diff` -> 72 IDs, equal in both files. The priorities are MUST, SHOULD and MAY; there is no COULD.
- Design coverage: `grep` for each ID in `docs/design/`, then a comparison of content by reading.

### Pass 2
- The coverage in backlog 038 lists exactly all MUST IDs, and all 95 cited tests exist.
- `go vet ./...` and `go test -count=1 -v ./...`: 1000 top-level tests pass, none fails. Three skips: a helper process, a case for case-insensitive file systems, one sub-case of `TestEmphasis`. No test with real Typst was skipped.
- `grep -rhoE '^func TestINV_\w+' internal`: every `INV-*` has a test, except INV-ARCH-2.
- A script checked 233 differently named cited and `TestINV_*` tests: each one asserts something, itself or through a helper. About 45 bodies were read; all of them assert the behaviour, except C3.

### Pass 3
- Codes: `grep -rhoE '\b[EW]-[A-Z0-9]+(-[A-Z0-9]+)+\b'` over code, docs and tests, then `comm`: the 72 codes in the code are the 72 codes in `docs/design/`, and each is named in a test, by its text or its constant.
- Keys: YAML tags in `internal/config/schema.go` against docs 04-07 and the user docs. Defaults: base templates against docs 04-06. Ranges: 30 wrong or limit values with `pgm check`; all gave the documented result.
- CLI: `--help` of every command against doc 09 and both `cli.md` files, and 14 usage and environment errors with their exit codes. All match.

### Pass 4
All 17 behaviours match the docs. Each input was built with `pgm build` and read with `pdftotext -layout`, `-bbox`, or in `build/body.typ`. Noto Serif was used.

| # | Rule | Input | Result |
|---|---|---|---|
| 1 | INV-NUM-1/2, D-35 | two chapters, one heading `{-}`, equations | 1.1, unnumbered, (1.2), 1.2, (2.1): matches |
| 2 | INV-NUM-3, D-50 | `{appendix}`, pattern `{n:alpha_upper}`, figure | "Appendix A", A.1., "Figure A.1": matches |
| 3 | INV-NUM-11/12, D-36 | list, text, `{continue}`, list; a list in a quote | 1) 2) 3); the quote counts on its own: matches |
| 4 | bullets (doc 05) | four nested levels | full circle, empty circle, dash, full circle: matches |
| 5 | D-50, D-55 | captions, `{-}`, `{lof}`, `{lot}`, a scheme | numbers right, scheme not in the list of figures: matches |
| 6 | INV-PAGE-3/4, D-22 | `{pages}` roman, then arabic, header `{chapter}` | numbers, totals and chapter names right: matches |
| 7 | INV-PAGE-4 | title page that counts | the next page is 2: matches |
| 8 | INV-PAGE-1/7, D-49 | `{layout wide}`, two columns, `{colbreak}` | page sizes and columns right: matches |
| 9 | D-59 | footnotes in text and in a heading, `{toc}` | note on the page of its marker, not in the TOC: matches |
| 10 | D-57 | three citations, `language: bg` | numbered by first citation, title in Bulgarian: matches |
| 11 | D-56 | `[term]{.idx}` on several pages | order and page numbers right: matches |
| 12 | D-61 | nested block quotes | one `indent_step` per level: matches |
| 13 | D-45 | `toc: { depth: 2, leader: none }` | two levels, no dots: matches |
| 14 | INV-NUM-13, D-46 | a heading deeper than `heading.levels` | `E-NUM-LEVEL` at the heading: matches |
| 15 | INV-STY-6, D-18 | body and h1 with different spacing values | gaps of 6, 22, 10, 6, 3, 16pt, each the documented sum: matches |
| 16 | equation in a list (doc 05) | an equation as first block of an item | marker alone on its line, then the equation: matches |
| 17 | INV-NUM-7/8 | long headings, items 9 and 10 with long text, a sublist | later lines start at the x of the text (34.8pt in both items; sublist 42.9pt): matches |

### Pass 5
- Script over the backlog: 63 table rows and 63 files, equal titles and Depends-on; D-01..D-69 unique without gaps; all relative links resolve.
- EN and BG user docs have the same headings and code blocks.
- `grep -rniE 'not supported yet|not yet|task [0-9]{3} will|E-EMIT-UNSUPPORTED|TODO'`: only C6 and C9 are out of date; `E-EMIT-UNSUPPORTED` is left only for unknown node types.

### Pass 6
- About 130 small projects with mistakes of an author: typos in directives, keys and labels, wrong values, missing and empty files, encodings, unusual characters. Most give a clear error with a position and a hint.
- Random test: 2100 generated documents (nested lists, quotes, divs, tables, figures, notes, columns, page layouts), looking for every word in the PDF. Of 900 documents with `keep_together` blocks, 32 lost text, always inside such a block (B3). Of 1200 without them, 1198 kept every word and 2 stopped with a correct `E-SRC-DIV-KEY`.

## Not covered

- About 190 test bodies of pass 2 were checked only by the script. It cannot tell whether an assertion is strong enough. Of tests with the same name in several packages, it saw only one.
- For the codes, only the name in a test was checked, not that every place that produces the code is tested.
- The meaning of the BG user docs was not compared sentence by sentence with the EN docs.
- `pgm setup typst` with a real download, macOS, Windows, and PDF/A validation with veraPDF.
- The random test looks for missing words. It does not see overlapping text or a wrong order.
