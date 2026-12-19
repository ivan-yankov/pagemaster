# PageMaster: Future Work (English)

Everything below is deliberately NOT in v1. The architecture must not block any of it (hooks noted where relevant).

| ID | Item | Hook already reserved |
|---|---|---|
| FW-01 | Syllable hyphenation | config `text.hyphenation: off` |
| FW-02 | Typographic quotes (e.g. Bulgarian low-high quotes) | config `text.smart_quotes: false` |
| FW-03 | Book print layout: odd/even pages, inner/outer margins, running head by chapter, chapters starting on odd pages | directive `{pagebreak odd}` reserved; margins schema allows `inner`/`outer` later |
| FW-04 | Extended pagination: widows/orphans, long tables across pages with repeated header rows | style properties reserved by name |
| FW-05 | Tests and exams module: variants A/B from one source, answer fields and lines, scoring, answer key | fenced-div classes and styles are extensible |
| FW-06 | LaTeX to Typst math converter | single emitter function `internal/emit/math.go` |
| FW-07 | DOCX export (first try: Pandoc from the same Markdown; or own writer from the IR) | IR is renderer-independent |
| FW-08 | HTML export | same |
| FW-09 | `watch` mode with incremental compilation | build is a pure function of project files |
| FW-10 | PDF/A and tagged PDF if spike task 004 says "not yet" | `output.pdf_standard` config reserved |
| FW-11 | Advanced bibliography: more CSL styles, Cyrillic sorting guarantees, Hayagriva and CSL-JSON input, national standards | bibliography settings are data, not code |
| FW-12 | Per-paragraph property overrides on top of a style | not allowed in v1 (R-STY-5) |
| FW-13 | Named/alternating lists | rejected for now; `{continue}` only |
| FW-14 | Full Windows support (v1 is best effort) | no platform-specific code outside `internal/typst` and `internal/fonts` |
| FW-15 | Plugin mechanism for custom blocks/directives | directive and div registries are tables in code |
| FW-16 | Extend the text-edge probe automatically from the characters of the document | config `text.edge_probe_extra` (appended to the built-in probe); users add characters by hand in v1 (doc 04) |
