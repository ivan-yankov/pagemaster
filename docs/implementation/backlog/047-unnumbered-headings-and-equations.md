# 047. Unnumbered headings and equations

**Type:** change  
**Depends on:** 019, 020  
**Read (design docs):** `docs/design/05-numbering-and-lists.md` (INV-NUM-1, INV-NUM-2, INV-NUM-5, Layout model, INV-NUM-10, INV-NUM-11, Typst primitives), `docs/design/07-math-refs-bibliography.md` (Math, Cross-references, Reference and citation codes), `docs/design/01-architecture.md` (Dependency rules, Error policy)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of tasks 019 and 020. The design does not fully define elements marked `{-}`, and `internal/resolve` (task 020) accepts a reference that has no number to show.

- Reproduce: a content file with `# A {#sec:a -}`, `$$ x $$ {#eq:b -}` and the text `See {@sec:a} and {@eq:b}.`; run `pgm check`.
- Expected: one error for each of the two references.
- Actual: no error. A native Typst reference to such a heading then fails with "cannot reference heading without numbering".

Gaps in the docs:

- Doc 07 does not say what a reference to an unnumbered element means.
- Doc 05 does not say how an unnumbered heading is laid out, and its Layout model defines `scope` by the nearest preceding *numbered* heading only.

## Decisions (owner, final)

1. A `{@label}` to an unnumbered heading or equation is an error with a new `E-REF-...` code, defined in doc 07.
2. An unnumbered element does not change any counter.
3. An unnumbered heading is laid out like a numbered one of its level, without the number: its title starts where the number would start.
4. Any heading, numbered or not, clears the list history (INV-NUM-11).

Decisions 2 (for headings: INV-NUM-1, INV-NUM-2, D-35) and 4 (INV-NUM-11) are already in doc 05 and in the code of tasks 019 and 020. This task keeps them.

## Goal

The docs define unnumbered headings and equations completely, and `pgm check` reports every reference to one before rendering. Tasks 024 and 026 can then emit them without open questions.

## Before starting

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 07, Cross-references and the code table: the new code (suggested: `E-REF-UNNUMBERED`), reported at the `{` of every such reference. The error is on the reference: a label on an unnumbered element that nothing refers to stays valid (doc 07 already allows `app` on an unnumbered appendix heading).
- Doc 07: which invariant covers the check (suggested: extend INV-REF-3), and that a reference to an unnumbered element whose label has the wrong kind gives only `E-REF-KIND` (suggested, in line with "not a second error").
- Doc 05, INV-NUM-5: an unnumbered equation does not change the equation counter.
- Doc 05, Layout model and Typst primitives: decision 3. The title starts at `marker_x` of the heading's level, `gap` and `min_width` do not apply, and continuation lines start at the same x.
- Doc 05, definition of `scope`: whether an unnumbered heading opens a scope for the text under it (suggested: yes, with the `base` of its level, as for a numbered heading). INV-NUM-9 must use the same wording.

## Scope

- `internal/resolve/resolve.go`: the new code constant
- `internal/resolve/labels.go`: the check in `checkLabels`, for forward references and references across content files too
- `internal/resolve/refs_test.go`, `internal/resolve/continue_test.go`, `internal/numbering/counters_test.go`: tests
- A new `pgm check` fixture in `internal/project/testdata/`, used in `internal/cli/check_document_test.go`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Emitting unnumbered headings (task 024) and equations (task 026)
- References to unnumbered figures and tables (`-` is valid there too, doc 03): the decisions cover headings and equations only
- Any change to the counters or to `{continue}`, unless a test below shows a fault

## Acceptance (each item is a test or a verifiable result)

- [x] A reference to an unnumbered heading and one to an unnumbered equation each give the doc 07 code at the `{`, with a message that names the label and a fix hint. The test fails before the change
- [x] The same error for: a deeper heading, an unnumbered appendix heading (`app`), a forward reference, and a reference in another content file
- [x] Every such reference is reported, also when a label is referenced twice; the errors are in document order with the other errors of `resolve.Check`
- [x] References to numbered headings and equations give no error; a label on an unnumbered element without a reference gives no error
- [x] An unknown label is still only `E-REF-UNKNOWN`; a reference to an unnumbered element whose label has the wrong kind gives what doc 07 says
- [x] Unnumbered headings of any level and unnumbered equations change no counter, in the main part and in an appendix (existing tests in `internal/numbering` are kept; missing cases are added)
- [x] An unnumbered heading of any level clears the list history: `{continue}` after it is `E-NUM-CONTINUE` (existing tests in `internal/resolve` are kept; missing cases are added)
- [x] `pgm check` on the new fixture prints the error at the right `file:line:col` for a heading and an equation, and exits with 1
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-REF-3, INV-NUM-1, INV-NUM-2, INV-NUM-5, INV-NUM-11

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: doc 05, Typst primitives says "backlog 024 tests it" of the unnumbered heading layout, but the acceptance list of task 024 only has "shows no number and does not advance the counters". No item covers the title at the `marker_x` of its level, continuation lines at the same x, or text under it at the `base` of its level. Add the item to `024-heading-numbering-and-toc.md`
- [x] (fixed) fix-now: doc 00 A-02 and the `scope_indent` comment in doc 05 (Global offsets) still limit the indent to text under a "numbered" heading or item; doc 05, Layout model and INV-NUM-9 now say "numbered or not"
- [ ] new-task: a reference to an unnumbered figure, scheme or table (`![C](a.png){#fig:a -}` with `{@fig:a}`, or a caption `: Cap {#tbl:c -}` with `{@tbl:c}`) gives no message and exit code 0 in `pgm check`, although there is no number to show. Doc 07, Cross-references does not define it. Decide it and check it before task 026 emits references
- [x] (settled by task 025 in doc 05, Layout model, and D-48) new-task: doc 05, Layout model does not define `base` for the list item scope (only for document level and headings), but INV-NUM-9 places paragraphs after an item at the `base` of that scope. The scope is a "top-level list item", while the example in requirements section 4 indents text under a nested item. It is also not said what `scope_indent: false` does for items, or that the `base` in `marker_x(k)` is 0 for headings (the Typst primitives use `(k-1) * indent_step`). Settle before task 025, whose acceptance depends on it
- [ ] later: the owner decisions of this task that are new (a reference to an unnumbered heading or equation is an error; layout and scope of an unnumbered heading) have no `D-` entry in doc 00; D-35 covers only the counters
- [ ] later: doc 05, Layout model gives `base` under a heading only for `scope_indent: true`; the value for `false` is not stated. The new acceptance item in task 024 (text under an unnumbered heading at the `base` of its level) assumes the default `true`
