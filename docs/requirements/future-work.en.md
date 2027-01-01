# PageMaster: Future Work (English)

Everything below is deliberately NOT in v1. The architecture must not block any of it (hooks noted where relevant).

| ID | Item | Hook already reserved |
|---|---|---|
| FW-01 | Syllable hyphenation | config `text.hyphenation: false` |
| FW-03 | Book print layout: odd/even pages, inner/outer margins, chapters starting on odd pages | directive `{pagebreak odd}` reserved; unknown keys are errors, so the margin names `inner`/`outer` can be added later |
| FW-04 | Extended pagination: widows/orphans | unknown keys are errors, so the names of the style properties can be added later |
| FW-05 | Tests and exams module: variants A/B from one source, answer fields and lines, scoring, answer key | fenced-div classes and styles are extensible |
| FW-06 | LaTeX to Typst math converter | single emitter function `internal/emit/math.go` |
| FW-07 | DOCX export (first try: Pandoc from the same Markdown; or own writer from the IR) | IR is renderer-independent |
| FW-08 | HTML export | same |
| FW-09 | `watch` mode with incremental compilation | build is a pure function of project files |
| FW-10 | PDF/A and PDF/UA output. Facts from spike task 004: pinned Typst supports `--pdf-standard` 1.4, 1.5, 1.6, 1.7, 2.0, a-1b, a-1a, a-2b, a-2u, a-2a, a-3b, a-3u, a-3a, a-4, a-4f, a-4e, ua-1 (comma-separated combinations allowed); default output is already tagged PDF 1.7 with `/Lang`; the b/u levels and a-4/a-4f/a-4e compile as-is; a-1a/a-2a/a-3a and ua-1 need alt text for every equation and figure, ua-1 also needs a document title and cannot be combined with PDF 2.0; PDF/A conformance for the five values that v1 allows was checked with veraPDF (task 038); the strict levels a-1a/a-2a/a-3a and ua-1 were not checked. Decided: v1 offers `output.pdf_standard` with a-2b, a-2u, a-3b, a-3u, a-4 (default `null` = plain PDF; R-OUT-2). The strict levels a-1a, a-2a, a-3a and the accessible level ua-1 stay here until the Markdown has a way to give alt text for formulas and images. The lists of figures and tables have no list structure in the tagged PDF (plain `P` with `Link`; the table of contents has `TOC` and `TOCI`) | `output.pdf_standard` accepts more values later |
| FW-11 | Advanced bibliography: CSL styles shipped with `pgm` (v1 has the built-in Typst styles and the user's own CSL files), Cyrillic sorting guarantees (user CSL files that sort on a name variable do not get Bulgarian order; sorting through a macro does), Hayagriva and CSL-JSON input, national standards (no built-in Bulgarian style), fixes for Bulgarian locale defects found in spike task 004 ("Doctoral dissertation" not translated, ieee month "Яну", apa "(2015,)", chicago stray conference text, iso-690 literal `\url{..}`) | bibliography settings are data, not code |
| FW-12 | Per-paragraph property overrides on top of a style | not allowed in v1 (R-STY-5) |
| FW-13 | Named/alternating lists | rejected for now; `{continue}` only |
| FW-14 | Full Windows support | no platform-specific code outside `internal/typst` and `internal/fonts` |
| FW-15 | Plugin mechanism for custom blocks/directives | directive and div registries are tables in code |
| FW-16 | Extend the text-edge probe automatically from the characters of the document | config `text.edge_probe_extra` (appended to the built-in probe); users add characters by hand in v1 (doc 04) |
| FW-17 | Hyperlinks and autolinks in PDF | link and autolink parsing is disabled in v1; their source stays literal text (doc 03, D-29) |
| FW-18 | Figures, tables and equations that span all columns | only as floats at the top or bottom (doc 06 INV-PAGE-7, backlog 004) |
| FW-19 | Index: entry text different from the printed text (inflected forms), sub-entries, "see" references, page ranges, letter headings, code and math in terms, collation of accented letters | the attribute set of `[term]{.idx}` accepts only `.idx`, so new keys can be added |
| FW-20 | Presentations: speaker notes, PPTX output, dark themes, divider slides with a centred title. The basic template exists: `pgm init presentation` creates slides as a PDF (doc 11, D-77) | IR is renderer-independent; fenced-div classes and styles are extensible; unknown keys are errors, so new keys can be added later |
