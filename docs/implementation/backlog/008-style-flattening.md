# 008. Style flattening and validation

**Depends on:** 007  
**Read (design docs):** `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Resolve `based_on` into flat styles per property.

## Scope

- `internal/style/` flatten, validation

## Acceptance (each item is a test or a verifiable result)

- [ ] Child inherits every unspecified property; spacing fields inherit individually
- [ ] Cycle, unknown parent (`E-CFG-PARENT`), missing `body` are errors
- [ ] `valign` on a non-box, non-cell style is an error (`E-CFG-VALIGN`)
- [ ] Deep chains (4 levels) resolve correctly

## Invariants covered

INV-STY-1, INV-STY-2, INV-STY-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
