---
description: Run one backlog task end to end (status, agents in order, checks, status)
argument-hint: <task number, e.g. 012>
---

Run backlog task number $ARGUMENTS. Follow these steps in order and do not skip any.

1. Validate the argument. It must be a three-digit number and exactly one file `docs/implementation/backlog/$ARGUMENTS-*.md` must exist. Otherwise stop and say what is wrong.
2. Read `docs/implementation/README.md`.
   - If the task status is `done`, stop and ask whether to redo it.
   - If the task status is `doing`, this is a RESUME of interrupted work. Do not start over. Before step 3 run `git status --short` and `git diff --stat`, run the tests, and read which acceptance boxes are ticked. Continue from the first agent in the task's Agents line whose output is missing or failing. Do not rewrite or delete tests or code that already pass. Say in one line what already exists and where you continue.
   - For every task in its "Depends on" line, check that the status is `done`. If any is not, list them and stop.
3. Set this task's status to `doing` in the table of `docs/implementation/README.md`.
4. Read the task file and ONLY the design docs it lists. Do not read other design docs.
5. For a task of type `bug`, `test-writer` must first write a regression test and you must confirm that it fails before any fix.
   Run the agents named in the task's "Agents" line, in that order. Call each one explicitly as a subagent and give it the task file path and the Scope. Run them one at a time: wait for each agent to finish and read its result before calling the next. Do not run agents in the background or in parallel. Do not do their work in the main session. Spike tasks use `spike-researcher` then `doc-keeper`.
6. For tasks with Go code run `go vet ./... && go test ./...` and report the result. Tests that need Typst may be skipped; say so.
7. Go through every box in the task's "Acceptance" list. Tick a box (`[x]`) only when you verified it with a command output or a file you can name. Leave other boxes `[ ]`.
8. Findings. `design-reviewer` writes its own findings into the `## Follow-ups` section at the end of the task file (it records each as `- [ ] fix-now: ...` or `- [ ] later: ...`). If the task has no `design-reviewer`, you append the findings you have yourself in the same format. Then:
   - Fix every `fix-now` line in ONE round only (tests first, then code, then re-run the tests). A line is `fix-now` when the code gives a wrong result without an error, when an acceptance item or invariant has no test, or when code and design docs, or two design docs, contradict each other. Fix the side that is wrong; documents go through `doc-keeper`; if it is unclear which side is wrong, ask the `architect` subagent. After fixing, change the line to `- [x] (fixed)`.
   - Leave `later` lines unchecked. Do not fix them and do not create tasks.
   - If a finding needs its own session or blocks a later task's acceptance, write it as `- [ ] new-task: ...` in Follow-ups and list it in the report so the owner can run `/newtask`.
   - Anything new found during the fix round is appended as `- [ ] later: ...`; do not fix it.
9. Set the status to `done` only if every box is ticked and no `fix-now` line is unchecked. Otherwise leave `doing`.
10. Do not commit. Do not start another task. Do not change files outside the task's Scope, except documentation changes made by `doc-keeper`.

Final report (short):
- status set (`doing` or `done`)
- files changed
- test result
- reviewer verdict (if any)
- unticked acceptance boxes and why
- Follow-ups: read the `## Follow-ups` section back from the task file and quote it verbatim with the file path (write "none" if empty); list the `new-task` lines separately. Nothing may be left only in the chat.
- Manual check card: if the task produces visible output (PDF, CLI output, error messages), add a section titled "Manual check card" with a table with exactly these columns:

  | # | command to run | what I must see | file to open |
  |---|---|---|---|

  - "command to run" is exact and runs from the repo root; "what I must see" is concrete and one line; "file to open" is filled only if there is one.
  - Max 5 rows. Only things a human must judge by eye; do not list what tests already check.
  - The commands must already exist. If one is missing, create a script under `scripts/` (allowed even if outside the task's Scope) and run it once yourself to confirm that it works.
  - If the task has nothing to check by eye, write "No manual check" instead of the table.
