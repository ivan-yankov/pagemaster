# PageMaster

Typesetting system for scientific papers, books and teaching materials, organised as a code base. Write Markdown, configure layout in YAML, build a PDF with one command. Layout is separate from content; formulas use Typst math; Typst does the page layout.

Status: design complete, implementation not started. Working names: `PageMaster`, CLI `pgm`.

## How it works

```text
Markdown + YAML  --(Go: parse, validate, resolve)-->  Typst files  --(Typst)-->  PDF
```

Go handles everything static (configuration, style inheritance, spacing, validation). Typst handles everything dynamic (pagination, counters, page numbers, references, bibliography).

## Planned CLI

```sh
pgm init article my-article    # creates the whole document project structure
cd my-article
pgm check                      # validate config, labels, citations
pgm build                      # produces build/<name>.pdf
pgm fonts                      # list usable fonts
pgm doctor                     # check Typst and environment
```

## Source example

```md
# Introduction {#sec:intro}

Energy is given by

$$ E = m c^2 $$ {#eq:energy}

as shown in {@eq:energy} [@einstein1905].

{pagebreak}
```

## Requirements

Linux or macOS (Windows best effort); Go to build; Typst at a pinned version (shown by `pgm version`); fonts with Cyrillic coverage for Bulgarian documents.

## Repository

```text
cmd/pgm/  internal/  assets/  examples/  testdata/  spike/  docs/  .claude/{agents,commands}/
```

Annotated tree: `docs/design/02-repository-structure.md`.

## Documentation

Separated by purpose; see `docs/README.md`.

| Area | Directory |
|---|---|
| Requirements (BG, EN) and future work | `docs/requirements/` |
| Design: architecture, invariants | `docs/design/` |
| Implementation backlog (ordered tasks) | `docs/implementation/` |
| User documentation (BG, EN) | `docs/user/bg/`, `docs/user/en/` |
| Coding agents and commands (Claude Code) | `.claude/agents/`, `.claude/commands/`, entry file `CLAUDE.md` |

## Language policy

Requirements and user documentation: Bulgarian and English (separate files and directories). Everything else: English.
