# 046. Numbering config keys

**Type:** change  
**Depends on:** 006, 007, 010, 019  
**Read (design docs):** `docs/design/05-numbering-and-lists.md` (Pattern language, INV-NUM-2, INV-NUM-3, INV-NUM-13, Global offsets, Bullets, Captions), `docs/design/04-config-and-styles.md` (Files, merge precedence, INV-CFG-1, Config validation checklist, Config error codes), `docs/design/01-architecture.md` (Dependency rules, Error policy)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-up of task 019. The `numbering` and `layout` structs in `internal/config/schema.go` (task 006) hold only the lengths of doc 05. The patterns, reset rules, bullets and `scope_indent` are missing, and nothing builds a `numbering.Config` (`internal/numbering/counters.go`) from the configuration.

- Reproduce: put the `numbering:` block of doc 05 (Pattern language) and `layout: { scope_indent: true }` (Global offsets) in a project's `layout.yml` and run `pgm check`.
- Expected: the file loads, and a wrong value is reported at `file:line:col`.
- Actual: `E-CFG-UNKNOWN-KEY` for each of `numbering.heading.levels`, `numbering.appendix`, `numbering.equation`, `numbering.figure`, `numbering.table`, `numbering.scheme`, `numbering.list.ordered`, `numbering.list.bullets` and `layout.scope_indent`.

Doc 04 lists "numbering pattern uses unknown token" as a config error but gives it no code.

## Goal

Every key listed above can be set in `layout.yml`, has a default in the base template, and is validated when the file is loaded. The resolved configuration gives later tasks (024, 025, 026) a ready `numbering.Config` and the parsed list patterns.

## Before starting

The design docs were updated for this task (docs 01, 04 and 05; decision D-43 in doc 00).

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 04, checklist and "Config error codes": the code for a pattern error (suggested: `E-CFG-PATTERN`), covering an unknown token, an unknown number style, an unbalanced brace and an appendix pattern without `{n}`. Also the code for a bad `reset_on` (suggested: the existing `E-CFG-VALUE`) and for more than six entries in `numbering.heading.levels` (suggested: `E-CFG-VALUE`, with its table row extended).
- Doc 04: the position of each error. Suggested: a pattern error is at the start of the YAML value (the list item for a list), and the message gives the pattern and the character inside it, because quotes and escapes make a column inside the value unreliable; more than six levels is at the seventh item.
- Doc 05: whether the values in its example are the base defaults. If they are, `levels` has three entries, so a numbered level-4 heading is `E-NUM-LEVEL` by default.
- Doc 05: whether an empty list is allowed for `levels`, `ordered` and `bullets`, and which code it gives if not.
- Doc 05: which tokens `numbering.list.ordered` accepts (suggested: `{n}` only).
- Doc 01, Dependency rules: `config` may import `numbering`, and `numbering` imports no other internal package.

## Scope

- `internal/config/schema.go`: the new fields, including `pattern`, `reset_on` and, for `figure`, `table` and `scheme`, `caption_sep`; the comment on `Numbering`
- `internal/config/decode.go`, `internal/config/errors.go`: validation of patterns, `reset_on` and the number of levels, with positions; the new error code
- `internal/config/`: a new file that builds `numbering.Config` (headings, appendix, and the elements `equation`, `figure`, `table`, `scheme`) and the parsed `list.ordered` patterns from the merged layout
- `internal/numbering/`: only what the build needs, for example a check that a pattern contains `{n}`
- `internal/numbering/counters_test.go`: remove the `internal/ir` import (use a plain bool in `TestINV_NUM_5`), because `config` -> `numbering` makes it an import cycle in the test
- `assets/templates/base/layout.yml`: the defaults of doc 05
- Tests in `internal/config`; a `pgm check` fixture in `internal/project/testdata/` with its golden file in `internal/cli/testdata/golden/`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- The `refs` formats of doc 05, which are not in the schema either and are not part of this request
- `show_label` (doc 05, Captions), and the doc 06 keys (`columns`, headers, footers, `toc`, `page_layouts`)
- Reporting `E-NUM-LEVEL` for headings of a document
- Emitting Typst from the new values (tasks 024, 025, 026)
- Positions and layer names of merged-style errors (task 043)

## Acceptance (each item is a test or a verifiable result)

- [x] A `layout.yml` with the `numbering:` block of doc 05 and `layout.scope_indent` loads without errors, and every value is in the decoded struct. The test fails before the change
- [x] After `config.Resolve` with no project `layout.yml`, every new key has the base default of doc 05
- [x] Merge: a project that sets only `numbering.figure.reset_on` keeps the default `pattern` and `caption_sep`; a project `levels`, `ordered` or `bullets` list replaces the whole default list; `scope_indent: false` overrides `true`
- [x] `numbering.New` accepts the built `numbering.Config`. With the defaults it gives the numbers of doc 05: headings `1.`, `1.1.`, `1.1.1.`, an equation `(1.1)`, a figure `1.1`
- [x] The flat roman variant of doc 05 and `equation: { pattern: "({n})", reset_on: never }` work from YAML to the displayed number
- [x] The parsed `list.ordered` patterns and the `bullets` are available from the resolved configuration, in order
- [x] Table test: an unknown token, an unknown number style and an unbalanced `{` and `}`, for each key that holds a pattern (list items included), give the doc 04 code at the doc 04 position; the message names the key, the pattern and the character inside it
- [x] An appendix pattern without `{n}`, a `reset_on` other than `h1` or `never`, and seven heading levels each give the doc 04 code and position; six levels are accepted
- [x] Empty lists and `{hK}` tokens in `list.ordered` are handled as doc 05 says
- [x] Wrong types are `E-CFG-TYPE` (for example `levels: "{h1}."` and `scope_indent: 1`), and a misspelt key such as `reset_no` is `E-CFG-UNKNOWN-KEY` with a hint
- [x] Several errors in one `layout.yml` are reported together, in order of position
- [x] Building from a layer made in Go with an invalid value returns an error and does not panic
- [x] `pgm check` on the new fixture prints a pattern error, a bad `reset_on` and too many levels as `layout.yml:line:col: error CODE: ...`, equal to the golden file, and exits with 1
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-1, INV-NUM-2, INV-NUM-3, INV-NUM-13 (configuration side)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: align the doc 06 sketch with the real `page` and `margins` keys of the base `layout.yml`
- [ ] later: before task 024 reports `E-NUM-LEVEL`, give `testdata/visual/023/default/main.md` six configured levels or remove its level 4 to 6 headings
- [ ] later: doc 05 should state which number style applies when an appendix pattern has two `{n}` tokens; the code uses the first
- [ ] later: decide whether to reject `{hK}` deeper than the pattern's own heading level
- [ ] later: decide before task 026: with the default appendix pattern `{n}` (arabic) the first figure of appendix 1 is `1.1`, the same as the first figure of chapter 1 (also tables, schemes, equations)
- [ ] later: doc 05 could say that with an empty `heading.levels` the default element patterns show `0.1`, `0.2`
- [ ] later: doc 04 (Positions of numbering errors) should say that for layers built in Go only the merged layout is checked (an invalid template value that the project overrides is not reported) and only after the styles are valid, so style and numbering errors are not reported together; it could also say that a value used through a YAML alias is reported at its anchor
- [ ] later: no test checks that `config.Resolve` copies list values (`numbering.heading.levels`, `list.ordered`, `list.bullets`): storing the source slice in `merge` (`internal/config/resolve.go`) passes all tests of `internal/config`; also, the INV-ARCH-2 tests (`TestResolveDoesNotMutateLayers` and others) are not named `TestINV_ARCH_2`
- [ ] later: pattern errors print the pattern with Go escaping (`%q` in `internal/numbering/pattern.go`), so a pattern with `"` or `\` is shown with extra backslashes and the character number does not match the printed text
