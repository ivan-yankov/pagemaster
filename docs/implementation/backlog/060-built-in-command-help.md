# 060. Built-in help for every command

**Type:** change  
**Depends on:** 005, 010, 022, 033, 036, 051, 053  
**Read (design docs):** `docs/design/09-cli.md`, `docs/design/11-project-layout.md` (Scaffolding command), `docs/design/01-architecture.md` (package boundaries, Error policy), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

The help of a command does not tell a user how to use it. Found by reading `internal/cli`:

| # | Component | Expected | Actual |
|---|---|---|---|
| 1 | `pgm <command> --help` for `build`, `check`, `fonts`, `doctor`, `setup typst`, `version` | purpose, usage, flags with defaults, exit codes, one example | only the usage line |
| 2 | `pgm init --help` | the same | purpose, usage and flags, but no exit codes and no example |
| 3 | `pgm help <command>` | the help of the command | usage error, exit code 2 (`runHelp` in `internal/cli/cli.go` takes no arguments) |
| 4 | Text of the help | one place per command | a summary in `commands()`, a usage constant or literal, and flag descriptions in the `flag` calls that are never printed |
| 5 | Doc 09 | names the flags and exit codes of each command | the exit codes are given for `pgm` as a whole, not per command. The "Common flags" `--verbose`, `--out` and `--keep-build` exist in no command, and `--strict` exists only in `pgm check` |

## Goal

`pgm <command> --help` and `pgm help <command>` print complete help for every command, from one place per command, and tests keep it equal to doc 09 and to the real flags.

## Before starting

`doc-keeper` must change doc 09 first. Do not start the task until it says:

- For each command (`init`, `add`, `build`, `check`, `fonts`, `doctor`, `setup typst`, `version`): a one-line purpose, the usage, every flag with its default, the exit codes that it can return, and one example. The form must be regular enough for a test to read, for example one section per command with the same tables. For the flags of `init`, doc 11 has the list; keep it in one doc and refer to it from the other.
- The common flags. The owner decides, for each of `--verbose`, `--out` and `--keep-build`, whether it is removed from doc 09 or stays as a future flag, and whether `pgm build` gets `--strict` (reported in the follow-ups of task 022, but no task has it; doc 01, Error policy, describes `--strict` for a build). New flags are not part of this task: a flag that no command has must not stand in doc 09 as a flag of a command.
- `pgm add` (task 034, optional) is marked as not yet available as long as task 034 is not `done`. `pgm watch` stays future.
- The behaviour of the help: the order of the parts; `-h`, `--help` and `pgm help <command>` give the same text on stdout with exit code 0; `pgm help setup` and `pgm help setup typst` give the same help; `pgm help` with an unknown command or too many arguments is a usage error (exit 2).
- Whether `pgm help` itself has a help text.

## Scope

- `internal/cli/`: one description per command (purpose, usage, flags, exit codes, example) as the only source of the command list and of the help; one function that prints it; `pgm help <command>`
- Flags: name, value and default in the help come from the same definition as the parsed flag, or a test compares them
- Tests in `internal/cli`. Tests that pin the one-line help change with doc 09: `TestNoRawUsage` and `TestEnvironmentCommandsHelp`
- `pgm add`: its help is part of this task only if task 034 is `done` when this task starts. Otherwise the tests below must cover each command in the command table, so that task 034 cannot add `add` without complete help

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Shell completion and man pages
- New flags, and any change to what a command does apart from its help
- Implementing `pgm add` (task 034) or `pgm watch`
- Writing `docs/user/*/cli.md` (task 037, from the same facts in doc 09)
- Help in other languages (INV-CLI-3)

## Acceptance (each item is a test or a verifiable result)

Output:

- [x] For every command, `--help` prints the purpose in one line, the usage, every flag with its default, the exit codes with their meaning, and one example, in the order of doc 09
- [x] For every command, `pgm <command> -h`, `pgm <command> --help` and `pgm help <command>` print the same text to stdout, nothing to stderr, and exit with 0
- [x] `pgm setup --help`, `pgm setup typst --help`, `pgm help setup` and `pgm help setup typst` print the same text
- [x] A command without flags (`setup typst`, `version`) says so, as doc 09 defines
- [x] `pgm help nosuch` and `pgm help build extra` are usage errors: exit code 2, stdout empty, and the message names the argument
- [x] `pgm help`, `pgm -h` and `pgm --help` still list all commands, and say how to get the help of one command
- [x] Help works outside a project and without Typst, and writes no file

Same facts everywhere:

- [x] A test reads `docs/design/09-cli.md` and checks, for each command, that every flag and exit code that doc 09 names for it is in its help, with the same default. It fails when a flag or an exit code is removed from the help
- [x] The test fails when it finds no section, flag table or exit codes for a command where doc 09 must have them, so a changed form of doc 09 cannot make it pass without checking anything
- [x] A test checks that every flag that a command defines is in its help, and that the help names no flag that the command does not define. It takes the flags from the `flag.FlagSet`, not from a list in the test
- [x] The tests cover all commands of the command table without a list of names in the test. A command that is in doc 09 but not in the table is accepted only if doc 09 marks it as not available
- [x] The example of each command is parsed without a usage error
- [x] The purpose, usage, flags, exit codes and example of a command are written in one place in `internal/cli`; the command list of `pgm help` uses the same purpose
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CLI-2, INV-CLI-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups


- [ ] new-task: add `--strict` to `pgm build` (warnings become errors, as in `pgm check`). Owner decision of 2026-12-30: wanted, but not part of this task. Docs 01 (Error policy) and 09 (Rules for flags) say that it is not yet available in `pgm build`; also reported in the follow-ups of task 022
- [ ] later: the help prints `(default: none: the project name)` for the flags without a fixed default (`--name`, `--title`, `--author`, `--template`, `--typst-path`). This follows doc 09 (Form of a default; Help: "The texts are those of the Command reference"), but `default: none: null, not set` for `--author` is hard to read. Let doc 09 (Help) define a form without `none: `, then change `optional` and `typstPath` in `internal/cli/flags.go` and `describedBy` in `internal/cli/help_doc_test.go`
- [ ] later: `prepareConfig` in `internal/scaffold/add.go` returns the raw error of `f.Close()`, which `scaffoldError` would report as an internal error with exit code 4. Doc 09 is right not to list 4 for `pgm add`: a file that cannot be replaced is `E-ADD-WRITE`, exit code 1. Wrap it with `cannotAdd(name, "write", err)`. In practice the close of a file without writes does not fail
- [ ] later: no test finds a flag that is in the flag table and in the `FlagSet`, but missing from the usage line of doc 09 and of the command. All usages are complete today (checked by reading). It matters for the new-task `--strict` in `pgm build`: compare the flags in the usage with the table, unless the usage has `[flags]`
- [ ] later: the comment of `defaultLanguage` in `internal/cli/init.go` names doc 11 for the default of `--lang`, which is now only in doc 09 (Command reference)
