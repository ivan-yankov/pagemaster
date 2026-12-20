---
description: Collect and process the Follow-ups of a finished stage or a range of tasks
argument-hint: <stage letter such as B | task range such as 005-010>
---

Process the follow-ups of: $ARGUMENTS

1. Determine the tasks. A letter means the tasks listed under that stage heading (`### B. ...`) in `docs/implementation/README.md`. A range `NNN-MMM` means those numbers. Only tasks with status `done` are processed; list any that are not and continue with the rest.
2. Read the `## Follow-ups` section of every processed task file. Collect only unchecked lines (`- [ ]`). If there are none, say so and stop.
3. Classify each line as DOC (documentation wording or a missing statement in a design doc, requirement or user doc) or CODE.
4. DOC lines: call the `doc-keeper` subagent once with the complete list. Documentation only; it must follow the existing documents and apply each line. Then change each processed line to `- [x] (doc applied)` in its task file. Changing these check boxes is the only edit allowed in a `done` task file.
5. CODE lines: do not fix anything. For each line give the task number, a one-line description, a recommendation (ignore or do) and one sentence why. Then produce ready-to-paste commands:
   - ONE bundled `/newtask change <stage> cleanup: <short list of the small items>` for all small code items you recommend doing (at most about 5 items, all small, in the same area);
   - a separate `/newtask bug ...` or `/newtask change ...` line only for an item that needs its own session.
   Change each processed CODE line to `- [x] (code: reported)`.
6. Do not create tasks, do not change code, do not commit.

Final report (short): counts per class, files changed by doc-keeper, then the CODE table with recommendations and the ready-to-paste `/newtask` lines.
