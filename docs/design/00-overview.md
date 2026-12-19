# 00. Overview, decisions, assumptions

PageMaster turns a Markdown project plus YAML configuration into PDF through Typst. CLI name: `pgm` (short for PageMaster). Both names are working names; check availability before publishing.

Requirements: `../requirements/requirements.en.md` (IDs `R-*`). Deferred: `../requirements/future-work.en.md`.

## Pipeline

```text
*.md + pgm.yml + layout.yml + styles.yml + locales
        |  (Go)
   load + validate config  ->  resolved config (styles flattened, defaults applied)
   parse Markdown (+ extensions) -> Document IR (labels, refs, lists, math as opaque Typst)
   resolve + check (labels, refs, citations, {continue}, spacing gaps)
   emit Typst  -> build/*.typ + sourcemap.json
        |  (external, pinned)
   typst compile -> PDF        (diagnostics mapped back to .md lines)
```

Division of labour: **Go decides everything that is static** (configuration, inheritance, spacing gaps, structure, validation). **Typst does everything that is dynamic** (page breaking, counters, page numbers, TOC, references, bibliography).

## Decision log

| ID | Decision |
|---|---|
| D-01 | Go CLI + Typst as engine (no own layout engine). |
| D-02 | Math syntax is Typst. LaTeX converter later; in v1 math text passes through one emitter function (`internal/emit/math.go`), the place to add a converter. |
| D-03 | Style inheritance: single, `based_on`, flattened once at load. |
| D-04 | Go resolves config and computes inter-paragraph gaps; Typst never reads YAML. Go emits one generated Typst data file. |
| D-05 | Output is PDF only in v1. |
| D-06 | Linux + macOS required, Windows best effort. |
| D-07 | No hyphenation, straight quotes in v1; settings exist and are emitted explicitly. |
| D-08 | Source dialect: CommonMark + extensions (attributes, fenced divs, block directives, math, footnotes, pipe tables). Indented code blocks are disabled. |
| D-09 | Heading/equation/figure/table numbers use Typst counters with number-format functions generated from config. Fallback if spike fails: numbers computed in Go. |
| D-10 | All offsets are length units (pt, mm, em), never character counts. |
| D-11 | Typst is an external binary with a version pinned by the `pgm` release. |
| D-13 | New document projects are created only by `pgm init <type>` from embedded templates (doc 09, 11). |
| D-12 | Cross-reference syntax `{@label}`; citation syntax `[@key]`. |
| D-14 | Pinned Typst version is 0.15.1 (backlog 001). Fonts embedded in the Typst binary stay enabled as the last fallback. Typst diagnostics are read from the human format with `--color never` (doc 08). |
| D-15 | No OpenType feature control in v1: `pgm` passes only `lang`; styles cannot set Typst `stylistic-set` or other OpenType features. Fonts with Bulgarian forms only in a stylistic set (FreeSerif, IBM Plex Sans) give Russian forms; documentation recommends fonts with Bulgarian forms in `locl` (doc 10). May be revisited through a new backlog task. |
| D-16 | `pgm.typ` never sets Typst `fallback: false`. Reason: backlog 001 showed text in a missing family is dropped silently with `fallback: false` (`spike/001-environment/out/font-path-compile.log`, pdftotext output) (doc 10). |

## Assumptions to verify with the first real documents

| ID | Assumption |
|---|---|
| A-01 | The numbered-structure example in the requirements (R-NUM, section 4) describes Markdown headings (`#` = level 1) and nested lists; both follow the same layout rule. |
| A-02 | Body paragraphs under a numbered heading/point are indented to that item's level offset (config `layout.scope_indent: true`). Switchable. |
| A-03 | Hanging indent aligns continuation lines to the text start of the first line. |
| A-04 | Numbering patterns express flat vs hierarchical headings; there is no separate "mode" switch. |

## Invariants index

Every invariant has an ID `INV-<AREA>-<n>`; tests are named after the ID.

- Source format: doc 03 (`INV-SRC-*`)
- Config and styles: doc 04 (`INV-CFG-*`, `INV-STY-*`)
- Numbering and lists: doc 05 (`INV-NUM-*`)
- Page layout: doc 06 (`INV-PAGE-*`)
- Math, refs, bibliography: doc 07 (`INV-REF-*`)
- Backend: doc 08 (`INV-BE-*`)

## Design documents

This directory describes what the system is: architecture, rules, invariants. It is not a task list. Tasks are in `../implementation/`, user guides in `../user/`, see `../README.md`.

| # | File | Content |
|---|---|---|
| 00 | overview | decisions, assumptions, invariants index |
| 01 | architecture | packages, data flow, error policy |
| 02 | repository-structure | annotated structure of the code repository |
| 03 | source-format | Markdown dialect, directives, labels |
| 04 | config-and-styles | YAML schema, style model, spacing |
| 05 | numbering-and-lists | numbering patterns, list layout, `{continue}` |
| 06 | page-layout | page, header/footer, sections, boxes, TOC |
| 07 | math-refs-bibliography | math, references, bibliography |
| 08 | typst-backend | emission, Typst library, running Typst |
| 09 | cli | commands, errors, exit codes |
| 10 | fonts-and-i18n | fonts, locales, language |
| 11 | project-layout | structure of a document project, templates, `pgm init` |
| 12 | testing | test strategy |
| 13 | conventions | code conventions |
