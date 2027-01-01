# Implementation backlog

Ordered tasks for building PageMaster. This is the only place that says what to do next; the design docs (`../design/`) say how the system must behave.

## Rules

- Numbers are permanent unique identifiers. Execution order is decided by dependencies: take the lowest-numbered `todo` task whose *Depends on* tasks are all `done`. New tasks get the next free number and may have to be done before lower numbers; dependencies say so.
- One task = one session. Each task is independent enough to be tested on its own: it ends with passing tests (or, for spikes, recorded results).
- Order follows the system logic: verify Typst (A), foundation with no Typst needed (B), source front end (C), Typst backend (D), page layout (E), delivery (F).
- Every task file lists the design docs to read. Read only those.
- Tasks using Typst have tests that are skipped when Typst is not installed.

## How to run a task

Slash commands live in `/.claude/commands/`. They hold the procedure, so you do not retype it.

| Command | What it does |
|---|---|
| `/status` | progress, the next task, blocked tasks, inconsistencies (read-only) |
| `/task NNN` | runs task NNN: checks dependencies, sets `doing`, runs the task's agents in order, runs the tests, ticks verified acceptance boxes, sets `done` only if everything passes |
| `/review NNN` | read-only review of task NNN by `design-reviewer` |
| `/newtask <feature\|change\|bug> <text>` | adds a task with the next unique number through `backlog-manager` |
| `/followups <milestone|range>` | collects and processes follow-ups. Do not execute it through doc-keeper, but do it manually. In such way there will be no another round of fixes. |

Full owner guide (Bulgarian): `workflow.bg.md`.

Normal loop:

1. `/status` shows the next task.
2. `/task NNN` (start from a fresh session or after `/clear`).
3. You check the result yourself (below). Commit with `T0NN: summary`.
4. If a decision changed, ask for `doc-keeper` to update the docs (BG and EN together).

## After each task: what the owner checks

Do not rely on the agent's own report.

1. `git diff --stat`: only files named in the task's Scope changed (plus docs updated by `doc-keeper`).
2. `go vet ./... && go test ./...` is green (Go tasks). For spike tasks: the Results table is filled with evidence.
3. Every acceptance box in the task file is ticked, and `/review NNN` says PASS.
4. The status in the table matches the task file. `/status` flags mismatches.

The commands and `CLAUDE.md` are instructions to a model, not enforcement: these four checks are what makes the process reliable.

## Working within a Claude Pro plan

- One task per session; commit at the end; start the next task in a fresh session.
- Start a session with `/task NNN`; use `/clear` or a new session between tasks.
- Use the strongest model for spikes (001-004), emitter and layout tasks (022-030); a lighter model is enough for config, tests and CLI tasks.
- If a usage limit interrupts a task, commit work in progress; the unfinished acceptance boxes in the task file are the handoff.

## Task list and status

Status values: `todo`, `doing`, `done`.


### A. Verification (no Go code)

| # | Task | Depends on | Status |
|---|---|---|---|
| 001 | [Spike: Typst environment, fonts, diagnostics](backlog/001-spike-typst-environment.md) | - | done |
| 002 | [Spike: numbering, counters, references](backlog/002-spike-numbering-and-refs.md) | 001 | done |
| 003 | [Spike: spacing sums, list and heading layout](backlog/003-spike-spacing-lists-headings.md) | 001 | done |
| 004 | [Spike: keep rules, columns, bibliography, PDF standards](backlog/004-spike-pagination-bibliography-pdfa.md) | 001 | done |

### B. Foundation (pure Go, no Typst needed)

| # | Task | Depends on | Status |
|---|---|---|---|
| 005 | [Repository bootstrap and CLI shell](backlog/005-repo-bootstrap-and-cli-shell.md) | 001 | done |
| 006 | [Config schema and strict loading](backlog/006-config-schema-and-loading.md) | 005 | done |
| 007 | [Built-in assets, defaults, template merge, locales](backlog/007-builtin-assets-defaults-and-locales.md) | 006 | done |
| 008 | [Style flattening and validation](backlog/008-style-flattening.md) | 007 | done |
| 009 | [Spacing gap resolver](backlog/009-spacing-gap-resolver.md) | 008, 039, 040 | done |
| 010 | [Project discovery and `pgm check` (config)](backlog/010-project-discovery-and-check-command.md) | 007, 009 | done |

### C. Source front end (pure Go)

| # | Task | Depends on | Status |
|---|---|---|---|
| 011 | [Document IR and label table](backlog/011-ir-and-label-table.md) | 005 | done |
| 012 | [Markdown core blocks](backlog/012-markdown-core-blocks.md) | 011 | done |
| 013 | [Attributes and labels](backlog/013-attributes-and-labels.md) | 012 | done |
| 014 | [Fenced divs](backlog/014-fenced-divs.md) | 013 | done |
| 015 | [Block directives](backlog/015-block-directives.md) | 013 | done |
| 016 | [Math capture](backlog/016-math-capture.md) | 013 | done |
| 017 | [Figures, tables, footnotes, citations, cross-references](backlog/017-figures-tables-footnotes-citations-refs.md) | 013, 016 | done |
| 018 | [Front matter and multi-file content](backlog/018-front-matter-and-multifile.md) | 012, 010 | done |
| 019 | [Numbering patterns and counters](backlog/019-numbering-patterns.md) | 006 | done |
| 020 | [Semantic checks and `pgm check` (document)](backlog/020-semantic-checks.md) | 017, 018, 019, 009 | done |

### D. Typst backend

| # | Task | Depends on | Status |
|---|---|---|---|
| 021 | [Typst runner](backlog/021-typst-runner.md) | 005, 001 | done |
| 022 | [Emitter core and first PDF](backlog/022-emitter-core-and-first-pdf.md) | 012, 021, 007, 042, 043, 044, 045 | done |
| 023 | [Spacing and text styles in output](backlog/023-emit-spacing-and-text-styles.md) | 022, 009, 039, 040, 042 | done |
| 024 | [Heading numbering and table of contents](backlog/024-heading-numbering-and-toc.md) | 023, 019, 002, 003, 046, 047, 052 | done |
| 025 | [Lists and offsets](backlog/025-lists-and-offsets.md) | 024, 020, 003, 046 | done |
| 026 | [Equations, figures, tables, appendices, references](backlog/026-equations-figures-tables-appendices-refs.md) | 024, 020, 016, 017, 046, 047, 048 | done |

### E. Page layout

| # | Task | Depends on | Status |
|---|---|---|---|
| 027 | [Page setup, headers, footers, page numbering](backlog/027-page-setup-headers-footers.md) | 023, 004, 048, 049 | done |
| 028 | [Title page, boxes, vertical alignment](backlog/028-titlepage-boxes-valign.md) | 027, 048 | done |
| 029 | [Page layouts, columns, keep rules, lists of figures and tables](backlog/029-layouts-columns-keep-rules-lists-of-figures.md) | 027, 026, 004, 048 | done |
| 030 | [Bibliography and citations](backlog/030-bibliography-and-citations.md) | 026, 004, 020, 050 | done |
| 031 | [Footnotes, code blocks, images](backlog/031-footnotes-code-images.md) | 026, 054 | done |
| 032 | [Alphabetical index (optional)](backlog/032-alphabetical-index.md) | 026 | done |

### F. Delivery

| # | Task | Depends on | Status |
|---|---|---|---|
| 033 | [Templates and `pgm init`](backlog/033-templates-and-init.md) | 022, 020, 025, 028, 029, 030, 031, 049, 056, 058, 059 | done |
| 034 | [`pgm add` (optional)](backlog/034-add-command.md) | 033 | done |
| 035 | [Examples as integration tests](backlog/035-examples-as-integration-tests.md) | 033, 029, 030, 031, 051, 056 | done |
| 036 | [`pgm fonts`, `pgm doctor`, `pgm setup typst`](backlog/036-fonts-doctor-setup-commands.md) | 021 | done |
| 037 | [User documentation](backlog/037-user-documentation.md) | 035, 036, 060 | done |
| 038 | [CI hardening and release](backlog/038-ci-hardening-and-release.md) | 035, 036, 004, 061, 062, 063 | done |

### G. Added later (bugs, changes, new needs)

| # | Task | Depends on | Status |
|---|---|---|---|
| 039 | [Spike: ascender/descender text edges against block overlaps](backlog/039-spike-ascender-descender-text-edges.md) | 002, 003 | done |
| 040 | [Spike: constant measured text edges per font](backlog/040-spike-measured-font-text-edges.md) | 039 | done |
| 041 | [Config and style validation cleanup](backlog/041-config-style-validation-cleanup.md) | 008, 009 | done |
| 042 | [pgm.yml defaults in code](backlog/042-pgm-yml-code-defaults.md) | 007, 008 | done |
| 043 | [Diagnostics consistency: i18n and merged styles](backlog/043-diagnostics-consistency-i18n-merged-styles.md) | 007, 008, 041 | done |
| 044 | [Source front end cleanup](backlog/044-source-front-end-cleanup.md) | 006, 011, 012, 014, 017, 020 | done |
| 045 | [Markdown input robustness](backlog/045-markdown-input-robustness.md) | 012, 016, 017 | done |
| 046 | [Numbering config keys](backlog/046-numbering-config-keys.md) | 006, 007, 010, 019 | done |
| 047 | [Unnumbered headings and equations](backlog/047-unnumbered-headings-and-equations.md) | 019, 020 | done |
| 048 | [Directive and fenced div checks](backlog/048-directive-and-div-checks.md) | 006, 007, 008, 014, 015, 020 | done |
| 049 | [Document metadata in pgm.yml](backlog/049-document-metadata-in-pgm-yml.md) | 018, 020, 022, 042 | done |
| 050 | [Crossref and xdata parents reported as unused](backlog/050-crossref-parents-reported-unused.md) | 020 | done |
| 051 | [Hard line breaks and raw Typst output](backlog/051-hard-breaks-and-raw-typst.md) | 012, 017, 022, 025, 028, 057 | done |
| 052 | [Inline emphasis output](backlog/052-inline-emphasis-output.md) | 022, 023 | done |
| 053 | [Typst diagnostics and CLI cleanup](backlog/053-typst-diagnostics-and-cli-cleanup.md) | 021, 022, 023, 036 | done |
| 054 | [Output names and source files in build/](backlog/054-output-names-and-build-paths.md) | 010, 018, 020, 022, 026 | done |
| 055 | [Unclosed raw text in math](backlog/055-unclosed-raw-text-in-math.md) | 016, 026, 045 | done |
| 056 | [Inline math output](backlog/056-inline-math-output.md) | 026 | done |
| 057 | [Block quote output](backlog/057-block-quote-output.md) | 025, 026 | done |
| 058 | [Page size, margin and column checks](backlog/058-page-size-margin-column-checks.md) | 006, 020, 027, 029, 043, 048 | done |
| 059 | [Front matter key `abstract`](backlog/059-front-matter-abstract-key.md) | 018, 020, 028, 049 | done |
| 060 | [Built-in help for every command](backlog/060-built-in-command-help.md) | 005, 010, 022, 033, 036, 051, 053 | done |
| 061 | [`pgm.yml` directly in a local template](backlog/061-pgm-yml-in-local-template.md) | 010, 033, 034, 036, 042 | done |
| 062 | [`{chapter}` on the Contents and References pages](backlog/062-chapter-header-on-contents-references.md) | 024, 027, 030, 033, 035 | done |
| 063 | [Stricter number checks and richer examples](backlog/063-stricter-example-number-checks.md) | 035, 050 | done |
| 064 | [Input that loses content without a message](backlog/064-input-accepted-without-message.md) | 010, 018, 020, 030, 034, 036, 043, 061 | done |
| 065 | [Reject ignored attributes and info string text](backlog/065-reject-ignored-attributes.md) | 012, 013, 016, 017, 031, 044 | done |
| 066 | [Break words wider than the line](backlog/066-break-words-wider-than-line.md) | 022, 023, 026, 031 | done |
| 067 | [Bundle a font library and install the template fonts](backlog/067-bundle-font-library.md) | 033, 036, 037, 038, 066 | done |
| 068 | [Set `ignore_system: true` in new projects](backlog/068-ignore-system-fonts-new-projects.md) | 033, 037, 067 | done |
| 069 | [Headings without numbers and on a new page](backlog/069-heading-numbers-and-page-start.md) | 024, 029, 031, 035, 046, 047 | done |
| 070 | [Built-in template `presentation`](backlog/070-presentation-template.md) | 027, 028, 033, 035, 037, 067, 068, 069 | done |
