# 01. Architecture

## Repository layout

Summary only; the full annotated tree is in `02-repository-structure.md`.

```text
cmd/pgm/      main, wiring only
internal/     all logic (cli, project, config, style, md, ir, resolve, numbering, emit, typst, fonts, i18n, scaffold)
assets/       embedded via go:embed: templates/, typst/, locales/
examples/     article/, book/ (also integration tests)
testdata/     golden inputs and outputs
spike/        experiments of the spike tasks (backlog 001-004)
docs/
```

## Dependency rules (enforced by review)

- `scaffold` is the only package that writes new project files; it reads embedded assets only.
- `config`, `style`, `ir` do not import `md`, `emit`, or `typst`.
- `md` produces IR only; it knows nothing about Typst.
- `emit` consumes IR + resolved config; it never reads files other than embedded assets.
- Only `typst` and `fonts` contain platform-specific code.
- No global mutable state. Every stage is a function: input value in, output value or error out.

## Stages and contracts

1. **project.Load(dir)** returns file list, metadata, config paths.
2. **config.Resolve(project)** returns `Resolved` (strict YAML, defaults, template merge, style flattening). Errors are collected, not fail-fast.
3. **md.Parse(files, Resolved)** returns `ir.Document` with source positions on every node.
4. **resolve.Check(doc, Resolved)** validates labels, refs, citations, `{continue}`; computes list context.
5. **emit.Typst(doc, Resolved)** returns generated files + source map.
6. **typst.Compile(files, opts)** returns PDF path or diagnostics mapped to source.

## Error policy

- All user-facing errors carry `file:line:col`, a stable code (`E-...`) and a one-line fix hint.
- Config errors are collected and reported together. Document errors are collected per stage; a failing stage stops the pipeline after reporting.
- Typst errors are mapped back through the source map; unmapped ones are shown verbatim with the generated file position.
- Warnings never stop a build; `--strict` turns them into errors.

## Generated files

`build/` inside the project (git-ignored): `resolved.typ` (data), `body.typ`, `main.typ`, `sourcemap.json`, `<name>.pdf`. Never edited by hand.

## Invariants

- INV-ARCH-1: Build output is a pure function of project files, embedded assets, pinned Typst version and fonts.
- INV-ARCH-2: No stage mutates its input.
