# 062. `{chapter}` on the Contents and References pages

**Type:** bug  
**Depends on:** 024, 027, 030, 033, 035  
**Read (design docs):** `docs/design/06-page-layout.md` (Placeholders; TOC, lists of figures and tables; Alphabetical index; Bibliography), `docs/design/08-typst-backend.md` (Emission rules, Library responsibilities), `docs/design/00-overview.md` (D-22, D-45, D-55, D-56, D-57, D-69), `docs/design/12-testing.md`  
**Agents:** test-writer -> typst-engineer (+ go-implementer for Go parts) -> doc-keeper (user documentation) -> design-reviewer

## Problem

Task 033 has a follow-up for this, seen in the PDF of the sample book.

Affected components: `pm-chapter`, `pm-draw-toc`, `pm-draw-list`, `pm-draw-index` and `pm-draw-bibliography` in `assets/typst/pgm.typ` (tasks 027, 024, 029, 032, 030). The header of the `book` template uses `{chapter}` (task 033).

Reproduce:

1. Create a book with `pgm init book`, or use any project with `{chapter}` in `layout.header`, and `{toc}` or `{bibliography}` on a new page after a level-1 heading.
2. Run `pgm build` and look at the header of the Contents and References pages.

Actual: the header shows the previous chapter. In the sample book of task 033 it is "Preface" on the Contents page and "Deviations" on the References page.

Expected: `{chapter}` prints the title of the section, for example "Contents" or "References" (doc 06, Placeholders). The same holds for the titles of `{lof}`, `{lot}` and `{index}`, which have the same fault.

## Goal

The titles of `{toc}`, `{lof}`, `{lot}`, `{index}` and `{bibliography}` set `{chapter}` as doc 06 (Placeholders) says.

## Decision

Owner decision of 2026-12-30 (D-69): the titles of all five directives update `{chapter}`. They remain non-headings in every other respect. The rule is in doc 06, Placeholders.

The owner did not decide these details; they follow from the existing rule for level-1 headings:

- the first title or level-1 heading on a page wins;
- a title stays in force until the next title or level-1 heading;
- a title in a fenced div counts, like a heading there (doc 06, Title page, abstract, keywords).

Open question: a project locale file can set a label to an empty string (`contents: ""`), so the directive has no visible title. The design docs do not say whether such a label is valid, or what `{chapter}` prints then. Do not choose a behaviour in the code: ask the owner.

## Scope

- `assets/typst/pgm.typ`: `pm-chapter` and the drawing of the titles of the five directives
- `internal/emit`: only if the implementation needs other output in `body.typ`
- Tests in `internal/cli` and `internal/emit`
- `docs/user/en/configuration.md` and `docs/user/bg/configuration.md`: the row `{chapter}` in the table of placeholders

## Out of scope

- Any change to `docs/design/` (the decision is already recorded there)
- Making these titles headings: they keep no number, no entry in the table of contents and no scope (doc 06, D-69)
- New configuration keys or placeholders

## Acceptance (each item is a test or a verifiable result)

- [ ] A regression test that reproduces the bug, with `{toc}` and `{bibliography}` each on a new page after a chapter, fails before the fix and passes after. `{chapter}` prints the labels `names.contents` and `names.bibliography`
- [ ] Test: `{lof}`, `{lot}` and `{index}`, each on a new page after a chapter, give the labels `names.list_of_figures`, `names.list_of_tables` and `names.index`
- [ ] Test: with a title and a level-1 heading on the same page, in both orders, the first one on the page wins, and the last one is in force on the next page
- [ ] Test: the second page of a long table of contents and of a long bibliography, and a page of text after them without a new level-1 heading, show the title; the page of the next chapter shows that chapter
- [ ] Test: with `{toc}` before the first level-1 heading, `{chapter}` is empty on the pages before the title and prints the title from its page on
- [ ] Test: a directive in a fenced div sets `{chapter}` like one outside it
- [ ] Test: a title that moves to the next page with its first entry (`keep_with_next`) sets `{chapter}` on the page where it is printed
- [ ] Test: a label changed in `locales/<lang>.yml` is printed by `{chapter}`
- [ ] Test: `{chapter}` in the footer gives the same text as in the header
- [ ] The titles of all five directives still have no number, no entry in the table of contents and no scope, and the gaps around them do not change
- [ ] The row `{chapter}` in `docs/user/en/configuration.md` and `docs/user/bg/configuration.md` (line 107 in both) says that the titles of the five directives count too; both files change together
- [ ] `TestIntegrationChapter` and `TestIntegrationChapterOfMovedHeading` stay green
- [ ] The headers of the Contents and References pages of `examples/book` were checked in the built PDF
- [ ] `go vet ./... && go test ./...` is green

## Invariants covered

INV-BE-3 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
