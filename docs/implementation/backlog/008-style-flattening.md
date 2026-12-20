# 008. Style flattening and validation

**Depends on:** 007  
**Read (design docs):** `docs/design/04-config-and-styles.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Resolve `based_on` into flat styles per property.

## Scope

- Flattening in `internal/config` (e.g. `config/flatten.go`), called at the end of `config.Resolve` after the layer merge (D-24)
- Style validation
- `assets/templates/base/styles.yml`: base `table_cell` gets `valign: top` (INV-STY-9, D-26)
- Length conversion to pt (INV-CFG-3) at the end of `config.Resolve`, after flattening (`em` needs the flattened font size)

## Acceptance (each item is a test or a verifiable result)

- [x] Child inherits every unspecified property; spacing fields inherit individually
- [x] Cycle, unknown parent (`E-CFG-PARENT`), missing `body` are errors
- [x] A new style without `based_on` is rejected with `E-CFG-PARENT`
- [x] A project override of a built-in style without `based_on` is accepted (key comes from the base template)
- [x] `body` with `based_on` is rejected
- [x] `valign` on a non-box, non-cell style is an error (`E-CFG-VALIGN`)
- [x] Deep chains (4 levels) resolve correctly
- [x] After `Resolve`, every applicable property of every style (built-in and user, all layer combinations) is set and every non-applicable box property is unset (`TestINV_CFG_2`, D-26)
- [x] After `Resolve`, no length is in `em`: style lengths use the style's own flattened font size, layout/numbering lengths use the `body` font size (extend the existing `TestINV_CFG_3` in `internal/config/units_test.go`, which covers only parsing, with a conversion case)

## Invariants covered

INV-CFG-2, INV-CFG-3, INV-STY-1, INV-STY-2, INV-STY-3, INV-STY-7, INV-STY-8, INV-STY-9

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: INV-CFG-2 does not hold for user box styles: `note: {kind: box, based_on: body}` resolves without error but leaves `border.width`, `padding` and `valign` nil (body in `assets/templates/base/styles.yml` has no box properties, and `flattenStyles` in `internal/config/flatten.go` fills only from the parent chain). `TestINV_CFG_2` sidesteps it because every box fixture sets those fields (`valign-box.yml`, `units-styles.yml`) or inherits them from `code`. Design gap, doc 04 "Inheritance" / D-24 ("only body must be complete in base") vs INV-CFG-2: body is a paragraph style and cannot carry `valign` (INV-STY-3), so the docs must say where box defaults come from (e.g. fixed box defaults applied on `kind: box`); fix doc via doc-keeper, then code, and add a `TestINV_CFG_2` case with a bare box style based on `body`.
- [x] (fixed) fix-now: `valign` (and `border`, `padding`) are inherited by non-box styles without error: `p: {kind: paragraph, based_on: code}` resolves with `kind=paragraph, valign=top`, because `flattenStyles` checks valign only where it is declared (`internal/config/flatten.go`, valign loop after flattening). The result breaks INV-STY-3 ("valign on a non-box/non-cell style") with no error. Doc 04 "Inheritance" does not say whether box-only properties are dropped or rejected when a non-box style inherits them; clarify the doc (doc-keeper), then implement and test.
- [x] (doc applied; code: reported) later: doc 04 gives no error code for "missing body" (Config validation checklist lists it separately; the `E-CFG-PARENT` row in "Config error codes" does not mention it), while `checkParents` uses `E-CFG-PARENT` and `missingBodyCase` in `internal/config/flatten_test.go` does not check a code. Align the doc table (doc-keeper) and assert the code in the test. Unreachable via `Resolve` today (base always defines body).
- [x] (doc applied; code: reported) later: `font.size` in `em` is rejected with `E-CFG-UNIT` (`convertLengths` in `internal/config/flatten.go`); doc 04 / INV-CFG-3 is silent. Document the rule in doc 04. Also the error is repeated for every style that inherits the em size (e.g. `h1` and `toc_title`); report it only where it is declared.
- [x] (doc applied) later: table cell styles are matched by name only (`cellStyles` = `table_cell`, `table_header` in `internal/config/flatten.go`), so a user style `based_on: table_cell` with `valign` gets `E-CFG-VALIGN`. Doc 04 ("Table cell styles may use valign") does not define what a table cell style is; clarify in doc 04.
- [x] (code: reported) later: errors from flattening and conversion carry file `styles.yml` with no line and no layer (`mergedStylesFile`), even when the style comes from a template; consider naming the layer/file that declared the offending key when `pgm check` (task 010) reports them.
- [x] (code: reported) later: layout `numbering` lengths are not covered by the INV-CFG-3 conversion test because `Layout` has no numbering field yet; `convertIn` will pick them up generically. Task 019 (numbering patterns) must add a conversion case for numbering lengths (em relative to body font size) to `TestINV_CFG_3`.
- [x] (doc applied; code: reported) later: INV-STY-8 does not say whether a style that declares both `border` and `padding` on a non-box style gets one `E-CFG-BOX` or two; the `code: {kind: paragraph}` case in `TestINV_STY_8` (`internal/config/flatten_test.go`) only requires at least one. State it in doc 04 and tighten the test.
- [x] (doc applied) later: `kind` itself is inherited, so a style based on `code` with no `kind` is a box; nothing in doc 04 says that `kind` inherits like other properties (test-writer assumption). State it in doc 04 "Kind-specific properties".
