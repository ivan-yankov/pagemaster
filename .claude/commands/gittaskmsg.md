---
description: Generate git commit message for the current task
argument-hint: <task number, e.g. 012>
---

Run backlog task number $ARGUMENTS. Follow these steps in order and do not skip any.

1. Validate the argument. It must be a three-digit number and exactly one file `docs/implementation/backlog/$ARGUMENTS-*.md` must exist. Otherwise stop and say what is wrong.
2. Use `commit-message-generator` to generate a git commit message for the current changes.
3. Add task number as prefix of type `TNNN: ` where `NNN` is the task number from $ARGUMENTS.
4. Show message in easy to select and copy format.
5. Do not commit. Do not start another task.
