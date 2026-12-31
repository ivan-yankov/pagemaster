---
description: Check or update the user documentation (docs/user/en and docs/user/bg) with the user-docs agent.
argument-hint: check | update [topic] | split <file>
---

Call the `user-docs` agent for the request in `$ARGUMENTS`. Run it in the foreground, once. Do not change any file yourself, and do not commit.

Read the first word of `$ARGUMENTS`:

- `check` (also when `$ARGUMENTS` is empty): tell the agent "Mode check: change nothing, report".
- `update [topic]`: tell the agent "Mode update" and pass the topic as written, if there is one.
- `split <file>`: tell the agent "Mode split <file>: the owner confirms this split". Without a file name, print the usage line and stop.

For any other first word, print the three usage lines above and stop. Do not ask questions.

Final reply: the agent's report, in at most 15 lines. Then one line: "Review with `git diff --stat`, run `go test ./... -count=1`, then commit."
