# PageMaster

Typesetting system for scientific papers, books, teaching materials and presentations, organised as a code base. Write Markdown, configure layout in YAML, build a PDF with one command. Layout is separate from content; formulas use Typst math; Typst does the page layout.

Status: version 1 is implemented; all tasks of the backlog are done. There are no ready-made packages yet: build `pgm` from this repository. Working names: `PageMaster`, CLI `pgm`.

## How it works

```text
Markdown + YAML  --(Go: parse, validate, resolve)-->  Typst files  --(Typst)-->  PDF
```

Go handles everything static (configuration, style inheritance, spacing, validation). Typst handles everything dynamic (pagination, counters, page numbers, references, bibliography).

## Installation

```sh
make build                     # creates bin/pgm; copy it to a directory in PATH
pgm setup typst                # installs the pinned Typst in ~/.pgm/bin (Linux, macOS)
```

## CLI

```sh
pgm init article my-article    # create a project: article, book, presentation or a local template
cd my-article
pgm check                      # validate config, labels, references, citations, images
pgm build                      # produce build/<name>.pdf
pgm add chapter results        # add a chapter or an appendix to the project
pgm fonts                      # list the fonts visible to the build
pgm doctor                     # report Typst, font directories and platform
pgm version                    # print the versions of pgm and the pinned Typst
pgm help build                 # help of one command; pgm help lists all
```

All commands and flags: `docs/user/en/07-cli.md`.

## Source example

```md
# Introduction {#sec:intro}

Energy is given by

$$ E = m c^2 $$ {#eq:energy}

as shown in {@eq:energy} [@einstein1905].

{pagebreak}
```

## Requirements

Linux or macOS, amd64 or arm64 (Windows is not supported; WSL can be used); Go to build; Typst at a pinned version (shown by `pgm version`); fonts with Cyrillic coverage for Bulgarian documents (`pgm init` puts Noto Serif, DejaVu Sans Mono, Noto Sans and Noto Sans Mono in every new project).

## Repository

```text
cmd/pgm/  internal/  assets/  examples/  testdata/  spike/  scripts/  docs/  .claude/{agents,commands}/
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

## License

MIT; see `LICENSE`. The fonts in `assets/fonts/` keep their own licences; see `THIRD-PARTY.md`.
