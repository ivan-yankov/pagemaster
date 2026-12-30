# 034. `pgm add` (optional)

**Depends on:** 033  
**Read (design docs):** `docs/design/11-project-layout.md` (Adding content files, INV-ADD-1..7), `docs/design/09-cli.md` (Output and errors of `pgm add`), `docs/design/01-architecture.md` (Dependency rules, Error policy), `docs/design/03-source-format.md` (Front matter, Block directives, Context checks)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Add a chapter or appendix file and register it in `pgm.yml`.

## Scope

- `pgm add chapter <slug>` creates `chapters/NN-<slug>.md`; `pgm add appendix <slug>` creates `appendices/<letter>-<slug>.md` (doc 11, Adding content files; D-67)
- Text-level insertion of the new file into `content:` in `pgm.yml`: an appendix at the end, a chapter directly before the file with `{appendix}`

## Out of scope

Optional (MAY).

## Acceptance (each item is a test or a verifiable result)

- [x] File `chapters/NN-<slug>.md` created with next number and a heading
- [x] File `appendices/<letter>-<slug>.md` created with next letter and a heading; `{appendix}` only if the document has none
- [x] `content:` list updated by text-level insertion at the place defined in doc 11; comments and order preserved
- [x] Refuses to overwrite an existing file, also one that appears between the checks and the write (tested between these two steps, because the next number is always free in a normal run)
- [x] A chapter that would come before a first file with front matter (also an empty block) is `E-ADD-CONTENT`, and nothing is written
- [x] Each `E-ADD-*` case has the position and hint of doc 09
- [x] Errors that only the semantic checks of `pgm check` find do not stop `pgm add`; with several `{appendix}` the first one counts
- [x] INV-ADD-1..7 each tested

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (doc applied) later: doc 11 (Order of work, INV-ADD-6, INV-ADD-7) does not cover the temporary file fully. If the replacement of `pgm.yml` and the cleanup both fail, the message must name what is left, so it contains the random name `pgm.yml.<random>.tmp` (`internal/scaffold/add_write.go`, `os.CreateTemp`); INV-ADD-7 and INV-CLI-2 (doc 09) should state this exception. An interruption can also leave this temporary file, not only an unlisted content file. Fix the doc; the code can stay
- [x] (code: reported) later: `E-CFG-READ` for an unreadable `pgm.yml` has no hint, although docs 01 (Error policy) and 09 (Error format) require one. `keyPositions` in `internal/project/project.go` returns its own error without `Hint` in place of the one from `config.LoadPGM`, which has it. Existing code outside the Scope; it affects every command that loads a project
- [x] (doc applied) later: doc 01, Dependency rules, says that `scaffold` reads the project "through `internal/project`" for `pgm add`, but `internal/scaffold/add.go` also reads `pgm.yml` directly for the text edit and lists `chapters/` and `appendices/` itself. Make the wording exact
