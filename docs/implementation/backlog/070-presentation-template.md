# 070. Built-in template `presentation`

**Type:** change  
**Depends on:** 027, 028, 033, 035, 037, 067, 068, 069  
**Read (design docs):** `docs/design/00-overview.md` (Decision log: D-52, D-54, D-66, D-73, D-74, and the decisions of task 069), `docs/design/02-repository-structure.md`, `docs/design/03-source-format.md` (Front matter, Block directives, Figures), `docs/design/04-config-and-styles.md` (Styles, Inheritance, Spacing model), `docs/design/05-numbering-and-lists.md` (Global offsets, Layout model), `docs/design/06-page-layout.md`, `docs/design/09-cli.md` (`pgm init`), `docs/design/10-fonts-and-i18n.md` (Fonts), `docs/design/11-project-layout.md`, `docs/design/12-testing.md`  
**Agents:** doc-keeper -> test-writer -> typst-engineer (+ go-implementer for Go parts) -> user-docs -> design-reviewer

## Problem

`pgm init` has two built-in types, `article` and `book`. There is no template for slides.

## Goal

`pgm init presentation` creates a slide-deck project. The output stays a PDF. Every page is one screen-shaped slide of 254 mm x 143 mm (16:9), so any PDF viewer can page through it with one key.

## Before starting

Let `doc-keeper` do the step in Scope 5, before the tests and the code.

### Decided by the owner

1. **Page:** 254 mm x 143 mm, no header, small slide number at the bottom right, no table of contents, no heading numbers (setting of task 069).
2. **Slides:** every level-1 and every level-2 heading starts a slide and is its title (setting of task 069). A level-1 title is larger than a level-2 title; otherwise it is a normal slide title. A document may have only level-2 headings. `{pagebreak}` starts a slide without a heading.
3. **Title slide:** a `::: {.titlepage}` block in the content file with title, author and date. `init` writes the title and the author; the user types the date.
4. **Type:** body 28 pt, level-1 titles 48 pt, level-2 titles 40 pt, code about 20 pt, generous spacing in lists. Noto Sans for text, Noto Sans Mono for code.
5. **Fonts:** Noto Sans and Noto Sans Mono are embedded in `pgm`. By the rule of D-73 every new project gets them, also an article or a book.
6. **Overflow:** a slide with too much content flows onto the next page. This is documented; there is no new warning.
7. **Project layout and commands** stay as they are. `presentation` is accepted wherever the built-in types are listed.

From 2 and 3 follows the page count without overflow: title slide + level-1 headings + level-2 headings + slides started by `{pagebreak}`. A level-1 heading directly before a level-2 heading is a slide with only its title.

8. **Element numbers:** figures, tables, schemes and formulas have plain numbers, not prefixed by a chapter number: `pattern: "{n}"` (`"({n})"` for formulas) with `reset_on: never`. These settings exist (doc 05), so no `Figure 0.1` appears.
9. **Slide number:** the title slide counts (`layout.titlepage.counts: true`), so the numbers match the PDF viewer. The title slide itself shows no number (INV-PAGE-4).
10. **Date line:** the plain placeholder `YYYY-MM-DD`, which the user replaces. The sample is in English, like the other samples.
11. **Tall figures:** a tall image can move to the next page and leave its slide title alone (doc 03, Figures). The samples set `width`, and the user docs name the limit.
12. **Citation:** none in the sample; it stays at about 6 slides. Citations still work in a presentation. `{bibliography}` prints a title that is not a heading and starts no slide, so the user docs say to write `{pagebreak}` before it.
13. **`examples/presentation`** stays without fonts. Its test copies the example to a temporary directory, copies the needed families from `assets/fonts` into its `fonts/`, and builds with `ignore_system: true`.

14. **Indentation:** `scope_indent: true` with a small `indent_step`, and no new setting. A level-2 title, its text and its lists share one left edge, and nested lists are indented. Level-1 titles and their text start one step further left. Headings and nested lists share `indent_step` (doc 05, Layout model), so titles of both levels at the margin together with indented nested lists are not possible. Titles without a number have no hanging indent.

No open points.

## Scope

### 1. Template

- `assets/templates/presentation/`: `layout.yml`, `styles.yml`, `scaffold/`. It defines every style that any built-in scaffold uses, and `article` and `book` define those of its scaffold (doc 11, Templates).
- Sizes that fit slides also for captions, table cells, footnotes, quotes and the bibliography, not only body, titles and code.
- Patterns for formulas, figures, tables and schemes without `{h1}`, and `reset_on: never`, as decided.
- `scaffold/pgm.yml` with `fonts: { paths: [fonts], ignore_system: true }`, and comments as INV-INIT-5 says.
- About 6 slides of sample content: title slide, a list, a figure with a caption, a table, a code block, a formula. At least one level-1 and one level-2 title. No citation; doc 11 (INV-INIT-6) must say what the key `bibliography` is for this type.

### 2. Fonts

- `assets/assets.go`, the tests in `assets/fonts_test.go`, `THIRD-PARTY.md`, and the font tests in `internal/cli`. Noto Sans Mono has no italic.
- Check that `scripts/release.sh` picks up the new licence files; it reads the list of embedded files.
- Measure the binary and the fresh projects before and after (Results).

### 3. Places that list the types

- `BuiltinTemplates` in `internal/project/project.go`
- Help text in `internal/cli/init.go` and the error for an unknown type
- Tests that list or count the types, for example `internal/cli/init_helpers_test.go`, `init_layout_test.go`, `examples_test.go`, `user_docs_test.go`, `internal/config/builtin_template_test.go`, `internal/project/project_test.go` and the golden file `check-unknown-template.txt`. Search for more.
- The root `README.md`

### 4. Example

- `examples/presentation/` with about 6 slides, as in Scope 1, without fonts, used by the tests as decided, with its golden files. `TestIntegrationExamplesNumbers` expects at least one caption of every kind, also a scheme, so its rule for this example must be stated.

### 5. Design docs, requirements and future work (one `doc-keeper` step, before the code)

- Doc 11: types, project structure, Templates, INV-INIT-4, INV-INIT-6, INV-ADD-5, Examples
- Docs 02, 04, 06, 09, 10 and 12, where they list the types, the templates, the embedded fonts or the examples
- Doc 00: decisions for the template and the fonts (refines D-73 and D-74)
- Requirements (en and bg): R-GEN-8 and the purpose name only articles and books
- Future work (en and bg): a new entry for presentations, with the next free FW number. It says that the basic template exists, and lists as later work: speaker notes, PPTX output, dark themes, and divider slides with a centred title.

### 6. User docs (en and bg, same structure)

- No new file: the structure fixed in `.claude/agents/user-docs.md` stays.
- How to write slides, including a slide without a heading; the project structure; the command; the fonts that `init` installs
- The two settings of task 069, for every type of document
- How to present: full-screen shortcuts of common PDF viewers. Check each one, or name its source in the report.
- Limits: content that is too long flows on, a tall figure below a title, no speaker notes

## Out of scope

- Speaker notes, PPTX output, dark themes and divider slides with a centred title (future work, Scope 5)
- Transitions and step-by-step slides
- A warning for a slide that overflows
- New commands, flags or configuration keys, and a new project layout
- Changing the fonts or the look of `article` and `book`

## Acceptance

- [x] The `doc-keeper` step of Scope 5 is done before the tests and the code
- [x] `pgm init presentation` creates the project that doc 11 describes, and `pgm check` gives no message on it (test)
- [x] With the real Typst, the unedited project builds without any message, also no `W-FONT-MISSING`, with `ignore_system: true`; the PDF has Noto Sans and Noto Sans Mono (test)
- [x] Every page of the PDF is 254 mm x 143 mm, within a rounding tolerance stated in the test
- [x] The page count equals the rule under "Decided by the owner", for the sample, for a document with only level-2 headings, and for one with both levels (test)
- [x] Level-1 and level-2 headings are the first text on their page, text after a level-1 heading stands on the same slide, and the level-1 title is larger (test)
- [x] `{pagebreak}` starts a slide without a heading, and there is no blank page after the title slide (test)
- [x] The title slide shows title, author and the typed date (test)
- [x] Captions and formulas have plain numbers without a chapter number, and they do not restart at a heading (test)
- [x] A level-2 title, its text and its lists share one left edge, nested lists are indented, and a level-1 title starts one `indent_step` further left (test)
- [x] Headings show no number, there is no header and no table of contents, and the slide number is at the bottom right with the title slide counted (test)
- [x] A slide with too much content continues on the next page, loses no text and gives no message (test)
- [x] Figure, table, code block, footnote, formula and bibliography work in a presentation; the sample figure with its caption and the sample table are on the same page as their slide title (test)
- [x] Each built-in type works with each built-in `--template`, including `presentation` (test)
- [x] `pgm add chapter` and `pgm add appendix` keep a fresh presentation valid (INV-ADD-5 test)
- [x] The embedded fonts are exactly those of the built-in templates, with their licence files, and a fresh project of every type has all of them (test)
- [x] The help, the error for an unknown type and the hint for an unknown template name `presentation` (test)
- [x] `examples/presentation` is checked and built by the example tests, with golden files
- [x] The generated Typst of `examples/article` and `examples/book` is unchanged
- [x] The future-work entry is in both languages and lists the four items of Scope 5
- [x] The user docs (en and bg, same headings and code) say what Scope 6 lists, and the tests of their snippets pass
- [x] The sizes under Results and the manual check card are filled in, and the card is given to the owner
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-INIT-4, INV-INIT-6 and INV-ADD-5 (extended to `presentation`); INV-INIT-1 to INV-INIT-3, INV-INIT-5, INV-INIT-7, INV-PAGE-2, INV-PAGE-4, INV-FONT-1, INV-ARCH-1 and those of task 069 (must stay valid).

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, the manual check card is in the final report, and the status in `README.md` is set to `done`.

## Results (fill in during the task)

| Item | Before | After |
|---|---|---|
| Binary size (`go build`) | 17,508,654 B | 21,145,166 B |
| Fresh `article` project | 4,215,157 B | 7,859,667 B |
| Fresh `book` project | 4,236,327 B | 7,880,837 B |
| Fresh `presentation` project | - | 7,860,420 B |

Project sizes are from `du -sb`, before the first build. The growth is Noto Sans and Noto Sans Mono.

### Manual check card

For the owner. Run from the repo root.

| # | command to run | what I must see | file to open |
|---|---|---|---|
| 1 | `scripts/visual-070.sh` | a list of `create` lines (`overwrite` on a second run) and no warning or error | - |
| 2 | open the PDF full screen and page with one key | 6 slides, one per key press, filling a 16:9 screen; text, titles and code readable from a distance | `build/visual-070/my-slides/build/my-slides.pdf` |
| 3 | - | slide 1: title, author and `YYYY-MM-DD`, well placed, no slide number; slides 2 to 6: small number at the bottom right | the same |
| 4 | - | slide 2 has a larger title, one small step further left than the titles of slides 3 to 6; no heading numbers | the same |
| 5 | - | slides 3 and 4: the figure with its caption and the table fit below their slide titles | the same |

## Follow-ups

- [ ] later: `docs/design/11-project-layout.md` line 202 ("The template `presentation`", row "text at the left edge of its title") says `layout.indent_step` is "smaller than that of `base`" without the unit. It is true in em (0.8em against 1.2em), not in absolute length (22.4pt against 13.2pt). Write "smaller in em", as `TestPresentationTemplateIndentStep` compares it.
- [ ] later: `.claude/agents/user-docs.md` names only the article and the book: line 21 (`pgm init` commands to run), lines 31 and 32 (content of `01-getting-started.md` and `02-project-structure.md`), line 56 (file structures) and line 66 (`examples/`). Add the presentation.
- [ ] later: `.claude/agents/doc-keeper.md` line 12 names a glossary in `docs/user/README.md`, which does not exist (older than this task). Remove the reference or create the glossary.
- [ ] later: `docs/user/en/03-source-syntax.md` and `docs/user/bg/03-source-syntax.md`, section "Slides", say that the slides have no heading numbers, without the exception that headings after `{appendix}` (also from `pgm add appendix`) keep word and number. Only `05-configuration.md` says it.
