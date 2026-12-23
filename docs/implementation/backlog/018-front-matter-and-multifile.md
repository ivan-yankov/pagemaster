# 018. Front matter and multi-file content

**Depends on:** 012, 010  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/11-project-layout.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Read front matter and assemble several content files into one document.

## Scope

- `internal/md/frontmatter.go`, assembly in `internal/md/parse.go` driven by `internal/project`

## Acceptance (each item is a test or a verifiable result)

- [x] Front matter fields title, subtitle, author (string or list), date, keywords, abstract
- [x] Files are concatenated in `content:` order at block level; positions stay per file
- [x] Labels are global across files; duplicates across files are reported
- [x] Unknown front matter key is a warning

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) `project.Load` rejects absolute `content` and `bibliography` paths with `E-PRJ-MISSING-FILE`, against doc 11 (D-28): `missingFile` always joins with the project directory
- [x] (code: reported) new-task: decide the single source of `title` and `author` (front matter in doc 03, or `pgm.yml` in doc 04 and INV-INIT-6), and what happens when both are set, before 027 and 033 (owner decision)
- [x] (code: reported) new-task: (already open in the Follow-ups of 012 and 017; the text is changed silently, so settle it soon) doc 03 lists only `#` to `######` headings and says `---` stays literal text, but the parser accepts setext headings (`internal/md/parse.go`, `newParser`), so text followed by a `---` line becomes a level-2 heading
- [x] (fixed) `md.ParseFiles` (`internal/md/parse.go`, `bytes.TrimPrefix` before `splitFrontMatter`) strips a byte order mark and `parse` strips one again, so a second U+FEFF at the start of a file without front matter is dropped without an error; doc 03 says it is an ordinary character there, and `md.Parse` keeps it. No test covers it
- [x] (fixed) `Project.ParseContent` (`internal/project/content.go`) reports `E-PRJ-MISSING-FILE` at the content file without a line, also for a file that exists but cannot be read; doc 04 ("Project error codes") defines the code only for a missing file or a directory, at the line:col of the `content:` key. Align code and doc, and add a test for the unreadable-file path (it has none)
- [x] (doc applied) later: doc 03 ("Front matter") does not say that a repeated key keeps its first value, that valid items beside an invalid list item are kept, that aliases are resolved, or that a block holding only `~` is an error; no test fails if the last value of a repeated key wins
- [x] (code: reported) later: for an unknown YAML anchor in front matter, `locate` (`internal/md/frontmatter.go`) reports the first place where `*name` occurs, so an earlier comment or string gives the wrong line
- [x] (doc applied) later: for some structural YAML errors in front matter (an unclosed `[`, a `- c` line inside a mapping) the reported line is where the enclosing list or mapping starts, not the faulty line; say so in doc 03 or in the message
- [x] (code: reported) later: use `E-PRJ-READ` when the `.bib` file cannot be read (task 020)
- [x] (code: reported) later: `missingFile` (`internal/project/project.go`) reports every `os.Stat` failure as "does not exist", which is misleading when a parent directory has no access permission
- [x] (doc applied) later: a U+FEFF at the start of the YAML block (directly after the opening `---` line) is dropped by the YAML library without an error; doc 03 says it is an ordinary character there. No test covers it
