# 01. Architecture

## Repository layout

Summary only; the full annotated tree is in `02-repository-structure.md`.

```text
cmd/pgm/      main, wiring only
internal/     all logic (cli, project, config, style, md, ir, resolve, numbering, emit, typst, fonts, i18n, scaffold)
assets/       embedded via go:embed: templates/, typst/, locales/, part of fonts/ (D-73)
examples/     article/, book/, presentation/ (also integration tests)
testdata/     golden inputs and outputs
spike/        experiments with Typst, one directory per backlog task
scripts/      release scripts and manual visual checks
docs/
```

## Dependency rules (enforced by review)

- `scaffold` is the only package that writes new project files; for `pgm init` it reads only the chosen templates, built-in (embedded) or local, and the embedded fonts, and checks the target directory. For `pgm add` it loads the project and parses its content files through `internal/project`; it reads `pgm.yml` directly for the text edit, lists `chapters/` or `appendices/` itself, and updates `pgm.yml` (doc 11).
- `config`, `style`, `ir` do not import `md`, `emit`, or `typst`.
- `config.Error` / `config.Errors` is the shared diagnostic type, for document errors too (`ir`, `md`, `resolve` and `project` use it), so `config` never imports `ir`.
- `config` may import `numbering` (to check and parse patterns). `numbering` imports no other internal package, in its tests too, because `ir` imports `config`.
- `md` produces IR only; it knows nothing about Typst.
- `emit` consumes IR + resolved config + the result of `resolve.Check`, and asks `resolve` whether a code language is known (doc 03, Code blocks), so the warning and the output use one list; it never reads files other than embedded assets.
- Only `typst` and `fonts` contain platform-specific code.
- `fonts` may import `typst`, never the reverse.
- No global mutable state. Every stage is a function: input value in, output value or error out.

## Stages and contracts

1. **project.Load(dir)** returns file list, metadata, config paths.
2. **config.Resolve(project)** returns `Resolved` (strict YAML, defaults, template merge, style flattening). Errors are collected, not fail-fast.
3. **md.ParseFiles(files)** returns the content: `ir.Document` with source positions on every node, label table and warnings. `internal/project` reads the files before that and reports `E-PRJ-READ`, `E-PRJ-ENCODING` and `W-PRJ-EMPTY-CONTENT`; after one of these errors in a content file nothing is parsed (doc 04, Project error codes; D-70). Front matter is only checked; no value of it is returned (doc 03, Front matter; D-65). The IR has the nodes `Blockquote`, `Code` (inline code) and `LineBreak` (a hard line break: no content, only a position; doc 03, Hard line breaks), and `List` has a start number `Start`.
4. **resolve.Check(doc, labels, bib, Resolved, options)** validates labels, refs, citations, `{continue}`, the layout name of `{layout}`, a second `{appendix}`, `{colbreak}` without columns or inside a `keep_together` block, directives in containers where they are not allowed (doc 03, Context checks), and the classes and keys of fenced divs (doc 03, Classes and keys) (D-49). It also checks numbered headings of a level without a pattern (`E-NUM-LEVEL`, doc 05 INV-NUM-13) and elements that need a locale label when `language` is not set (`E-I18N-LANG`, doc 10) (D-46). For the bibliography it checks a `{bibliography}` without `bibliography` in `pgm.yml`, a second `{bibliography}` (doc 03, Context checks), and citations without a `{bibliography}` (`E-CITE-NO-BIBLIOGRAPHY`, doc 07) (D-57). With the option for `--no-raw`, which `internal/cli` passes as input, it reports every raw Typst block (`E-SRC-RAW-DISABLED`, doc 03, Raw Typst) (D-63); `md` and `emit` do not know the flag. It returns the start number of every ordered list, the set of headings without a number (`Result.Unnumbered`: those with `{-}` and, when heading numbers are off, all outside the appendix; doc 05 INV-NUM-1) and the warnings; it reads no files (`bib` is the list of entries already read). It also returns the sorted index entries and the number of every index term (doc 06), and the warnings `W-SRC-INDEX-EMPTY` and `W-SRC-CODE-LANG` (doc 03, Code blocks). The image files of the figures are checked by `internal/project`, which owns the `build/` rule (doc 03, Figures); `internal/cli` reports its errors together with those of `resolve.Check`, so `pgm check` and `pgm build` both report them.
5. **emit.Typst(doc, Resolved, check result)** returns generated files + source map, or the errors for nodes it cannot emit (doc 08 INV-BE-8). `Resolved` also carries the locale labels (doc 10): `loadConfig` in `internal/cli` fills `Resolved.Labels`, not `config.Resolve`, because `i18n` imports `config`. `internal/cli` also passes the bytes of the `.bib` file and of a CSL file, which `emit` returns unchanged as generated files (D-57).
6. **typst.Compile(files, opts)** returns PDF path or diagnostics mapped to source.

## Error policy

- All user-facing errors carry `file:line:col` (only a line, or no position, where the definition of the code says so: docs 04, 08, 09, 10), a stable code (`E-...`; a warning turned into an error by `pgm check --strict` keeps its `W-...` code, doc 09) and a one-line fix hint. Messages from Typst may have no column and no hint (doc 08, Diagnostics).
- Positions in content files: line and column are 1-based, and the column counts bytes (a Cyrillic letter counts as two). A block's position is its first non-blank character or its marker, an emphasis is at its opening delimiter, and a paragraph indented by one TAB is at column 2. Columns in config (YAML) files count characters.
- Config errors are collected and reported together. Document errors are collected per stage; a failing stage stops the pipeline after reporting.
- Typst errors are mapped back through the source map; unmapped ones are shown with the generated file position, or with the prefix `pgm` when Typst gives no location (doc 08, Diagnostics).
- Warnings never stop a build. `pgm check --strict` turns them into errors. Today only `pgm check` has `--strict`; it is not yet available in `pgm build` (doc 09, Rules for flags).

## Generated files

`build/` inside the project (git-ignored): `resolved.typ` (data), `body.typ`, `main.typ`, `pgm.typ` (copy of the embedded library), `bibliography.bib` and `bibliography.csl` (copies of the files named in `pgm.yml`, doc 08), `sourcemap.json`, `<output.file>` (default `<name>.pdf`, doc 04). Never edited by hand.

## Invariants

- INV-ARCH-1: Build output is a pure function of project files, embedded assets, pinned Typst version and fonts. The clock and `SOURCE_DATE_EPOCH` are not inputs (D-37).
- INV-ARCH-2: No stage mutates its input.
