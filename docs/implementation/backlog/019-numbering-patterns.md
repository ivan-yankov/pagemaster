# 019. Numbering patterns and counters

**Depends on:** 006  
**Read (design docs):** `docs/design/05-numbering-and-lists.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Pure logic for number formats, shared by checks, the emitter and golden expectations.

## Scope

- `internal/numbering/`: pattern parser (`{h1}..{h6}`, `{n}`, styles arabic roman roman_lower alpha alpha_upper), formatter, counter state machine with reset rules

## Acceptance (each item is a test or a verifiable result)

- [x] Patterns from `05-numbering-and-lists.md` format correctly: `1.`, `1.1.`, `I.`, `(2.3)`, appendix numbers
- [x] Unknown token is an error with position inside the pattern
- [x] Level k increment resets deeper counters
- [x] `reset_on: h1` and `never` behave as specified
- [x] Inside appendix mode the level-1 counter switches
- [x] Numbering lengths (indent_step, marker_min_width, gap, min_width) are validated and covered by TestINV_CFG_3.

## Invariants covered

INV-NUM-1, INV-NUM-2, INV-NUM-3, INV-NUM-4, INV-NUM-5

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: unnumbered level-1 headings (`# Title {-}`, accepted by doc 03 and `internal/md`) contradict INV-NUM-2. Doc 05 INV-NUM-2 and doc 08 INV-BE-4 reset the `reset_on: h1` counters at "each level-1 heading"; `State.Heading` (`internal/numbering/counters.go`) counts numbered headings only and `State` has no call for an unnumbered one, so after `# A`, one equation and `# B {-}` the next equation is `(1.2)` in Go, but `(1.1)` again (a duplicate) if the emitter follows doc 08. Decide in doc 05 what an unnumbered heading does to the heading counters (INV-NUM-1) and to the element counters, align doc 08 and the code, and add a test to `TestINV_NUM_2`
- [x] (fixed) fix-now: code and doc 04 disagree on `E-CFG-NEGATIVE`: `nonNegativeLayoutKeys` (`internal/config/negative.go`) rejects negative `layout.indent_step`, `numbering.heading.gap`, `numbering.heading.min_width`, `numbering.list.gap` and `numbering.list.marker_min_width`, but the doc 04 checklist and "Config error codes" row define the code only for negative spacing or `line_gap`, and doc 05 does not say that these lengths must be >= 0. Add the rule to doc 05 ("Global offsets") and to both places in doc 04
- [x] (code: reported) new-task: the keys `numbering.heading.levels`, `numbering.appendix`, `equation`, `figure`, `table`, `scheme`, `numbering.list.ordered`, `numbering.list.bullets` and `layout.scope_indent` of doc 05 are not in `internal/config/schema.go`, so the doc 05 example is rejected with `E-CFG-UNKNOWN-KEY`, and no backlog task names this work. Add them with base defaults, build `numbering.Config` from them, and report `PatternError`, a bad `reset_on` and more than six levels at file:line:col. Doc 04 lists "numbering pattern uses unknown token" without an error code; define it. Needed before 024, 025 and 026
- [x] (doc applied) later: doc 05 does not define a counter value of 0 (an element before the first level-1 heading, also right after `{appendix}`, or a skipped level). The code gives `0` for arabic and alpha, `N`/`n` for roman, equal to Typst 0.15.1; Typst warns that zero in alpha "will become a hard error in the future". State the rule in doc 05
- [x] (doc applied) later: roman numbers from 4000 differ from the PDF without an error: `roman` (`internal/numbering/style.go`) gives `MMMM`, Typst 0.15.1 draws overlined `IV`. Values 0 to 3999 are equal in all five styles. Reachable in practice only through a list start number; document the limit or match Typst
- [x] (doc applied) later: doc 05 "Pattern language" does not say that an unbalanced `{` or `}` is an error (so a literal brace cannot be written) or that `numbering.appendix.pattern` must contain `{n}` (implied by INV-NUM-3, enforced by `numbering.New`). The missing `{n}` error and the limit of six heading levels in `New` have no test
- [x] (code: reported) later: the docs do not say what a second `{appendix}` does; `State.StartAppendix` restarts the numbering at `A`/`1`, which gives duplicate appendix numbers without an error. Make it an error or a no-op in doc 03/05, and check it in task 020 (appendix state)
- [x] (code: reported) later: `config.Resolve` accepts a negative numbering length in a `Layer` built in Go (`checkNegative` in `internal/config/negative.go` covers only styles). Not reachable from YAML files, which are checked while loading; extend `checkNegative` to the layout keys for consistency
- [x] (code: reported) later: the docs do not say what a reference `{@sec:x}` shows when its target heading is unnumbered; define it in the design docs and check it in task 020
- [x] (code: reported) later: doc 05 "Layout model" defines `scope` by the nearest preceding numbered heading and does not say that an unnumbered heading closes it (INV-NUM-10 does), nor which offset an unnumbered level-2 or deeper heading and the text under it have. Settle before task 024
- [x] (code: reported) later: doc 05 "Typst primitives", Heading, does not describe `numbering: none` (no number box, `gap` or `min_width`). Settle before task 024
