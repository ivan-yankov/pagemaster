# 061. `pgm.yml` directly in a local template

**Type:** bug  
**Depends on:** 010, 033, 034, 036, 042  
**Read (design docs):** `docs/design/04-config-and-styles.md` (Files, Project error codes), `docs/design/11-project-layout.md` (Templates, Order of work of `pgm add`), `docs/design/09-cli.md` (Command reference, Errors of `pgm init`, Environment commands, Error format), `docs/design/01-architecture.md` (Dependency rules, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

This is the open `new-task` follow-up of task 042; task 033 confirmed it for `pgm init` and has a follow-up for it too. A template has no `pgm.yml` of its own (doc 04, Files; doc 11, Templates), but a file `templates/<name>/pgm.yml` is ignored without a message. The user believes that its values are used.

Affected components: `internal/cli/check.go` (`loadConfig`, `loadLayer`, `templateLayer`; task 010) and `internal/scaffold/template.go` (`projectFiles`; task 033).

Reproduce:

1. Create `templates/my/` with a valid `scaffold/pgm.yml`, and `templates/my/pgm.yml` with `output: { file: other.pdf }` and an unknown key.
2. Run `pgm init my d` in the directory that contains `templates/`.
3. In a valid project that has the same `templates/my/` and `template: my` in its own `pgm.yml`, run `pgm check --strict` and `pgm build`.

Expected: each command reports an error that names `templates/my/pgm.yml` and has a hint. `init` creates nothing and `build` writes no PDF.

Actual: no message about the file; its values and its unknown key have no effect. Exit code 0 is recorded in task 033 for `init` and `check --strict`. `build` was not run for this task; it loads the configuration with the same function as `check`.

## Goal

A `pgm.yml` directly in a local template that a command uses is an error with a hint in `pgm init`, `pgm check` and `pgm build`.

## Before starting

`doc-keeper` defines the error in the design docs first. Do not start tests or code before that. Every "suggested" is a proposal, not a decision.

- Doc 04, Project error codes: the code, suggested `E-PRJ-TEMPLATE-CONFIG`, without a line and column. The table and the text above it say when it is reported and that it is a user error.
- Doc 04 or 11: the hint, on one line (INV-CLI-3). Suggested content (042): move the values to the project's `pgm.yml`, or to the template's `scaffold/pgm.yml` for new projects.
- Doc 09, Errors of `pgm init`: the new case and its exit code. Suggested: 1, as for every `E-PRJ-*` code. Note that the similar case of `layout.yml` in `scaffold/` is a usage error (2) without a code. The meaning of exit code 1 in the Command reference of `pgm init` must cover the new case; a test compares that table with the help of `pgm`.
- Doc 11, Templates: a reference to the error, and which templates count:
  - `init` with `--template`: suggested both the type and the template that gives `layout.yml` and `styles.yml`.
  - `check` and `build`: suggested only the template named in `template:`, not other directories in `templates/`.
  - Any entry named `pgm.yml`, also a directory or a broken link: suggested yes, as for the files refused in `scaffold/`.
- `pgm fonts` and `pgm doctor` load the configuration with the same function (`loadConfig`), so they are affected too: suggested that `fonts` reports the error and `doctor` prints its line for config errors. `pgm add` does not read the template's YAML files (doc 11, Order of work): suggested that it stays unchanged.

## Scope

- `internal/project`: the error code and one check, used by both callers below
- `internal/cli/check.go`: report the error with the other configuration errors
- `internal/scaffold`: report the error before anything is written; `internal/cli/init.go` only if the exit code or the help text needs it
- Tests in `internal/project`, `internal/scaffold` and `internal/cli`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Loading or merging a template's `pgm.yml`: templates have none
- `scaffold/pgm.yml`, which stays valid and required for a type
- The other open follow-ups of tasks 033 and 042

## Acceptance (each item is a test or a verifiable result)

- [x] Regression tests that reproduce the bug for `pgm init`, `pgm check` and `pgm build` fail before the fix and pass after. They need no Typst after the fix
- [x] The three commands report the code, file path, hint and exit code of the docs
- [x] `pgm init` creates no file or directory, also with `--dry-run` and with `--force`; `pgm build` writes no PDF
- [x] `pgm init` with a faulty type, and with a faulty local `--template`, gives what doc 11 says
- [x] An empty `pgm.yml`, an invalid one, a directory with this name and a broken link give what the docs say
- [x] The error is reported together with errors in the project's `layout.yml` or `styles.yml` and in the template's own files, in the order of doc 09
- [x] A local template with only `scaffold/pgm.yml`, a built-in template, and a faulty template that the project does not use give what the docs say
- [x] `pgm fonts`, `pgm doctor` and `pgm add` in a project with a faulty template give what the docs say
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-INIT-4, INV-CLI-2, INV-CLI-3 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 04, Project error codes, contradicts itself for an unknown `language`. `E-I18N-LANG` is reported at the `language:` key in `pgm.yml` (doc 10), so "when the project's `pgm.yml` has errors ... not reported" and its three exceptions exclude `E-PRJ-TEMPLATE-CONFIG`, but "reported together with the other configuration and locale errors" includes it. The code (`internal/cli/check.go`, `loadConfig`) reports both, which fits the intent; add the unknown language to the exceptions in doc 04
- [x] (fixed) fix-now: no test has an unknown `language` together with a faulty template; add it to `TestTemplateConfigWithOtherErrors` (`internal/cli/template_config_test.go`), expecting `E-I18N-LANG` at `pgm.yml` and then `E-PRJ-TEMPLATE-CONFIG`
- [x] (fixed) fix-now: `CheckTemplateConfig` (`internal/project/template_config.go`) returns nil for every `Lstat` error, not only "does not exist". With `chmod 644 templates/my` (or 000), `pgm check` and `pgm build` exit with 0 and no message although `templates/my/pgm.yml` exists. Doc 04 does not say what to report when the template directory cannot be searched; decide it there first
- [ ] new-task: in the same case `layout.yml` and `styles.yml` of the template are ignored without a message too, because `exists` in `internal/cli/check.go` treats every `Stat` error as "no file" (older than this task; `pgm init --template` reports `E-INIT-WRITE`)
- [ ] later: no test for `pgm init` with a `scaffold/` that cannot be listed (mode 111) and a faulty template. Checked by hand: only `E-PRJ-TEMPLATE-CONFIG` is printed, as doc 09 says; `projectFiles` (`internal/scaffold/template.go`) delays `readErr` for this
- [ ] later: no test for a `templates/<name>` that is a symbolic link to a directory. Checked by hand: `check` and `init` report `templates/<name>/pgm.yml` correctly
- [ ] later: since the fix round, a template directory that cannot be searched gives `E-CFG-READ` in `check`, `build` and `fonts`, so the `new-task` line above no longer passes silently in that case. What is left of it: `exists` in `internal/cli/check.go` still ignores a `layout.yml` or `styles.yml` whose `Stat` fails, for example a broken link
- [ ] later: `docs/user/en/configuration.md` and `docs/user/bg/configuration.md` describe `E-CFG-READ` only as "the file cannot be read"; doc 04 now also uses it for a template directory that cannot be searched
- [ ] later: `pgm init <type>` with a local type whose directory cannot be searched (mode 644) says "it has no scaffold/pgm.yml" (usage error, exit code 2), although the file exists; doc 09 gives `E-INIT-WRITE` for a template that cannot be read. `hasScaffold` in `internal/scaffold/template.go` treats every `Stat` error as "no file" (older than this task; nothing is created)
