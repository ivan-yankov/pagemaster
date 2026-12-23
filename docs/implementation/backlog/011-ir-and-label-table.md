# 011. Document IR and label table

**Depends on:** 005  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/01-architecture.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Renderer-independent tree for documents with source positions, and the label table.

## Scope

- `internal/ir/`: node types (document, heading, paragraph, inline text/emphasis/strong/underline, list and item, math inline/display, figure, table, caption, footnote, citation, ref, div, directive, code block, raw Typst), positions, walker
- Label table: add, lookup, kinds `sec eq fig tbl sch app lst`, duplicate detection

## Acceptance (each item is a test or a verifiable result)

- [x] Trees can be built and walked in tests
- [x] Every node carries file, line, column
- [x] Duplicate label returns an error naming both positions
- [x] Label names outside `[a-z0-9_-]+` are rejected

## Invariants covered

INV-SRC-6 (data structure)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups
- [x] (code: reported) new-task: IR lacks data later tasks need, and their Scope does not include `internal/ir/`: `ir.Table` (internal/ir/node.go:123) has no header/rows/cells or column alignment (needed by 017 "pipe tables with column alignment"); `ir.List` (node.go:88) has no start number (needed by 012 "Ordered list start number kept"); no node for blockquote (012 scope) or for the inline index term `[term]{.idx}` (doc 03, Block directives). Either extend `ir` now or add `internal/ir/node.go` to the Scope of 012/017 and the index task.
- [x] (doc applied) later: docs/design/03-source-format.md line 70 (label error codes) was added by go-implementer, not doc-keeper, and is outside this task's Scope (`internal/ir/`). The content is correct and matches internal/ir/labels.go; doc-keeper should confirm it and also state that labels are keyed by full `kind:name` (so `fig:a` and `tbl:a` are distinct), which the code and TestLabelSameNameOtherKind assume.
- [x] (fixed) later: duplicate-label codes are split across families: doc 03 now says `E-SRC-LABEL-DUPLICATE`, while doc 07 INV-REF-3 lists duplicate labels with the `E-REF-*` checks of `resolve` (task 020 acceptance also checks duplicates). doc-keeper should state that 013/016 report duplicates through `ir.Labels` and that 020 does not report them a second time under another code.
- [x] (doc applied) later: kind `lst` has no attachment syntax: doc 03 Attributes attach only to heading, image, display math and table caption, and `ir.CodeBlock` (internal/ir/node.go:170) has no `Attrs`. Doc 03 should say how a code listing gets a `lst:` label, or drop the kind.
- [x] (code: reported) later: duplicate message repeats the error position: `Error()` prefixes `file:line:col` and the message (internal/ir/labels.go:50) also says `at <second pos>`, giving e.g. `ch1.md:40:1: error E-SRC-LABEL-DUPLICATE: duplicate label "sec:intro" at ch1.md:40:1, first defined at ch1.md:3:1`. Drop the `at %s` part; keep "first defined at".
- [x] (doc applied) later: `ir` imports `internal/config` only for `config.Error` (internal/ir/labels.go:7). Allowed by doc 01 dependency rules, but no design doc names `config.Error` as the shared diagnostic type for document errors; doc 01 Error policy should say so (or name a shared package) so `md`/`resolve` do the same and a config->ir import never creates a cycle.
