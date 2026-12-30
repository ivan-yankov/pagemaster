---
description: Write or convert PageMaster text with the pgm-author agent (write, import, export).
argument-hint: write <topic, language, length> | import <file.md> | export <file.pgm.md> [plain|html|latex|docx]
---

Call the `pgm-author` agent for the request in `$ARGUMENTS`. Run it in the foreground, once. Do not change any file yourself, and do not commit.

Read the first word of `$ARGUMENTS`:

- `write <free text>`: the rest is the request (topic, language, length, optional target path). Tell the agent: "Task 1: write a new .pgm.md from this request: <rest>". If no path is given, the file is `./<short-slug>.pgm.md` in the current directory. Do not edit `pgm.yml`; in your reply give the line the owner must add to `content:`.
- `import <file.md>`: Tell the agent: "Task 2: convert <file.md> to .pgm.md". The result is the same name with `.pgm.md`, next to the source.
- `export <file.pgm.md> [format]`: Tell the agent: "Task 3: convert <file.pgm.md> to <format>". The format is `plain` unless another one is given (`html`, `latex`, `docx`).

If `$ARGUMENTS` is empty, or the first word is none of these, print the three usage lines above and stop. Do not ask questions.

Pass the agent the exact paths as the owner wrote them. If a named source file does not exist, say so and stop; do not search for another file.

Final reply: what the agent reported (the file written, whether `pgm check` passed, the "Not converted" list), in at most 10 lines.
