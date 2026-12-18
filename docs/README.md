# Documentation map

Four areas, separated by purpose. Agents are defined outside `docs/`, in `.claude/agents/`.

| Area | Directory | Answers | Audience |
|---|---|---|---|
| Requirements | `requirements/` | What must the system do? (Bulgarian and English, plus deferred work) | owner, agents |
| Design | `design/` | What is the system? Architecture, rules, invariants, technical spec | developers, agents |
| Implementation | `implementation/` | In what order and how do we build it? Numbered backlog of tasks | developers, agents |
| User documentation | `user/` | How do I write documents with it? Guides, syntax, examples (Bulgarian in `user/bg/`, English in `user/en/`) | end users |

Outside `docs/`:

| Item | Location | Purpose |
|---|---|---|
| Agent definitions | `.claude/agents/` | Claude Code subagents: who does what, which docs they read |
| Slash commands | `.claude/commands/` | `/task`, `/status`, `/review`, `/newtask`: the working procedure |
| Owner's working guide (Bulgarian) | `implementation/workflow.bg.md` | how to work with Claude Code on this project |
| Entry instructions | `CLAUDE.md` | Short rules and the starting point for Claude Code |
| Examples | `examples/` | Full sample projects (user-facing and integration tests) |

## Where to start

- To understand the system: `requirements/requirements.en.md`, then `design/00-overview.md`.
- To build it: `implementation/README.md`, take the first task that is `todo`.
- To use it: `user/README.md` (documents appear as task 037 is done).
