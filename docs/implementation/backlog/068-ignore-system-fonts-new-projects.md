# 068. Set `ignore_system: true` in new projects

**Type:** change  
**Depends on:** 033, 037, 067  
**Read (design docs):** `docs/design/00-overview.md` (Decision log: D-14, D-16, D-38, D-66, D-73), `docs/design/04-config-and-styles.md` (pgm.yml sketch, pgm.yml defaults), `docs/design/10-fonts-and-i18n.md` (Fonts), `docs/design/11-project-layout.md` (INV-INIT-4, INV-INIT-5, INV-INIT-6, Templates, Examples shipped in the code repository)  
**Agents:** doc-keeper -> test-writer -> go-implementer -> design-reviewer

## Problem

Owner request: "change set ignore_system: true in new projects".

Since task 067, `pgm init` installs Noto Serif and DejaVu Sans Mono in `fonts/` of every new project. The `pgm.yml` of the built-in scaffolds has `fonts: { paths: [fonts] }`, so the code default `ignore_system: false` applies. If the computer has a system font of the same family and style, Typst uses the system file, without a message (067, Results, Scope 5; measured with Typst 0.15.1 on Linux only). The same new project can therefore give a different PDF on another computer.

## Goal

A project created by `pgm init article` or `pgm init book` has `fonts: { paths: [fonts], ignore_system: true }` in its `pgm.yml`, so it is built with the installed fonts, not with those of the system.

## Before starting

Settle the open points below and let `doc-keeper` change the design docs, before the tests and the code. Ask the owner where a suggestion is not accepted.

### Open points

Settled at the start of the task: all five accepted as suggested (D-74).

Found while this task was written. Every "suggested" is a proposal, not an owner decision.

1. **A font that is only on the system.** If the user sets `font.family` to such a font, the build now gives `W-FONT-MISSING` and uses another font. Before, it worked. Suggested: accept this, and explain it in the comment in `pgm.yml` and in the user docs, with both remedies: copy the font files into `fonts/`, or set `ignore_system: false`.
2. **A character that no available font has** is printed as a box, without a message (known limit, doc 10). Without the system fonts this can happen more often. Suggested: no new message in this task; the user docs say it where they describe new projects.
3. **A built-in type with a local `--template`.** `pgm init article --template mytpl` takes `pgm.yml` from the scaffold of `article`, so it gets `ignore_system: true`, but the styles come from `mytpl` and may name a font that is only on the system. Suggested: the same value for every `--template`, and the user docs say that such a template needs its fonts in the project.
4. **Local types** have their own `scaffold/pgm.yml` and are not affected, although `init` installs the fonts for them too. Suggested: no change in the code; the user docs on local templates recommend the setting.
5. **`examples/`.** Doc 11 calls these projects "as created by `init`", without the installed fonts. With `ignore_system: true` they would not find Noto Serif. Suggested: they keep `fonts: { paths: [fonts] }`, and doc 11 names this second difference.

## Scope

### 1. Scaffolds

- `assets/templates/article/scaffold/pgm.yml` and `assets/templates/book/scaffold/pgm.yml`: the value, and the comment above it. The comment now says "The fonts of the system are used too", which becomes wrong. The new one is short and in English (INV-INIT-5), and says what to do for a font that is only on the system (open point 1).

### 2. Tests

- `internal/cli/init_build_test.go`, `TestINV_INIT_4`: the subtest `build without system fonts` replaces the line `fonts: { paths: [fonts] }` and sets the key itself. It fails once the scaffold changes, and is no longer needed in this form: the unedited project now covers the case.
- `internal/cli/init_layout_test.go`, `TestINV_INIT_6`: checks only `fonts.paths`; it must check `ignore_system` too.
- Look for other tests that assume the `pgm.yml` of the scaffolds. `internal/cli/wide_words_unchanged_test.go` replaces the same line, but in the projects of `examples/`, so it changes only if open point 5 is settled differently.

### 3. Design docs (through `doc-keeper`, before the code)

- Doc 11: INV-INIT-4 ("Without that setting, a system font of the same family may be used"), INV-INIT-6 if it is to name the value, Templates (the sentence on system fonts in the item on the embedded fonts), Examples (open point 5)
- Doc 10, Fonts: new projects set the key, while the code default stays `false`
- Doc 04: a note at `fonts.ignore_system` that the default is `false`, but `pgm init` writes `true`
- Doc 00: a new decision that refines D-73

### 4. User docs (en and bg, same structure)

- `06-fonts-and-language.md`: the three places where `pgm` finds fonts, the paragraph on a font that is both on the computer and in `fonts/`, and "The same result on every computer", which tells the user to turn the system fonts off. Separate new projects from older ones, and cover open points 1 and 2. "Checking fonts" gives the remedies for `W-FONT-MISSING`; add `ignore_system`.
- `05-configuration.md`: the table says that the default is `false`; say that a new project has `true`
- `02-project-structure.md`: local templates (open points 3 and 4)
- `01-getting-started.md`: check the item on fonts

## Out of scope

- The code default of `fonts.ignore_system` (`internal/config`), which stays `false`
- Existing projects: no migration and no message. `pgm init --force` keeps an existing `pgm.yml`; only `--force --overwrite` replaces it, as today
- The projects in `examples/` and their fonts, unless open point 5 is settled differently
- A message for characters that no font has, and any change to `W-FONT-MISSING`, `pgm fonts` or the installed families
- Measuring on macOS which font Typst prefers (067, Follow-ups)

## Acceptance

- [x] The open points are settled and the design docs changed before the tests and the code
- [x] `pgm.yml` of a fresh `article` and `book` has `fonts.paths: [fonts]` and `fonts.ignore_system: true` (test)
- [x] With the real Typst, a fresh `article` and `book`, without any edit, pass `pgm check` and `pgm build` without `W-FONT-MISSING` (`TestINV_INIT_4`); no test edits `pgm.yml` to set the key for this
- [x] The Typst call of `pgm build` in a fresh project has `--ignore-system-fonts` (test)
- [x] With the real Typst, a fresh project in which `font.family` names a family that no font has gives `W-FONT-MISSING`, and the PDF is created (`TestIntegrationInitMissingFont`)
- [x] The comment above `fonts` in both scaffolds no longer says that system fonts are used, and says what to do for a font that is only on the system
- [x] The default of `fonts.ignore_system` in `internal/config` is still `false`, and its existing tests pass unchanged
- [x] A local type still gets the `pgm.yml` of its own scaffold, without an added key (`TestInitLocalTypeConfig`)
- [x] The user docs (en and bg, same structure) say what Scope 4 lists, and the tests of their snippets pass
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-INIT-4 and INV-INIT-6 (changed); INV-INIT-3, INV-INIT-5, INV-INIT-7, INV-CFG-2, INV-CLI-4, INV-ADD-5 (existing tests stay green)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: two acceptance items ask for the test to be "named here", and the task file names none yet. They are `TestIntegrationInitMissingFont` (`internal/cli/init_build_test.go`) for the missing family and `TestInitLocalTypeConfig` (`internal/cli/init_layout_test.go`) for the local type; add the names when the boxes are ticked.
- [ ] later: `fontMissingHint` (`internal/cli/typstdiag.go:36`) does not name `fonts.ignore_system: false`, which doc 10 (Fonts) and `docs/user/*/06-fonts-and-language.md` now give as a remedy. No contradiction, because the design does not fix the text of this hint, and a change to `W-FONT-MISSING` is out of scope here. It matters more now, because a font that is only on the system gives this warning in every new project.
- [ ] later: `docs/user/en/02-project-structure.md:204,206` and the bg page, same lines: "all other fonts of the template must be in `scaffold/fonts/`" and "fonts other than Noto Serif and DejaVu Sans Mono, copy them" are too strict. The fonts embedded in Typst (Libertinus Serif, New Computer Modern) need no copy: a local type with Libertinus Serif and `ignore_system: true` builds without a warning.
- [ ] later: "a new project has `true`" (`docs/user/*/05-configuration.md:68`), "so also in a new project" (`docs/user/*/06-fonts-and-language.md:92`) and "as in new projects" (doc 10, Known limit) hold only for the types `article` and `book`; a project from a local type has the value of its own `scaffold/pgm.yml` (D-74 (c)). The other places say "a new article or book".
- [ ] later: `scripts/visual-067.sh:12-14` still replaces the `fonts` line to set `ignore_system: true`; the scaffold now has this line, so the step does nothing.
