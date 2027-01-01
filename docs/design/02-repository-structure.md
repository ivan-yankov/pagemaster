# 02. Repository structure (the tool's code)

This is the layout of the **PageMaster code repository**. It is NOT the layout of a user's document project (that is created by `pgm init`, see `11-project-layout.md`).

Package boundaries and import rules: `01-architecture.md`. A file marked with a task number appears when that backlog task (`../implementation/backlog/`) is done.

```text
pagemaster/
├── CLAUDE.md                     short entry instructions for Claude Code
├── README.md                     what the system is, how to use it in brief
├── LICENSE                       licence of pgm (MIT)
├── THIRD-PARTY.md                licences of the fonts in assets/fonts/                [067]
├── go.mod                        Go module (final module path set by task 005)
├── Makefile                      build, test, vet, golden-update (wrappers over go); release (runs scripts/release.sh)
├── .gitignore
│
├── .claude/
│   ├── agents/                   Claude Code subagent definitions (they read docs/design)
│   └── commands/                 slash commands: task.md, status.md, review.md, newtask.md, followups.md (procedure for backlog work); gitmsg.md, gittaskmsg.md (commit messages); author.md (write or convert PageMaster text)
│
├── .github/workflows/            ci.yml: Linux + macOS; release.yml: release of a tag v* (doc 12) [005, 038]
│
├── cmd/pgm/                      main.go only: wiring, calls internal/cli          [005]
│
├── internal/                     all logic, not importable from outside
│   ├── cli/                      subcommands, flags, diagnostics output, exit codes [005..]
│   ├── project/                  finds the project, reads pgm.yml, orders content, checks image files [010, 031]
│   ├── config/                   schema, strict YAML loading, merge, style flattening (based_on), validation [006, 007, 008]
│   ├── style/                    spacing Gap()                                       [009]
│   ├── i18n/                     locale loading and key lookup                       [007]
│   ├── ir/                       Document IR, source positions, label table          [011]
│   ├── md/                       Markdown front end (goldmark + our extensions)      [012..018]
│   ├── numbering/                number pattern parser/formatter and counters        [019]
│   ├── resolve/                  semantic checks: labels, refs, citations, {continue}; index entries [020, 032]
│   ├── typst/                    locate, verify, run Typst; parse diagnostics        [021]
│   ├── emit/                     IR + config -> Typst files, source map, escaping    [022..032]
│   ├── fonts/                    font listing via `typst fonts`, `pgm fonts`         [036]
│   └── scaffold/                 `pgm init` from templates; `pgm add`                [033, 034]
│
├── assets/                       embedded into the binary (go:embed, one Go package), except part of fonts/
│   ├── fonts/                    font library; only the families of the built-in templates are embedded (doc 10) [067]
│   │   ├── README.md             source URL, version and SHA-256 of every file
│   │   └── <Family>/             static .ttf files and the licence file; name without spaces, e.g. NotoSerif
│   ├── templates/
│   │   ├── base/                 default layout.yml, styles.yml, always loaded first [007]
│   │   ├── article/              layout.yml, styles.yml, scaffold/                   [033]
│   │   ├── book/                 layout.yml, styles.yml, scaffold/                   [033]
│   │   └── presentation/         layout.yml, styles.yml, scaffold/                   [070]
│   ├── typst/                    pgm.typ, the Typst library used by generated code   [022..]
│   └── locales/                  bg.yml, en.yml: localized labels                    [007]
│
├── examples/                     article/, book/, presentation/: full sample projects, also integration tests [035, 070]
├── testdata/                     shared fixtures (config/, md/); golden/ expected generated .typ files
├── spike/                        hand-written Typst experiments, one directory per task [001-004, 023, 024, 026-032, 039, 040, 066, 069]
├── scripts/                      release.sh, release-smoke.sh: build and smoke-test a release (doc 12) [038]; visual-NNN.sh, demo-*.sh: manual visual checks of backlog tasks
│
└── docs/
    ├── README.md                 map of the documentation areas
    ├── requirements/             what the system must do (BG, EN), future work
    ├── design/                   what the system is: architecture, rules, invariants
    ├── user/                     how to use the system: bg/ and en/ with the same files [037]
    └── implementation/           how to build it: ordered backlog of tasks
```

## Placement rules

- New logic goes into the package named for its responsibility. A new package needs a line in `01-architecture.md` and here first.
- `pgm init` creates exactly the files and directories of the type's `scaffold/`, plus `layout.yml` and `styles.yml` from the root of the chosen template, each only if the template has it, plus the embedded fonts as `fonts/<Family>/<file>`; a file of `scaffold/` with the same path wins. No list of scaffold files or font files is hard-coded in Go (INV-INIT-7). This holds for the built-in templates under `assets/templates/<name>/`; local templates (doc 11) have the same structure.
- Font files are only in `assets/fonts/`, never in the `scaffold/` of a built-in template. Families that no built-in template uses are not embedded and not installed (D-73).
- Language-dependent user-visible text lives in `assets/locales/`, never in Go or Typst code (INV-I18N-1).
- Generated output is never committed: `build/` directories (also in examples) are git-ignored. Golden files in `testdata/golden/` are the only committed generated files.
- Fixtures used by one package may live in `internal/<pkg>/testdata/`; the top-level `testdata/` is for shared fixtures and golden `.typ` files.
- Platform-specific code exists only in `internal/typst` and `internal/fonts`.
- Keep files short and single-purpose; split before a file grows past a few hundred lines.
- A directory that no task uses is not created.
