# PageMaster: instructions for Claude Code

Typesetting system: Markdown + YAML config -> Typst -> PDF. Go CLI `pgm`.

## How to work
- `/status` shows progress and the next task. `/task NNN` runs one task end to end. `/review NNN` reviews it. `/newtask <feature|change|bug> <text>` adds a backlog item with the next unique number. Commands are in `.claude/commands/`. The owner's guide is `docs/implementation/workflow.bg.md`.
- The procedure is in `.claude/commands/task.md`. In short: read `docs/implementation/README.md`, check dependencies, read the task file and only the design docs it lists, run its subagents (`.claude/agents/`) in the named order, run tests, tick only verified acceptance boxes, set `done` only if all pass.
- Do not commit and do not start another task unless asked.

## Rules
- English only: code, comments, docs, commit messages (exceptions: `*.bg.md` files and `docs/user/bg/`).
- `docs/design/` is the source of truth. If code and design disagree, stop; use `doc-keeper` to fix the doc first.
- Every invariant `INV-*` has a test named `TestINV_<AREA>_<n>`.
- Follow package boundaries in `docs/design/01-architecture.md`; ask before adding a dependency.
- Never hand-edit `build/` output. Never put unescaped text into Typst markup.
- Do not create directories that no task uses.

## Documentation map
`docs/README.md` explains the four areas: requirements, design, implementation backlog, user documentation.
