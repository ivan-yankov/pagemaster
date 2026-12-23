# 041. Config and style validation cleanup

**Type:** change  
**Depends on:** 008, 009  
**Read (design docs):** `docs/design/04-config-and-styles.md` (INV-CFG-3, INV-STY-3, INV-STY-6, INV-STY-8, Spacing model: base padding of box styles, Config error codes)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of tasks 007, 008 and 009 left code and tests that do not match doc 04 as updated by doc-keeper:

1. `missingBodyCase` in `internal/config/flatten_test.go` does not assert the error code. Doc 04 now says merged styles without `body` are `E-CFG-PARENT` (`checkParents` already uses it). Expected: the test fails if the code changes. Actual: any error passes. (Task 008.)
2. `font.size` given in `em` is rejected with `E-CFG-UNIT` by `convertLengths` in `internal/config/flatten.go`, but the error is repeated for every style that inherits the em size. Reproduce: set `h1: {font: {size: 1.5em}}` in a project; `config.Resolve` reports `E-CFG-UNIT` for `h1` and again for `toc_title` (and any other style based on `h1`). Expected (doc 04 INV-CFG-3, `E-CFG-UNIT` row): one error, on the style that declares the em size. (Task 008.)
3. Doc 04 INV-STY-8 now says one `E-CFG-BOX` per style, naming all offending properties. The `code: {kind: paragraph}` case in `TestINV_STY_8` only requires at least one `E-CFG-BOX`, so a regression to one error per property would pass. (Task 008.)
4. No test checks the doc 04 base padding rule: every box style in the base `styles.yml` with a border or a background has `padding` of at least 2pt; `titlepage` has `padding: 0pt`. (Task 007.)
5. `ptValue` in `internal/style/gap.go` adds `Length.Value` and ignores `Length.Unit`; a non-pt length (e.g. unresolved `em`) gives a wrong result labelled pt with no error. Only resolved styles reach `style.Gap` (INV-CFG-3), so a non-pt unit is a programming error. (Task 009.)

## Goal

Align the config and style code and tests with doc 04: exact error codes and counts, a single `E-CFG-UNIT` for an em font size at its declaring style, a tested base padding rule, and a guarded `style.Gap` contract.

## Scope

- `internal/config/flatten.go`: `convertLengths` reports the `em` in `font.size` error only on the style that declares it (declared in any merged layer, like INV-STY-8), not on styles that inherit it
- `internal/config/flatten_test.go`: `missingBodyCase` asserts `E-CFG-PARENT`; `TestINV_STY_8` `code: {kind: paragraph}` case expects exactly one `E-CFG-BOX` for `code`, naming both `border` and `padding`; new case for the em font size error count
- `internal/config` tests (e.g. `resolve_test.go`): base padding rule test over the resolved base template
- `internal/style/gap.go`: `ptValue` panics when `Length.Unit` is not pt; doc comment on `Gap` stating that it takes resolved styles only (all lengths in pt, INV-CFG-3) and panics otherwise
- `internal/style/gap_test.go`: test for the panic

## Out of scope

- The D-21 positive-gap rule for all base style pairs (already tested by `TestGapBaseTemplateAllPairsPositive` in `internal/style/gap_test.go`; do not duplicate it)
- Layer and file names in flattening errors (task 010 follow-up)
- Numbering length conversion (task 019)
- Changes to `assets/templates/base/styles.yml` values, unless the new padding test shows the base template breaks the doc 04 rule (then fix the value and report it)
- Any change to `docs/design/`

## Acceptance (each item is a test or a verifiable result)

- [x] `missingBodyCase` asserts the error code `E-CFG-PARENT`
- [x] A project with `h1: {font: {size: 1.5em}}` gives exactly one `E-CFG-UNIT` error, on `h1`; no `E-CFG-UNIT` error is reported for `toc_title` or other styles that inherit the size (test fails before the change, passes after)
- [x] `TestINV_STY_8`, case `code: {kind: paragraph}`: exactly one `E-CFG-BOX` error for `code`, and its message names both `border` and `padding`
- [x] A test over the base template: every style with `kind: box` and a border (`border.width` > 0) or a background has `padding` >= 2pt, except `titlepage`, which has `padding` exactly 0pt
- [x] `style.Gap` with a style whose spacing length has a unit other than pt panics (test with `recover`); pt inputs behave as before (existing gap tests stay green)
- [x] `style.Gap` has a doc comment stating its contract: resolved styles only, all lengths in pt (INV-CFG-3), panic otherwise
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-3, INV-STY-3, INV-STY-6 (Gap contract), INV-STY-8

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: INV-STY-6 is listed under "Invariants covered" but no `TestINV_STY_6` exists in `internal/` (the Gap contract is tested only by `TestGapPlainSum`, `TestGapSameVersusOther` and `TestGapPanicsOnNonPt` in `internal/style/gap_test.go`); add a `TestINV_STY_6` that runs the Gap contract cases (plain sum, panic on non-pt). The "exactly one `v`" part stays with task 023.
- [ ] later: `missingBodyCase` in `internal/config/flatten_test.go`, case "fixture without body", stays green if the code of the missing-body error changes: `h1` based on the missing `body` also gives an `E-CFG-PARENT` error naming "body" (unknown parent). Only the "empty style set" case pins the code; also match the "is missing" message or check all errors.
