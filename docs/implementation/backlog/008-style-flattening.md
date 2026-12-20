# 008. Style flattening and validation

**Depends on:** 007  
**Read (design docs):** `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Resolve `based_on` into flat styles per property.

## Scope

- Flattening in `internal/config` (e.g. `config/flatten.go`), called at the end of `config.Resolve` after the layer merge (D-24)
- Style validation
- Length conversion to pt (INV-CFG-3) at the end of `config.Resolve`, after flattening (`em` needs the flattened font size)

## Acceptance (each item is a test or a verifiable result)

- [ ] Child inherits every unspecified property; spacing fields inherit individually
- [ ] Cycle, unknown parent (`E-CFG-PARENT`), missing `body` are errors
- [ ] A new style without `based_on` is rejected with `E-CFG-PARENT`
- [ ] A project override of a built-in style without `based_on` is accepted (key comes from the base template)
- [ ] `body` with `based_on` is rejected
- [ ] `valign` on a non-box, non-cell style is an error (`E-CFG-VALIGN`)
- [ ] Deep chains (4 levels) resolve correctly
- [ ] After `Resolve`, every property of every style (built-in and user, all layer combinations) is set (`TestINV_CFG_2`)
- [ ] After `Resolve`, no length is in `em`: style lengths use the style's own flattened font size, layout/numbering lengths use the `body` font size (extend the existing `TestINV_CFG_3` in `internal/config/units_test.go`, which covers only parsing, with a conversion case)

## Invariants covered

INV-CFG-2, INV-CFG-3, INV-STY-1, INV-STY-2, INV-STY-3

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.
