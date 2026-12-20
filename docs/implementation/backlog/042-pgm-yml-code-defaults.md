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

- [ ] Before the change, a test over a project with no `text`, `fonts` or `output` key fails because a property is nil after `Resolve`; after the change it passes
- [ ] After `Resolve` of a project with no `text`, `fonts` or `output` key, every `text.*`, `fonts.*` and `output.*` property equals the value in the doc 04 defaults table (table-driven test, one row per table entry)
- [ ] A property set in the project overrides its default; unset siblings in the same section still get their defaults (e.g. only `text.smart_quotes` set)
- [ ] A property set to YAML `null` in the project gets the default (doc 04 merge rule)
- [ ] A test fails if a field of `Text`, `Fonts` or `Output` has no entry in the code defaults (reflection over the struct fields), so a new pgm property cannot be added without a default; a property whose documented default is "none" (e.g. `output.pdf_standard`, plain PDF) is listed explicitly
- [ ] A `pgm.yml` with `name` and `author` loads without `E-CFG-UNKNOWN-KEY`
- [ ] No base `pgm.yml` exists under `assets/templates/base/`
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-2 (extended to pgm properties if doc-keeper words it so)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
