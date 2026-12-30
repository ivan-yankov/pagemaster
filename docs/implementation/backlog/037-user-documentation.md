# 037. User documentation

**Depends on:** 035, 036, 060  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/04-config-and-styles.md`, `docs/design/05-numbering-and-lists.md`, `docs/design/07-math-refs-bibliography.md`, `docs/design/09-cli.md`, `docs/design/10-fonts-and-i18n.md`  
**Agents:** doc-keeper (writes), then verify snippets by building them

## Goal

Write `docs/user/` for end users.

## Scope

- Fill the templates in `docs/user/bg/` and `docs/user/en/` (getting-started, source-syntax, configuration, math, cli, fonts-and-language); Bulgarian first, English with the same structure
- The text about citations says that citations with only white space between them are grouped like keys in one citation: `[@a] [@b]` is printed like `[@a; @b]` (doc 07)

## Out of scope

No code changes.

## Acceptance (each item is a test or a verifiable result)

- [x] Every code snippet in the user docs is built or checked in a test or script
- [x] `bg/` and `en/` have the same files and the same headings in the same order (a script checks this)
- [x] Terms follow the glossary in `docs/user/README.md`
- [x] No `TODO(037)` comments remain
- [x] Docs describe only behaviour that exists
- [x] No design-internals (invariant IDs, package names) in user docs
- [x] `docs/user/README.md` status line updated

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 10 contradicts itself: "Fonts" says that the fonts with reported Bulgarian forms must be checked by eye before the user documentation recommends them, "Language" says that the documentation recommends Source Serif 4 and Source Sans 3. The font table in `docs/user/` says "yes" for them, although nobody has checked them.
- [x] (fixed) fix-now: doc 09 "Error format" shows the message `spacing.after_same must be >= 0`; `pgm` prints `style "body": spacing.after_same must not be negative (found -2pt)`.
- [x] (code: reported) later: the hint for an unknown locale key (`internal/i18n/i18n.go:210`) sends the user to `doc 10 "Locale files"`, an internal document.
- [x] (code: reported) later: the comment of `scope_indent` in `assets/templates/base/layout.yml:15` speaks of a "numbered item"; the setting is also for unnumbered headings (doc 05).
- [x] (doc applied) later: the root `README.md` still says "implementation not started" and "Planned CLI".
- [x] (code: reported) later: the locale keys `chapter`, `abstract` and `keywords` exist, but no output uses them.
- [x] (code: reported) later: `pgm init --lang bg` creates sample text in English.
- [x] (doc applied) later: the decision log (`docs/design/00-overview.md`, D-15) still says that the documentation recommends fonts with Bulgarian forms, without the check by eye that doc 10 requires.
- [x] (doc applied) later: the table "From LaTeX to Typst" (`docs/user/*/math.md`) gives `bold(x)` for `\mathbf{x}`; it prints a bold italic letter, the upright one is `upright(bold(x))`.
