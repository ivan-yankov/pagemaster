# 033. Templates and `pgm init`

**Depends on:** 022, 020, 025, 028, 029, 030, 031, 049, 056, 058, 059  
**Read (design docs):** `docs/design/11-project-layout.md`, `docs/design/09-cli.md`, `docs/design/02-repository-structure.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Create document projects from embedded templates.

## Scope

- `assets/templates/article`, `assets/templates/book` with `layout.yml`, `styles.yml`, `scaffold/` directories
- `internal/scaffold/`, `pgm init <type> [dir]` with flags from design doc 11
- The sample title page has the document title as a paragraph with its own style, not as `# Title`, because a heading in `.titlepage` is numbered and has a TOC entry (D-54)

## Acceptance (each item is a test or a verifiable result)

- [x] INV-INIT-1..7 each tested
- [x] A fresh `article` and a fresh `book` project pass `pgm check` and build without edits (build test skipped without Typst)
- [x] `--dry-run` lists files and writes nothing
- [x] Same arguments give byte-identical output
- [x] No file list is hard-coded in Go
- [x] `internal/config` exports a loader for the built-in template layer (`layout.yml`, `styles.yml`), and `pgm check` works with `template: article` and `template: book`

## Invariants covered

INV-INIT-1 to INV-INIT-7, INV-CLI-4

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a `layout.yml` or `styles.yml` in the `scaffold/` of a local type silently wins over `--template` (`projectFiles` in `internal/scaffold/template.go`). Checked: with `templates/my/scaffold/layout.yml`, `pgm init my d --template book` exits 0, writes the layout of `my`, and sets `template: "book"`. Doc 11 says that `--template` gives both files, that `{{template}}` names their source, and that they are copied unchanged (the scaffold copy gets placeholders replaced). No doc allows this case and no test covers it. Define it in doc 11 (suggested: refuse such a scaffold file with an error), then fix the code and add a test
- [x] (fixed) fix-now: INV-INIT-7 (doc 11) and doc 02, "Placement rules", say that everything `init` creates comes only from `scaffold/`, but doc 11, "Templates", and the code take `layout.yml` and `styles.yml` from the root of the template, and these two names are in Go (`projectFiles` in `internal/scaffold/template.go`). Doc 02 also names only `assets/templates/<type>/scaffold/`, although local templates are allowed (D-66). Correct both texts: the files of `scaffold/`, plus `layout.yml` and `styles.yml` of the template
- [x] (fixed) fix-now: doc 11, "Templates", lists optional `fonts/` and `locales/` of a template, but "Placeholders" says that such files belong in `scaffold/`, and neither `init`, `check` nor `build` reads the two directories, so they are ignored without a message. Remove them from the definition of a template, or define who uses them (also an open line in task 042)
- [x] (code: reported) new-task: a `pgm.yml` directly in a local template is still ignored silently, now also by `pgm init` (checked: with `output.file` and an unknown key in `templates/my/pgm.yml`, `pgm init my` and `pgm check --strict` both exit 0). This is the open new-task line of task 042, "before or in 033". It needs an error code in doc 04 first; cover `init`, `check` and `build`
- [x] (code: reported) later: after a failed write (for example a full disk) the incomplete file stays, and the next run with `--force` keeps it and exits 0. Checked with a file size limit: `article.md` was cut at 1024 bytes and the second run printed `keep article.md`. Remove the incomplete file in `writeFile` (`internal/scaffold/target.go`)
- [x] (doc applied) later: doc 09, "Errors of `pgm init`": say that a missing permission or a full disk is found only while writing, so `--dry-run` does not report it and some files may already exist; and add to `E-INIT-WRITE` the cases that the code also reports with it: a template file that cannot be read, and a target directory that cannot be read
- [x] (code: reported) later: the output name rule of doc 04 is written twice, in `internal/scaffold/values.go` (`nameProblem`, `maxName`, `isControlOrLineSeparator`) and in `internal/project/output_name.go`, so they can drift apart. Export one check from `internal/project`, which `scaffold` already imports
- [x] (code: reported) later: `--title " "` is accepted, and the book then has no title page, without a message (checked: `body.typ` starts with the preface when title and author are both a space). Treat a value of only white space as not given, or refuse it (doc 11)
- [x] (doc applied) later: `pgm init article dir --force` writes `template: "article"` also when `dir/templates/article/` exists, so `check` and `build` use that local template and not the built-in one. INV-INIT-4 does not cover `--force`, but doc 11 can mention it
- [x] (fixed) later: doc 11, "Templates", does not say that `layout.yml` and `styles.yml` are optional in a local template; the code skips a missing one without a message
- [x] (code: reported) later: the comment above `template:` in both `scaffold/pgm.yml` files says "Built-in template", but the key also accepts a local template in `templates/` (doc 11), for which the book project has a directory
- [x] (doc applied) later: R-GEN-8 (requirements, BG and EN) and D-13 (doc 00) still say "from embedded templates" only; D-66 also allows local ones. Align the wording
- [x] (doc applied) later: the generated YAML files point to `docs/user/en/configuration.md`, which is an empty outline until task 037. That task must describe the nested keys, as INV-INIT-5 promises
- [x] (code: reported) later: the comment of `BuiltinTemplates` in `internal/project/project.go` gives an outdated reason for the fixed names: both templates now have `layout.yml` and `styles.yml`, and `assets.go` embeds dot files
- [x] (code: reported) later: in a fresh book the running header (`{chapter}`) of the Contents page shows "Preface" and that of the References page shows "Deviations", the previous chapter, because the titles of `{toc}` and `{bibliography}` do not count as chapters. Seen in the PDF of the sample book; decide in the design doc for headers whether these titles should update the header
- [x] (doc applied) later: doc 02, "Placement rules", repeats INV-INIT-7 without "each only if the template has it", which doc 11 now says about `layout.yml` and `styles.yml` of a local template
