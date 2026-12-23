# 013. Attributes and labels

**Depends on:** 012  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Attribute sets `{#id .class key=value -}` on the same line as headings, images, display math and table captions.

## Scope

- `internal/md/attrs.go` and attachment to IR nodes; labels registered in the label table

## Acceptance (each item is a test or a verifiable result)

- [x] Valid and invalid attribute strings table-tested
- [x] `# Title {#sec:intro}` registers the label with position
- [x] `-` is recorded as 'unnumbered'
- [x] Duplicate label is reported with both positions
- [x] Attributes not at the end of the line are not treated as attributes

## Invariants covered

INV-SRC-6

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: internal/md/parse.go `inline` cuts only `*ast.Text` at `c.stop`; other inline nodes inside the trailing attribute set leak into the heading. `# T {k=`v`}` gives Heading [Text "T", Code "v"] and `# T {k=*x*}` gives Heading [Text "T", Emphasis(empty)]. Skip every inline node whose start is at or after `c.stop`, or reject attribute sets whose items contain inline markup, and add a test.
- [x] (fixed) fix-now: docs/design/03-source-format.md, Block directives: "attribute sets start with `#`, `.`, `-` or contain `=`; directives start with a word" contradicts the doc's own `{pages format=roman start=1}`, which starts with a word and contains `=`. Code (internal/md/attrs.go ParseAttrs) uses the rule "every item is `#id`, `.class`, `key=value` or `-`; a bare word means not an attribute set". Use doc-keeper to state that rule in doc 03 (before task 015 relies on it).
- [x] (doc applied) later: doc 03, Attributes does not say what happens to a malformed set (`{#}`, `{#sec:a word}`, `{.}`) or to two ids (`{#a #b}`). Code keeps them as literal text with no error. Record this in doc 03 so that it is a design decision and not only test-writer's choice.
- [x] (code: reported) later: internal/md/attrs.go ParseWithLabels registers labels only from `*ir.Heading`. Tasks 016 (display math), 017 (figures, table captions) ~~and 014 (fenced div ids)~~ (014: no div ids, D-30) must extend the walk, and the attribute-reading path (`trailingAttrs`) too. Add this to their acceptance or scope so it is not missed.
- [x] (fixed) later: duplicate labels are now reported by md (INV-SRC-6, E-SRC-LABEL-DUPLICATE) and task 020 also lists "duplicate label" for internal/resolve. Decide in the design which stage owns it so the error is not reported twice.
