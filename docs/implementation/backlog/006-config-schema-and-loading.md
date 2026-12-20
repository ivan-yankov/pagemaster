# 006. Config schema and strict loading

**Depends on:** 005  
**Read (design docs):** `docs/design/04-config-and-styles.md`, `docs/design/01-architecture.md`, `docs/design/13-conventions.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Typed structures for `pgm.yml`, `layout.yml`, `styles.yml` and strict loading with positioned errors.

## Scope

- `internal/config/` schema, load, errors, units (`pt mm cm in em`), colours
- Choice of a maintained YAML library that gives unknown-field errors and line/column; record the choice in the decision log of `docs/design/00-overview.md`
- Fixtures in `testdata/config/`

## Out of scope

Defaults, merging, template (task 007).

## Acceptance (each item is a test or a verifiable result)

- [x] Valid fixtures load into the typed structs
- [x] Unknown key is an error with `file:line:col`, code `E-CFG-UNKNOWN-KEY` and a did-you-mean hint
- [x] Bad type, bad unit, bad colour give distinct error codes (`E-CFG-TYPE`, `E-CFG-UNIT`, `E-CFG-COLOR`)
- [x] Lengths and colours parse into typed values
- [x] All errors of one file are reported together

## Invariants covered

INV-CFG-1, INV-CFG-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- Doc 01 (Error policy) should say that some errors carry only a line (`E-CFG-SYNTAX`) or no position (`E-CFG-READ`).
- Doc 04 should say `text.hyphenation` is a boolean (`false`, not `off`).
- [x] (doc applied) The doc 04 `pgm.yml` sketch (`hyphenation: off`) now fails with `E-CFG-TYPE`; fix it before task 007 copies it into the built-in defaults.
- A file ending in a bare `---` counts as a second, empty document and is rejected; decide whether that is intended.
- The unquoted-colour check also flags hex-only comments such as `#cafe` or short `#fff`; quoting `#fff` then fails as a plain `E-CFG-COLOR`.
- No fixture covers `color:  # inherit` (empty value with a word comment); the code accepts it.
- `text.hyphenation: true` is matched by path string in `boolAllowed`; consider a per-field rule table when more fixed-value fields appear.
- Doc 04 does not yet describe the one-document rule or the unquoted-colour error.
