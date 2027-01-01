# PageMaster: Requirements (English)

Bulgarian version: `requirements.bg.md` (must stay in sync; IDs are identical).
Deferred items: `future-work.en.md`.

## 1. Purpose and scope

PageMaster is a typesetting system for documents, books and presentations, organised as a code base: plain-text sources plus configuration are compiled and rendered to PDF by command-line tools.

Rationale: office editors are clumsy for formula-heavy documents and need too much clicking. The goal is NOT an office suite, but easy production of:

- scientific papers;
- books and monographs;
- presentations (slides as a PDF);
- teaching materials (tests and exams are deferred, see future work).

Priorities used below: MUST, SHOULD (planned, may slip), MAY (optional).

## 2. General

| ID | Requirement | Pri |
|---|---|---|
| R-GEN-1 | Project is a code base; build = compile + render. | MUST |
| R-GEN-2 | Layout is separated from content. | MUST |
| R-GEN-3 | Simple, flexible, extensible system. | MUST |
| R-GEN-4 | Command-line tools. | MUST |
| R-GEN-5 | Source content is Markdown (dialect in design doc 03). | MUST |
| R-GEN-6 | Linux and macOS are supported (amd64 and arm64). Windows is not supported; WSL can be used. | MUST |
| R-GEN-7 | Implementation: Go CLI + Typst as layout engine + YAML configuration. | MUST |
| R-GEN-8 | The file structure of a document project (article, book, presentation) is created by the CLI with an argument (`init <type>`), from embedded templates, and builds without edits. A local template can be used too. | MUST |

## 3. Page layout

| ID | Requirement | Pri |
|---|---|---|
| R-PAGE-1 | Page size (named sizes and custom). | MUST |
| R-PAGE-2 | Margins on all four sides. | MUST |
| R-PAGE-3 | Headers and footers with placeholders (page number, title, current chapter, ...). | MUST |
| R-PAGE-4 | Page numbers in configurable formats (arabic, roman). | MUST |
| R-PAGE-5 | Explicit page break via directive `{pagebreak}`. | MUST |
| R-PAGE-6 | Title page as a named block; its vertical alignment comes from its style. | MUST |
| R-PAGE-7 | Sections with different page numbering (e.g. roman for front matter, arabic for body), restart supported. | MUST |
| R-PAGE-8 | Named page layouts (e.g. landscape) switched by directive. | SHOULD |
| R-PAGE-9 | Multi-column layout (papers). | SHOULD |
| R-PAGE-10 | Page-break control through styles: keep with next, keep together. No extra Markdown syntax. | SHOULD |

## 4. Numbering and lists

Number parts are separated by spaces in formats, not commas (example formats below show the pattern).

| ID | Requirement | Pri |
|---|---|---|
| R-NUM-1 | Heading numbering without hierarchy: `I. II. III.` or `1. 2. 3.` | MUST |
| R-NUM-2 | Heading numbering with hierarchy: `1.` / `1.1.` / `1.1.1.` | MUST |
| R-NUM-3 | Equations: `1 2 3` or `1.1 1.2` (first part = chapter), optional enclosure by any symbol: `()`, `[]`, ... | MUST |
| R-NUM-4 | Figures, tables, schemes: like equations, plus an optional caption. | MUST |
| R-NUM-5 | Appendices: `1 2 3`. | MUST |
| R-NUM-6 | Numbered points `1) 2) 3)`; text between points does not break numbering (directive `{continue}`). | MUST |
| R-NUM-7 | Bullet lists with hierarchy: filled dot, hollow dot, dash. | MUST |
| R-NUM-8 | Offsets of lower levels are fixed, unconditional, configured globally for the whole project. Level 1 of headings has no indent. | MUST |
| R-NUM-9 | Rendering depends only on level and configuration, never on source whitespace. Applies to all numberings and bullets, in monospace and proportional fonts. | MUST |
| R-NUM-10 | Long items use a hanging indent: continuation lines align with the text, not the number. Consistent and predictable. Exception: headings, table of contents entries and entries of the lists of figures and tables aligned center or right have no hanging indent. | MUST |

Normative rendering example (schematic; real offsets are length units from configuration). Both source variants (indented or not) must render this way:

```text
1. First point
	Text under first point; may start with a tab (tab optional).
Text continues here.
  1.1. First sub-point
  Text under the first sub-point.
2. Second point
Text under second point.
```

## 5. Document structure

| ID | Requirement | Pri |
|---|---|---|
| R-STR-1 | Table of contents. | MUST |
| R-STR-2 | Bibliography (BibTeX input, one or two citation styles at start). | MUST |
| R-STR-3 | Cross references to chapters, sections, appendices, equations, figures and tables with dynamic numbering resolved at render time. | MUST |
| R-STR-4 | Footnotes. | MUST |
| R-STR-5 | Lists of figures and tables. | SHOULD |
| R-STR-6 | Alphabetical index. | SHOULD |
| R-STR-7 | Title page, abstract, keywords. | MUST |
| R-STR-8 | Images. | MUST |
| R-STR-9 | Code blocks with syntax highlighting. | SHOULD |
| R-STR-10 | Tables. | MUST |

## 6. Text styles

| ID | Requirement | Pri |
|---|---|---|
| R-STY-1 | Style properties: font, size, text colour, background colour, bold/italic/underline, horizontal alignment (left, center, right, justify), vertical alignment (top, center, bottom), spacing, tab size. | MUST |
| R-STY-2 | Spacing between adjacent blocks (paragraphs, headings, figures, tables, equations, boxes) is the SUM of the first block's "after" and the second's "before". Each is defined separately for "same style neighbour" and "other style neighbour". Missing value = 0. Spacing between lines inside a paragraph is a separate style property (`line_gap`) and is never added to the spacing between blocks. | MUST |
| R-STY-3 | Negative spacing values are forbidden. | MUST |
| R-STY-4 | Single inheritance: `based_on: <style>`; unspecified properties are taken from the parent. No multiple inheritance, no contextual cascade. | MUST |
| R-STY-5 | No ad-hoc overrides of font/colour/etc. on top of a style at this stage; only whole styles. | MUST |
| R-STY-6 | Vertical alignment applies only to table cells, boxes and the title page. | MUST |
| R-STY-7 | Templates built from the layout features above can be created and reused. | MUST |

## 7. Math

| ID | Requirement | Pri |
|---|---|---|
| R-MATH-1 | `$...$` inline, no numbering. | MUST |
| R-MATH-2 | `$$...$$` on its own line, centred and numbered automatically per configuration. | MUST |
| R-MATH-3 | Label is optional: `{#eq:name}`; unlabelled formulas are still numbered. | MUST |
| R-MATH-4 | `{-}` after a display formula suppresses its number. | MUST |
| R-MATH-5 | Formula syntax is Typst. LaTeX converter is future work, isolated in one module. | MUST |

## 8. Output

| ID | Requirement | Pri |
|---|---|---|
| R-OUT-1 | PDF that opens everywhere, fonts embedded. | MUST |
| R-OUT-2 | Optional PDF/A output: config `output.pdf_standard` is `null` (default, plain PDF) or one of `a-2b`, `a-2u`, `a-3b`, `a-3u`, `a-4`; any other value is a config error. The strict levels `a-1a`, `a-2a`, `a-3a` and the accessible level `ua-1` are future work (FW-10). | SHOULD |
| R-OUT-3 | Other formats (DOCX, HTML): future work. | MAY |

## 9. Tooling and quality

| ID | Requirement | Pri |
|---|---|---|
| R-TOOL-1 | Pinned engine (Typst) version for reproducible output. | MUST |
| R-TOOL-2 | Errors point to source file and line. | MUST |
| R-TOOL-3 | Configuration validated against a schema; unknown keys are errors. | MUST |
| R-TOOL-4 | Broken references and duplicate labels detected before rendering. | MUST |
| R-TOOL-5 | Full rebuild each time is acceptable; `watch` mode is optional. | MAY |

## 10. Language and fonts

| ID | Requirement | Pri |
|---|---|---|
| R-I18N-1 | Localised labels ("Chapter", "Figure", "Table", "Appendix", ...) live in separate, easily maintained locale files. | MUST |
| R-I18N-2 | Document language is configurable and passed to the engine (Bulgarian letter forms via `lang: bg`). | MUST |
| R-I18N-3 | Standard straight quotes by default; typographic quotes with `text.smart_quotes: true`. | MUST |
| R-I18N-4 | No hyphenation in v1; setting reserved. | MUST |
| R-I18N-5 | Font selection is configurable and works on each platform; fonts can be bundled with a project. | MUST |

## 11. Deliverables of the design phase

| ID | Requirement | Pri |
|---|---|---|
| R-DEL-1 | Requirements in Bulgarian and English (separate files) plus a future-work document. | MUST |
| R-DEL-2 | Numbered design files with design, invariants, implementation guidance. | MUST |
| R-DEL-3 | Technical README. | MUST |
| R-DEL-4 | Short instructions for Claude Code (`CLAUDE.md`) and agents defined as Claude Code subagents that use the design docs. | MUST |
| R-DEL-5 | Implementation backlog: separate numbered tasks in implementation order, each relatively independent and testable on its own. | MUST |
| R-DEL-6 | Language rule: design and technical docs, agent instructions, code comments in English. | MUST |
| R-DEL-7 | Annotated description of the code repository structure. | MUST |
| R-DEL-8 | Documentation is separated by purpose: requirements, design, user documentation, implementation backlog; agents are defined apart from documentation. | MUST |
| R-DEL-9 | User documentation in Bulgarian and English with identical structure; templates provided. | MUST |
