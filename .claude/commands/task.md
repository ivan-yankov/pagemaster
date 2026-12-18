---
description: Run one backlog task end to end (status, agents in order, checks, status)
argument-hint: <task number, e.g. 012>
---

Run backlog task number $ARGUMENTS. Follow these steps in order and do not skip any.

1. Validate the argument. It must be a three-digit number and exactly one file `docs/implementation/backlog/$ARGUMENTS-*.md` must exist. Otherwise stop and say what is wrong.
2. Read `docs/implementation/README.md`.
   - If the task status is `done`, stop and ask whether to redo it.
   - For every task in its "Depends on" line, check that the status is `done`. If any is not, list them and stop.
3. Set this task's status to `doing` in the table of `docs/implementation/README.md`.
4. Read the task file and ONLY the design docs it lists. Do not read other design docs.
5. For a task of type `bug`, `test-writer` must first write a regression test and you must confirm that it fails before any fix.
   Run the agents named in the task's "Agents" line, in that order. Call each one explicitly as a subagent and give it the task file path and the Scope. Run them one at a time: wait for each agent to finish and read its result before calling the next. Do not run agents in the background or in parallel. Do not do their work in the main session. Spike tasks use `spike-researcher` then `doc-keeper`.
6. For tasks with Go code run `go vet ./... && go test ./...` and report the result. Tests that need Typst may be skipped; say so.
7. Go through every box in the task's "Acceptance" list. Tick a box (`[x]`) only when you verified it with a command output or a file you can name. Leave other boxes `[ ]`.
8. Set the status to `done` only if every box is ticked and, when `design-reviewer` is in the Agents line, it returned PASS. Otherwise leave `doing`.
9. Do not commit. Do not start another task. Do not change files outside the task's Scope, except documentation changes made by `doc-keeper`.

Final report (short):
- status set (`doing` or `done`)
- files changed
- test result
- reviewer verdict (if any)
- unticked acceptance boxes and why
