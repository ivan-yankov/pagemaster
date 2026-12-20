# 043. Diagnostics consistency: i18n and merged styles

**Type:** change  
**Depends on:** 007, 008, 041  
**Read (design docs):** `docs/design/01-architecture.md` (Error policy), `docs/design/09-cli.md` (Error format, INV-CLI-2, INV-CLI-3), `docs/design/04-config-and-styles.md` (Files, merge precedence, Inheritance, Config error codes), `docs/design/10-fonts-and-i18n.md` (Locale files, INV-I18N-1)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Doc 01 "Error policy" says every user-facing error carries `file:line:col` and a stable `E-...` code, and requirement R-TOOL-2 says errors point to the source file and line. Two groups of errors break this.

1. i18n errors (follow-ups of task 007). In `internal/i18n/i18n.go`, `Locale.Label` (missing label key) and `Load` ("no built-in locale for language") return plain `fmt` errors with no `E-*` code and no position. An `E-CFG-SYNTAX` error from a project locale override (`locales/<lang>.yml`) has no line number, because config's syntax-error position parsing (`syntaxError` in `internal/config/load.go`) is not reused.
   - Reproduce: set `language: xx` in `pgm.yml`, or write invalid YAML on line 3 of `locales/bg.yml`, or call `Label` with a key the locale lacks.
   - Expected: a `config.Error`-style diagnostic with an `E-*` code, a file, a line (and a column where available), and a one-line hint.
   - Actual: a plain error string, or `E-CFG-SYNTAX` with no line.
2. Errors on merged or flattened styles (follow-ups of tasks 008 and 010). `internal/config/flatten.go` and `internal/config/negative.go` report `E-CFG-PARENT`, `E-CFG-BOX`, `E-CFG-VALIGN`, `E-CFG-UNIT` and `E-CFG-NEGATIVE` with `File: mergedStylesFile` (`styles.yml`), no line:col and no layer, even when the offending key comes from the selected template.
   - Reproduce: a project `styles.yml` with a style `x: {based_on: nope}` and run `pgm check`.
   - Expected: `styles.yml:L:C: error E-CFG-PARENT: ...` at the declaring key. For a key from a template layer, the template's file and position, with the layer named.
   - Actual: `styles.yml: error E-CFG-PARENT: ...` with no position.

This also blocks the unticked acceptance item of task 010 ("Messages follow `file:line:col: error CODE: text`"), see the task 010 follow-up.

Affected components: `internal/i18n` (task 007), `internal/config` merge and flattening (tasks 007, 008).

## Goal

Every i18n and merged-style error is a `config.Error` with a stable `E-*` code, the file and `line:col` of the key that causes it, and the layer (built-in base, selected template, or project) that declared that key. This uses the codes and the layer/position rules that doc-keeper adds to the design docs (see "Before starting").

## Before starting

doc-keeper must add the following before this task starts. Do not start the task until the docs say this:
- doc 10 (or doc 04): the i18n error codes (for example for a missing label key, an unknown language, a locale file syntax error, which may stay `E-CFG-SYNTAX`). For each code, the position to report: for example the `language:` key in `pgm.yml` for an unknown language. Also what a missing label reports when no file declares the key.
- doc 04 and doc 09: how the layer is shown in a merged-style diagnostic (file path per layer, for example `templates/<name>/styles.yml`, and a name for the embedded base template). Also which key is "the declaring key" for each code. Example: for a missing `based_on`, the style name key in the highest layer that declares the style. For an inherited `E-CFG-UNIT`/`E-CFG-BOX`, the key in the layer that declares it (INV-STY-8).

## Scope

- `internal/config/load.go`: make the syntax-error position parsing usable by `internal/i18n` (exported helper or shared function). No behaviour change for config files.
- `internal/config/` merge (`resolve.go`): keep the source position (file, line, col, layer) of each style key through the layer merge.
- `internal/config/flatten.go`, `internal/config/negative.go`: report errors at the declaring key's file:line:col and layer. Remove the use of `mergedStylesFile` for errors that have a declaring key.
- `internal/i18n/i18n.go`: missing label, unknown language and locale syntax errors become `config.Error` values with the doc codes and positions.
- Tests in `internal/config` and `internal/i18n`. A `pgm check` fixture with a golden file (e.g. `bad-parent`) in the existing `internal/cli` check tests.

## Out of scope

- Fixes listed in task 041 (error counts, `missingBodyCase` code, base padding test, `style.Gap` contract)
- Defaults for `pgm.yml` (task 042)
- Document (Markdown) diagnostics and Typst error mapping (tasks 020, 022)
- Loader for built-in `article`/`book` template layers (task 010 follow-up)
- Any change to `docs/design/` or `docs/requirements/` (doc-keeper does this before the task starts)

## Acceptance (each item is a test or a verifiable result)

- [ ] Before the change, a test with a project style `x: {based_on: nope}` fails because the `E-CFG-PARENT` error has no line:col. After the change it reports the project `styles.yml` and the line:col of the declaring key.
- [ ] For each of `E-CFG-PARENT`, `E-CFG-BOX`, `E-CFG-VALIGN`, `E-CFG-UNIT` (em in `font.size`) and `E-CFG-NEGATIVE` (table-driven), an offending key declared in the project layer reports the project file and its line:col. The same key declared in a selected local template reports that template's file and line:col and names the template layer.
- [ ] An error caused by a key the project inherits from a template (not repeated in the project) is reported at the template key, not at a project position.
- [ ] No merged-style error with a declaring key uses the bare `styles.yml` file without a position. A merged style set without `body` is the only exception, with the position the doc gives.
- [ ] An unknown `language` gives the doc's i18n code at the position the doc defines, with a one-line hint.
- [ ] A missing label key gives the doc's i18n code, names the key and the language, and has the position the doc defines.
- [ ] Invalid YAML in a project `locales/<lang>.yml` gives `E-CFG-SYNTAX` with the file and the line, using the same position parsing as config files (shared code, not a copy).
- [ ] `pgm check` fixture `bad-parent` (and one fixture with an i18n error) matches a golden file in the format `file:line:col: error CODE: text`. Output is deterministic (INV-CLI-2).
- [ ] Existing config and i18n tests stay green. `go vet ./... && go test ./...` is green.

## Invariants covered

INV-I18N-1 (error naming the key), INV-STY-1, INV-STY-3, INV-STY-8, INV-STY-9 (error positions), INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
