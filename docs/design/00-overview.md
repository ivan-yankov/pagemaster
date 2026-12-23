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
| D-08 | Source dialect: CommonMark + extensions (attributes, fenced divs, block directives, math, footnotes, pipe tables). Indented code blocks are disabled. Thematic breaks, setext headings, HTML, links, autolinks and link reference definitions are disabled (doc 03). |
| D-09 | Heading/equation/figure/table numbers use Typst counters with number-format functions generated from config. Fallback if spike fails: numbers computed in Go. |
| D-10 | All offsets are length units (pt, mm, em), never character counts. |
| D-11 | Typst is an external binary with a version pinned by the `pgm` release. |
| D-13 | New document projects are created only by `pgm init <type>` from embedded templates (doc 09, 11). |
| D-12 | Cross-reference syntax `{@label}`; citation syntax `[@key]`. |
| D-14 | Pinned Typst version is 0.15.1 (backlog 001). Fonts embedded in the Typst binary stay enabled as the last fallback. Typst diagnostics are read from the human format with `--color never` (doc 08). |
| D-15 | No OpenType feature control in v1: `pgm` passes only `lang`; styles cannot set Typst `stylistic-set` or other OpenType features. Fonts with Bulgarian forms only in a stylistic set (FreeSerif, IBM Plex Sans) give Russian forms; documentation recommends fonts with Bulgarian forms in `locl` (doc 10). May be revisited through a new backlog task. |
| D-16 | `pgm.typ` never sets Typst `fallback: false`. Reason: backlog 001 showed text in a missing family is dropped silently with `fallback: false` (`spike/001-environment/out/font-path-compile.log`, pdftotext output) (doc 10). |
| D-17 | Go converts every configured length to absolute `pt` before emitting Typst (`em` in styles against the style's font size, `em` in `layout`/`numbering` against the `body` font size). Reason: backlog 003 showed that Typst resolves `em` against the local font size, so `1.2em` inside a 16pt heading is 19.2pt instead of 13.2pt and heading and body offsets disagree (`spike/003-layout/out/s05-*.values.txt`). Refines D-10. |
| D-18 | Text edges are constant lengths measured per font family in Typst. For every font family used by a style, including the code font, `pgm.typ` measures the probe string (the built-in probe in `pgm.typ`, never replaced, followed by the user's `text.edge_probe_extra`, default `""`, whitespace ignored; doc 04) at 100pt twice (`top-edge: "bounds"`, `bottom-edge: "baseline"` for the top; `top-edge: "baseline"`, `bottom-edge: "bounds"` for the bottom), divides by 100pt and sets `top-edge: <top>em, bottom-edge: -<bottom>em` (both measured upwards from the baseline). Edges are never shared between families: the code style uses the edges of its own font. Line height is therefore constant for any content. No font file is parsed in Go. The gap between adjacent blocks is the plain sum `A.after + B.before` at every boundary, computed only in `style.Gap(a, b)` (doc 04); there is no hidden or automatic spacing rule (no `line_gap` at a boundary, no text/non-text split). Borders are drawn inside the block. `line_gap` is the clear space between line boxes (`par(leading:)`), never negative, base default `0.19em` (to be tuned visually in backlog 023). In the base template every box style with a border or background, including `code` (a box style), has padding of at least 2pt; `titlepage` is exempt because it has no visible neighbour. Reason: backlog 040 showed that with measured edges 0 of 1960 pairs (49 block pairs, 10 fonts, 9/11/14/24pt) overlap at gap 0, and line height is the same with and without tall glyphs (160 of 160 checks) (`spike/040-measured-edges/out/intrusion-table.txt`, `spike/040-measured-edges/out/checks.txt`, `spike/040-measured-edges/out/lineheight-<font>.checks.txt`); `line_gap` 0.19em keeps the Noto Serif pitch of 14.982pt at 11pt (`spike/040-measured-edges/out/lineheight-<font>.values.txt`). Backlog 039 showed that the plain sum, borders inside and code padding 2pt are needed (`spike/039-text-edges/out/summary.txt`). Known limitation: characters outside the probe (e.g. Vietnamese stacked diacritics, some symbols) can still overshoot the edges and overlap at gap 0; no warning is given; the user adds such characters to `text.edge_probe_extra` (doc 04; FW-16). Rejected: Typst `ascender`/`descender` edges (backlog 039), because 5 of 10 fonts still overlap at gap 0 (DejaVu Sans Mono, DejaVu Serif, FreeSerif, Gelasio, Fira Sans; backlog 040); code text with the body font's edges, because the code font draws above them (Crimson Text up to 2.6pt, backlog 040); default edges plus `B.line_gap` at text-to-text boundaries (backlog 003), because text-to-non-text boundaries still overlapped by up to 2.6pt and the rule was hidden from users; documenting the baseline-to-cap-height gap; parsing font files in Go. |
| D-19 | No warning when a list marker is wider than `marker_min_width`: the list level widens automatically (doc 05 INV-NUM-8) and the output stays correct. Reason: Typst 0.15.1 has no user-warning function; reporting it would need metadata marks plus a second Typst run (backlog 003). |
| D-20 | Each numbered heading places its title on its own: `number_x + max(min_width, measured number width + gap)`; headings of one level do not share a title start. Users get column-like alignment through `numbering.heading.min_width` (doc 05 INV-NUM-7). Reason: matches the layout built in backlog 003 (S0.5) and needs no document-wide lookup of all heading numbers. |
| D-21 | In the base template, for every ordered pair of built-in styles (A, B), `A.after + B.before` is greater than 0pt, using the same/other rule that applies to that pair, so no two adjacent blocks touch or overlap at the default configuration. Individual `before` or `after` values may be 0pt. At a configured gap of 0pt, touching with zero clearance is acceptable; overlapping is not (doc 04 Spacing model). |
| D-22 | `{chapter}` stays in v1. Value: the first level-1 heading that starts on the page, else the last one before the page, empty before the first; text without footnotes and without the number. The emitter writes `#metadata(..)<pm-chapter>` after each level-1 heading and the header queries it; the header never renders `heading.body` (doc 06). Reason: backlog 004 (S0.10) gave the expected header on all nine test pages with this rule (`spike/004-pagination/out/s10-headers.txt`); rendering `heading.body` took footnote number 1 for the header copy. |
| D-23 | YAML library: `go.yaml.in/yaml/v3`, the maintained continuation of `gopkg.in/yaml.v3` by the YAML organization (same API; `gopkg.in/yaml.v3` is archived). `internal/config` parses into `yaml.Node` and walks the tree itself, so it gets 1-based line/column for every key and value, reports unknown keys, wrong types, bad units and bad colours together instead of stopping at the first error, and rejects duplicate keys (doc 04, INV-CFG-1). Rejected: `github.com/goccy/go-yaml` (works, but a second API to learn with no gain over the node walk); struct decoding with `KnownFields(true)` (stops at the first error and gives no did-you-mean hint) (backlog 006). |
| D-24 | Style flattening (`based_on`, INV-STY-1..3) is implemented in `internal/config` and runs at the end of `config.Resolve`, after the layer merge (base < template < project), so INV-CFG-2 holds on return. `internal/style` contains only `Gap()` and may import `config`; `config` never imports `style`. Base `styles.yml` defines every property of `body` explicitly; every other built-in style sets only the properties that differ from its parent, so a project change to `body` reaches every style that does not override it. Merge never fills a non-root style from defaults; only flattening does. Reason: doc 01 puts flattening inside `config.Resolve`; putting it in `style` would create an import cycle (backlog 007). |
| D-25 | Every style except `body` must declare `based_on`; there is no implicit parent. A style without `based_on`, and `body` with `based_on`, are `E-CFG-PARENT` errors (doc 04 INV-STY-1). The check runs after the layer merge, so a project override of a built-in style inherits the key from the base template and need not repeat it. Owner decision (backlog 008); rejected: implicit `based_on: body` for styles without the key. |
| D-26 | Box properties (`border.width`, `padding`, `valign`) have no built-in defaults. A box style gets them from its own declaration or its `based_on` chain; a box style missing any of them after flattening is `E-CFG-BOX`. Flattening clears box properties that do not apply to the child's resolved kind (`valign` also applies to `table_cell`/`table_header`), so a paragraph style based on `code` has none and passes none on. Declaring `border` or `padding` on a non-box style is `E-CFG-BOX`; declaring `valign` on a non-box, non-cell style stays `E-CFG-VALIGN`. The check runs on the merged styles, so changing a built-in box style to `kind: paragraph` in a project is an error; define a new style based on it instead. INV-CFG-2 means every applicable property is set; non-applicable ones are unset. Base `table_cell` sets `valign: top` (doc 04 INV-STY-7..9). Reason: hidden Go defaults contradict "every behaviour visible in configuration" and D-24; rejecting inherited box properties would leave no fix but changing `based_on` (backlog 008). Owner decision (backlog 008); rejected: fixed box defaults applied after flattening; box properties on `body`; rejecting any non-box style whose chain contains a box. Refines D-24. |
| D-27 | Template names: a project-local `templates/<name>/` wins over a built-in template of the same name; `template: base` is rejected, because `base` is always loaded first and is not selectable (doc 11 Templates). Owner decision (backlog 010). |
| D-28 | Paths in `content` and `bibliography` may be relative (to the project directory) or absolute and are not restricted to the project directory in v1 (doc 11 Referenced paths). Owner decision (backlog 010). |
| D-29 | Markdown dialect gaps (backlog 012): (a) adjacent same-kind lists merge, and the marker character has no meaning (INV-SRC-4); (b) block markers are recognised at any indentation (INV-SRC-8); (c) the first-line-indent flag is set when a paragraph's leading whitespace ends in a TAB, independently of list containment (INV-SRC-2); (d) inline code spans are verbatim `ir.Code` nodes, emitted in backlog 031; (e) thematic breaks, HTML, links, autolinks and link reference definitions are disabled and stay literal text; images exist only as figures (backlog 017). Rejected: an error for mixed delimiters; an error for indented markers; "exactly one TAB". |
| D-30 | Fenced divs (backlog 014): a line starting with three or more colons is always a div fence or an error, never text; fence lengths need not match; fences follow INV-SRC-8; divs take only classes and `key=value` pairs (no `#id`, no `-`); a div cannot span content files (doc 03). Reason: a fence kept as text would silently change the structure. Rejected: malformed openers as literal text; Pandoc's `::: name` form; labels on divs. |
| D-31 | Block directives (backlog 015): a line holding only `{name args}` is always a directive or an error `E-SRC-DIRECTIVE`, never text (the directive ends at the matching brace as defined in doc 03, so `{layout a}}` is text); directives interrupt paragraphs and follow INV-SRC-8; `{pages}` requires both `format` and `start`; checks that need configuration or context are made in `resolve.Check`; `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` are allowed only at the top level of a content file. Reason: a directive kept as text, or an ignored argument, would silently change the document. Rejected: a separate code for arguments; default values for `{pages}`; requiring blank lines. |
| D-32 | Math capture (backlog 016): a line starting with `$$` is always display math or an error (`E-SRC-MATH-UNCLOSED`, `E-SRC-MATH-DELIMITER`, `E-SRC-MATH-SYNTAX`), never text; it interrupts paragraphs, follows INV-SRC-8 and ends at the next unescaped `$$`; a blank line inside is an error. Inline `$` that does not form math stays literal. Valid math never contains an unescaped `$`; an invalid display formula with one stays in the IR together with its error. Reason: Typst ends the formula at an unescaped `$` outside a string and prints the rest as text, sometimes without an error. Rejected: unclosed `$$` as text; blank lines as content; searching past a `$` that cannot close. |
| D-33 | Figures, tables, footnotes, citations, cross-references and raw Typst (backlog 017): their markers always form the element or an error, never text (INV-SRC-9), with one new error code per construct (`E-SRC-FIGURE`, `E-SRC-TABLE`, `E-SRC-FOOTNOTE`, `E-SRC-CITATION`, `E-SRC-RAW`); an invalid cross-reference uses the existing `E-SRC-LABEL-SYNTAX`. A figure is a whole line. Table rows start and end with a pipe, and ragged rows are errors. Footnote ids are local to a content file, and references and definitions match one to one. Reason: silent text or dropped cells would change the document unnoticed. Rejected: goldmark's table extension (splits cells at pipes in math, drops extra cells); goldmark's footnote extension (drops the position of definitions); tables without outer pipes; citation locators, multi-paragraph and repeated footnotes in v1 (may be added later). |
| D-34 | Front matter and multi-file content (backlog 018): `---` on line 1 of a content file always opens front matter or is an error `E-SRC-FRONT-MATTER`, never text; front matter is allowed only in the first file; scalars are kept as written; an unknown key is the warning `W-SRC-UNKNOWN-KEY`. Files are parsed separately and concatenated as blocks, so INV-SRC-4 merges lists across files, but a caption does not attach across files. Reason: a block kept as text would silently be printed in the document. Rejected: front matter in later files as text or a warning; `...` as closer; reuse of `E-CFG-*` codes; lists kept separate at file boundaries. |
| D-35 | An unnumbered heading (`{-}`) changes no counter: heading counters do not advance and `reset_on: h1` elements are not reset (doc 05 INV-NUM-1, INV-NUM-2). Reason: a reset without a new `{h1}` value repeats numbers, and Typst 0.15.1 does not step the counter for `numbering: none`. Rejected: resetting elements only; advancing the level-1 counter without showing it. |
| D-36 | Semantic checks (backlog 020): `{continue}` continues the last earlier ordered list with the same parent and no heading in between, and must stand directly before an ordered list; otherwise `E-NUM-CONTINUE`. Level-1 headings after `{appendix}` take only `app` labels, all other headings only `sec`. Duplicate labels are reported only by `internal/md`. Reason: one visible rule without level or depth comparison; an ignored directive would silently change the document. Rejected: continuing across deeper headings or different parent items (type the start number instead); ignoring a `{continue}` without a list; `sec` labels on appendices. |
| D-37 | The PDF date is constant: `pgm` always runs Typst with `--creation-timestamp 0` (doc 08), so the same input gives a byte-identical PDF (INV-ARCH-1). The PDF metadata shows 1970-01-01; it is not the document date, which is the `date` text of the author. Reason: backlog 021 showed that Typst 0.15.1 otherwise writes the current time to the dates and the document ID. Rejected: `set document(date: none)` (every offered PDF/A standard fails with `missing document date`, and `datetime.today()` still reads the clock); honouring `SOURCE_DATE_EPOCH` (a hidden input); an exception in INV-ARCH-1. |
| D-38 | Defaults for `text.*`, `fonts.*` and `output.*` are defined in Go (`internal/config`) and listed in one table in doc 04; there is no base `pgm.yml`. The project's `pgm.yml` is laid over them; templates have no `pgm.yml` (doc 11). `output.file` defaults to `<name>.pdf` from the project's `name`, or `document.pdf` without a `name`; `fonts.paths` defaults to `[fonts]`. Rejected: a base `pgm.yml`; a `pgm.yml` in templates (it would set project identity and output invisibly; R-STY-7 limits templates to layout and styles); the project directory name as the output name (output would depend on the checkout location, INV-ARCH-1); an empty `fonts.paths` (a project's `fonts/` would be ignored silently). |
| D-39 | Diagnostics for merged styles and locales: an error on merged styles is reported at the declaring key in the highest layer that declares it, or, for box property errors, at a `kind` or `based_on` key of a higher layer that causes the error (doc 04, Positions of merged-style errors); the file path shows the layer, with `(built-in)/` for embedded templates (doc 09). An unknown language is `E-I18N-LANG` and a missing label is `E-I18N-LABEL` (doc 10). Reason: an error must point to a key the user can edit. Owner decision (backlog 043), except the details derived from this reason: the rules for ties and cycles, `based_on` and inherited `kind` as reported keys, the limit to errors found after the merge, the hint of `E-I18N-LABEL`, and the handling of an unset or empty `language`. |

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
