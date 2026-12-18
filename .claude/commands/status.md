---
description: Show backlog progress, the next task, blocked tasks and inconsistencies
allowed-tools: Read, Grep, Glob
---

Read `docs/implementation/README.md` and every file in `docs/implementation/backlog/`. Do not change any file.

Report:
1. Counts: `done`, `doing`, `todo`.
2. Tasks with status `doing`.
3. The next task: the first `todo` task (lowest number) whose dependencies are all `done`. Give its number, title and the command to run it (`/task NNN`).
4. Blocked tasks that are next in number order but have unfinished dependencies: list the missing dependencies.
5. Inconsistencies:
   - a task marked `done` that still has unticked acceptance boxes in its file;
   - a task marked `todo` whose acceptance boxes are all ticked;
   - a status value other than `todo`, `doing`, `done`;
   - a task file missing from the table or a table row without a file;
   - a duplicate task number or a number reused for a different task.

Keep the answer under 25 lines. Use a short table for items 2-4.
