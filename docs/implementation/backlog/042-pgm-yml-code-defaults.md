# 042. pgm.yml defaults in code

**Type:** change  
**Depends on:** 007, 008  
**Read (design docs):** `docs/design/04-config-and-styles.md` (Files, merge precedence, pgm.yml, INV-CFG-2, `text.edge_probe_extra`, pgm.yml defaults table), `docs/design/01-architecture.md` (pipeline step 2, `config.Resolve`), `docs/design/02-repository-structure.md` (`assets/templates/base/`)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Task 007 follow-up: there are no defaults for `pgm.yml`. The base template holds only `layout.yml` and `styles.yml` (doc 02), so after `config.Resolve` the properties `text.hyphenation`, `text.smart_quotes`, `text.edge_probe_extra`, `fonts.paths`, `fonts.ignore_system` and `output.*` stay nil when the project does not set them. This contradicts doc 01 step 2 ("defaults") and the 007 Goal "every property has a value".

Reproduce: a project whose `pgm.yml` has no `text`, `fonts` or `output` key; call `config.Resolve`. Expected: every `text.*`, `fonts.*` and `output.*` property has its documented default. Actual: the `Text`, `Fonts` and `Output` fields (`internal/config/schema.go`) are nil or hold nil pointers. Affected component: `internal/config` (`Resolve`), task 007.

Owner decision: defaults for `text.*`, `fonts.*` and `output.*` live in Go code, not in a base `pgm.yml`. Doc 04 has one table listing all these defaults; the code follows that table.

## Goal

After `config.Resolve`, every `text.*`, `fonts.*` and `output.*` property has a value: the project value if set, otherwise the Go default from the doc 04 defaults table. Later stages (emitter, fonts, build) never have to handle an unset pgm property.

## Scope

- `internal/config/` (e.g. a new `defaults.go`): one Go definition of the pgm defaults for `text.*`, `fonts.*`, `output.*`, matching the doc 04 table entry by entry
- `internal/config/resolve.go`: `Resolve` fills unset `text.*`, `fonts.*` and `output.*` properties from the code defaults; project values win (YAML `null` counts as not set, doc 04 merge rule)
- `internal/config` tests (e.g. `defaults_test.go`, `resolve_test.go`)
- `internal/config/schema.go`: add `name` and `author` to `config.PGM` to match doc 04 and INV-INIT-6 (task 010 follow-up)

## Out of scope

- A base `pgm.yml` file in `assets/templates/base/` (explicitly not used)
- Defaults for `name`, `title`, `author`, `language`, `template`, `content`, `bibliography` unless the doc 04 table lists them
- Validation of the values (`text.hyphenation` only `false` in version 1, `pdf_standard` values, `E-CFG-TYPE`); existing checks stay as they are
- Consumers of the values: emitter (022, 023), fonts and doctor (036), PDF standards (029/038)
- Any change to `docs/design/` (doc-keeper adds the table before this task starts)

## Acceptance (each item is a test or a verifiable result)

- [x] Before the change, a test over a project with no `text`, `fonts` or `output` key fails because a property is nil after `Resolve`; after the change it passes
- [x] After `Resolve` of a project with no `text`, `fonts` or `output` key, every `text.*`, `fonts.*` and `output.*` property equals the value in the doc 04 defaults table (table-driven test, one row per table entry)
- [x] A property set in the project overrides its default; unset siblings in the same section still get their defaults (e.g. only `text.smart_quotes` set)
- [x] A property set to YAML `null` in the project gets the default (doc 04 merge rule)
- [x] A test fails if a field of `Text`, `Fonts` or `Output` has no entry in the code defaults (reflection over the struct fields), so a new pgm property cannot be added without a default; a property whose documented default is "none" (e.g. `output.pdf_standard`, plain PDF) is listed explicitly
- [x] A `pgm.yml` with `name` and `author` loads without `E-CFG-UNKNOWN-KEY`
- [x] No base `pgm.yml` exists under `assets/templates/base/`
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-2 (extended to pgm properties if doc-keeper words it so)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 04 and doc 11 contradict each other on whether a template can have a `pgm.yml`. Doc 04 ("Files" and "pgm.yml defaults") lets the selected template set `name`, `output.*` and `fonts.*`; doc 11 "Templates" (line 73) lists only `layout.yml`, `styles.yml`, `fonts/`, `locales/`, `scaffold/`. The code follows both: `config.Resolve` merges a template PGM layer (tests in `defaults_test.go`), but `loadLayer`/`templateLayer` in `internal/cli/check.go` never read `templates/<name>/pgm.yml`, so such a file is ignored silently (checked: an unknown key in it gives exit 0). Decide which doc is right. If templates may have a `pgm.yml`, loading it is a separate code change outside the scope of 042
- [ ] new-task: `name` and `output.file` are not validated, and task 022 writes the PDF to `build/<output.file>`; this blocks its acceptance "Generated files are written only under `build/`". Checked: `name: ""` gives `.pdf`, `name: ../../x` gives `../../x.pdf`, and `output.file` accepts `""`, `/tmp/x.pdf` and `main.typ` (would overwrite a generated file). Doc 04 says "file name inside `build/`" but has no rule or error code. Define it in doc 04 (empty value, path separators, `..`, absolute path, extension, names of generated files; also for the default computed from `name`), then implement it before or in 022
- [ ] later: doc 11 "Templates" (line 73) allows a template `fonts/` directory, but no doc says how it reaches Typst: `fonts.paths` is relative to the project and defaults to the project's `fonts/` only (doc 04, doc 08, doc 10). Decide before 033/036: add it to the `--font-path` list, copy it in `init`, or remove it from doc 11
- [ ] later: doc 11 line 13 says `--name` is "used for output file and title"; since D-38 `name` only gives the default of `output.file`. Align the wording with doc 04
- [ ] later: D-38 (doc 00) does not say how it relates to D-26, whose reason is that "hidden Go defaults contradict 'every behaviour visible in configuration'". Not a contradiction (D-26 covers box properties; the D-38 defaults are listed in doc 04), but add one sentence to D-38
- [ ] new-task: a `pgm.yml` directly in a local template (`templates/<name>/pgm.yml`) is ignored silently (`loadLayer` in `internal/cli/check.go`). Templates have none (doc 04, doc 11), so report an error that names the file, with the hint to move the values to the project's `pgm.yml`, or to the template's `scaffold/pgm.yml` for new projects. `doc-keeper` first defines the error code in doc 04 (suggested: `E-PRJ-TEMPLATE-CONFIG`, no position). Do it before or in 033
- [ ] later: doc 11 line 17 says `--template` copies only styles and layout, so it is unclear whether `pgm init article --template foo` uses `scaffold/pgm.yml` of `foo` (line 73). Clarify before 033
- [ ] later: D-38 (doc 00) says R-STY-7 limits templates to layout and styles, but R-STY-7 only says "built from the layout features above"; soften the citation
- [ ] later: the comment of `TestResolveMergePrecedence` in `internal/config/resolve_test.go` cites doc 04, "Files", for base < template < project, and the test uses `template-pgm.yml`; say that the template PGM only exercises the general merge
