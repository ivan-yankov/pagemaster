# Documentation map

Four areas, separated by purpose. Agents are defined outside `docs/`, in `.claude/agents/`.

| Area | Directory | Answers | Audience |
|---|---|---|---|
| Requirements | `requirements/` | What must the system do? (Bulgarian and English, plus deferred work) | owner, agents |
| Design | `design/` | What is the system? Architecture, rules, invariants, technical spec | developers, agents |
| Implementation | `implementation/` | In what order and how do we build it? Numbered backlog of tasks | developers, agents |
| User documentation | `user/` | How do I write documents with it? | end users |

Outside `docs/`:

| Item | Location | Purpose |
|---|---|---|
| Agent definitions | `.claude/agents/` | Claude Code subagents: who does what, which docs they read |
| Slash commands | `.claude/commands/` | `/task`, `/status`, `/review`, `/newtask`, `/followups`: the working procedure; `/gitmsg`, `/gittaskmsg`: commit messages; `/author`: write or convert PageMaster text |
| Owner's working guide (Bulgarian) | `implementation/workflow.bg.md` | how to work with Claude Code on this project |
| Entry instructions | `CLAUDE.md` | Short rules and the starting point for Claude Code |
| Examples | `examples/` | Full sample projects (user-facing and integration tests) |

## Where to start

- To understand the system: `requirements/requirements.en.md`, then `design/00-overview.md`.
- To build it: `implementation/README.md`. Take the lowest-numbered `todo` task whose dependencies are all `done`; `/status` shows it.
- To use it, in English: [`user/en/overview.md`](user/en/overview.md).
- To use it, in Bulgarian: [`user/bg/overview.md`](user/bg/overview.md).
