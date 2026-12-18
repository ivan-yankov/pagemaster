---
description: Review a finished or in-progress backlog task with design-reviewer (read-only)
argument-hint: <task number, e.g. 012>
---

Review backlog task $ARGUMENTS without changing any file.

1. Find `docs/implementation/backlog/$ARGUMENTS-*.md`. If it does not exist, stop.
2. Call the `design-reviewer` subagent explicitly. Give it the task file path and tell it to inspect `git status` and `git diff`.
3. Relay its verdict (PASS or FAIL) and its numbered findings unchanged, blocking findings first.
4. Do not fix anything and do not change the task status.
