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

- [ ] Valid fixtures load into the typed structs
- [ ] Unknown key is an error with `file:line:col`, code `E-CFG-UNKNOWN-KEY` and a did-you-mean hint
- [ ] Bad type, bad unit, bad colour give distinct error codes (`E-CFG-TYPE`, `E-CFG-UNIT`, `E-CFG-COLOR`)
- [ ] Lengths and colours parse into typed values
- [ ] All errors of one file are reported together

## Invariants covered

INV-CFG-1, INV-CFG-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
