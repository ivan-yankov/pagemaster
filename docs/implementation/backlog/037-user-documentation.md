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

- [ ] Every code snippet in the user docs is built or checked in a test or script
- [ ] `bg/` and `en/` have the same files and the same headings in the same order (a script checks this)
- [ ] Terms follow the glossary in `docs/user/README.md`
- [ ] No `TODO(037)` comments remain
- [ ] Docs describe only behaviour that exists
- [ ] No design-internals (invariant IDs, package names) in user docs
- [ ] `docs/user/README.md` status line updated

## Done when

All acceptance items pass and the results are recorded, and the status in `README.md` is set to `done`.
