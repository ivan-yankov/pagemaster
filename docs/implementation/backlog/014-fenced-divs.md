# 014. Fenced divs

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Custom block parser for `::: {.class key=value}` ... `:::`.

## Scope

- `internal/md/divs.go`
- `internal/md/parse.go` (register the block parser, convert to `ir.Div`)
- `internal/md/attrs.go` (collect div errors with label errors)

## Acceptance (each item is a test or a verifiable result)

- [x] Class and attributes captured; nested divs work
- [x] Unclosed div is an error at the opening line
- [x] Content inside is parsed as normal blocks
- [x] Empty div is allowed
- [x] Invalid opening fence (bare word, malformed set, text after the set, `#id`, `-`, more than colons without a set) is `E-SRC-DIV-SYNTAX` and still opens a div
- [x] Closing fence with no open div is `E-SRC-DIV-UNOPENED`
- [x] A fence interrupts a paragraph, list or quote line, may be indented, and follows containment (INV-SRC-8)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (code: reported) new-task: `md.Parse` panics (goldmark `parser/list.go` `lastOffset`: "ast.Node is *ast.Paragraph, not *ast.ListItem") on CRLF input when an empty list marker, indented by a tab or 4+ spaces, follows an item that ends with a non-paragraph block or a blank line: `    - # H\r\n    -\r\n    y\r\n`. Not caused by this task (same panic at commit 5c43e7f), but a closed div or a stray fence in the item also triggers it: `    - ::: {.a}\r\n      x\r\n      :::\r\n    -\r\n    y\r\n`. Related: at column 1, `-\r\n` after a blank line stays literal text, while `-\n` is an empty item. Fix in `internal/md/parse.go` (list wrappers, or normalise CRLF without breaking positions) and add CRLF tests
- [x] (code: reported) new-task: a code fence indented by a TAB does not strip the same TAB from its content: `\t```\n\tx\n\t```\n` gives CodeBlock text `   x\n` (three extra spaces, no error), while the same block indented by four spaces gives `x\n`. Not caused by this task (task 012 code, `internal/md/parse.go` kindFence), also visible inside a div. State the stripping rule in doc 03 INV-SRC-8, then fix and test
- [x] (code: reported) later: no task validates that a div class names an existing style or built-in class, nor its keys and values (`n=2` of `.columns`); `::: {.typo}` passes silently. Add it to the acceptance of task 020 (or 028/029) with an error code
- [x] (code: reported) later: doc 03 Fenced divs does not say what a div with no class (`::: {k=v}`) or with several classes (`::: {.a .b}`) means; both are accepted. Decide before task 028
- [x] (code: reported) later: doc 03 Attributes does not say what a repeated key (`{.a k=1 k=2}`) or repeated class means; `ParseAttrs` keeps all of them in source order, for headings and divs. Decide (error, or last wins) together with the open doc question on malformed sets in task 013
- [x] (doc applied) later: doc 03 Fenced divs does not say that a div with an invalid opening fence keeps none of its attributes (`internal/md/divs.go` `converter.div`). The behaviour is safe, because the error is always reported; add one sentence
- [x] (code: reported) later: lists on both sides of a stray closing fence merge into one `ir.List` (`- a\n:::\n- b`), because the fence has no IR node. Harmless, because `E-SRC-DIV-UNOPENED` is always reported; no change needed unless a later stage renders documents that have errors
- [x] (code: reported) later: doc 03 Fenced divs does not define "whitespace". After the colons `internal/md/divs.go` accepts Unicode whitespace (`:::` + U+00A0 closes a div), but before them only spaces and tabs count, so U+00A0 + `::: {.a}` stays paragraph text. Define it and treat both sides alike, or report the second case
- [x] (code: reported) later: untested behaviour, correct in throwaway probes: error order (removing the sort in `internal/md/attrs.go` `ParseWithLabels` breaks no test), CRLF sources with divs, a setext underline next to a fence, an unclosed code fence inside a div, a div inside a list inside a blockquote. Add cases to `internal/md/divs_test.go`
