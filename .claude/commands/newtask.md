---
description: Add a new task, change or bug to the backlog (next unique number)
argument-hint: <feature|change|bug> <description>
---

Add a backlog item for: $ARGUMENTS

1. Call the `backlog-manager` subagent explicitly. Give it the full text above. For a bug include reproduction steps, expected and actual result if the owner gave them; if they are missing, ask the owner before calling the agent.
2. Relay its report unchanged: number, file, dependencies, whether it can start now, changed dependencies, documents that need `doc-keeper`.
3. Do not implement the task. Do not start it. Do not commit.
