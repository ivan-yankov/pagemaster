# 010. Project discovery and `pgm check` (config)

**Depends on:** 007, 009  
**Read (design docs):** `docs/design/09-cli.md`, `docs/design/11-project-layout.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Find and load a document project and validate it from the command line.

## Scope

- `internal/project/`: locate `pgm.yml`, content order, template, language, bibliography path
- `pgm check [dir]` validates config and that referenced files exist
- `internal/cli/diag.go`: standard error format and exit codes

## Acceptance (each item is a test or a verifiable result)

- [x] Fixture projects: valid (exit 0), config errors (exit 1), wrong usage (exit 2)
- [x] Messages follow `file:line:col: error CODE: text` and are deterministic in content and order (config-file errors done; errors on merged styles are delivered by the diagnostics consistency task, 043)
- [x] `check` never invokes Typst
- [x] Missing content file is reported with the line of `content:` in `pgm.yml`

## Invariants covered

INV-CLI-1, INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] new-task: merged-style errors from `config.Resolve` (`E-CFG-PARENT`, `E-CFG-BOX`, `E-CFG-VALIGN`) print as `styles.yml: error E-CFG-PARENT: ...` with no line:col (seen with a style that has `based_on: nope` or no `based_on`). This breaks the acceptance item "Messages follow `file:line:col: error CODE: text`" and doc 01 "Error policy". No fixture covers it, so the tests pass. Fix: carry the position of the declaring key from the project (or template) layer through merge/flatten in `internal/config`, and add a fixture such as `bad-parent` with a golden file. Needs its own session: the change is in `internal/config` (outside the Scope of 010); it blocks the acceptance item on the message format. (see new task: diagnostics consistency, 043)
- [x] (fixed) `E-PRJ-MISSING-FILE` and `E-PRJ-NO-CONFIG` (internal/project/project.go:22-28) are not in any design doc. The doc 04 "Config validation checklist" lists "missing referenced file" with no code. Add both codes to the doc 04 "Config error codes" table (or a project-codes table in doc 09) with doc-keeper. State that `E-PRJ-NO-CONFIG` has no position, as for `E-CFG-READ`. Fixed by doc-keeper: doc 04 checklist and new "Project error codes" table.
- [x] (fixed) two design docs contradict each other. INV-INIT-6 (doc 11) says `pgm.yml` has `name` and `author`, but the doc 04 "pgm.yml (sketch)" and `config.PGM` (internal/config/schema.go:9) have neither, so strict decoding rejects them with `E-CFG-UNKNOWN-KEY`. A project made by `init` would then fail INV-INIT-4. Fix doc 04 and doc 11 with doc-keeper first, then the schema. Docs fixed by doc-keeper: doc 04 sketch and "Files" table now list `name` and `author` (doc 11 was right). The schema change is a separate new-task below.
- [x] (fixed) config errors are not all reported together (doc 01 "Error policy"). `project.Load` returns early on an unknown template (internal/project/project.go:84-86) or a strict-decode error in pgm.yml (line 60-62), so content and bibliography files are not checked. Example: `template: nosuch` plus `content: [gone.md]` reports only the template error. Check the referenced files whenever `content`/`bibliography` decoded, and add a fixture that combines these errors. Fixed: `project.Load` keeps going after a decode error or an unknown template; fixtures `template-and-missing` and `key-and-missing` in `TestLoadErrors`.
- [x] later: built-in template names are hard-coded (internal/project/project.go `BuiltinTemplates`), and built-in `article`/`book` contribute no merge layer. `templateLayer` (internal/cli/check.go) returns exit 4 once `assets/templates/{article,book}/` gain `layout.yml`/`styles.yml`. When those files are added (doc 11 says every template has them), `internal/config` needs an exported loader for the built-in template layer. (moved to task 033)
- [x] later: doc 04/doc 11 do not say which template wins when a local `templates/<name>/` has the same name as a built-in one, or whether `template: base` is allowed. The code prefers local and rejects `base`. Record the decision in doc 11 "Templates" with doc-keeper. (doc applied)
- [ ] later: `TestINV_CLI_3` (internal/cli/check_test.go) fails on any non-ASCII rune in stderr, including file names. A project with Cyrillic content paths (bg users) would fail it although the messages are English. Check only the message and hint text.
- [x] later: content/bibliography paths are not limited to the project directory (`../x.md` or an absolute path passes `missingFile`). Decide in doc 11 whether this is allowed. (doc applied)
- [x] new-task: add `name` and `author` to `config.PGM` (internal/config/schema.go) to match doc 04 and INV-INIT-6 (doc 11); until then strict decoding rejects them with `E-CFG-UNKNOWN-KEY`, and a project made by `pgm init` (task 033) would fail INV-INIT-4. Outside the Scope of 010. (moved into the pgm.yml defaults task, 042)
