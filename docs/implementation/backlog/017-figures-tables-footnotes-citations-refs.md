# 017. Figures, tables, footnotes, citations, cross-references

**Depends on:** 013, 016  
**Read (design docs):** `docs/design/03-source-format.md`, `docs/design/07-math-refs-bibliography.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Remaining inline and block syntax.

## Scope

- Image figures with attributes (width), pipe tables with column alignment and caption line `: Caption {#tbl:x}`
- Footnotes `[^id]`, citations `[@a; @b]`, cross-references `{@label}`
- Raw Typst fenced block with info string `{=typst}`
- Re-enable goldmark link/image parsing only for `![Caption](path){attrs}` as a figure; links stay disabled; an image inside running text is an error (code named in doc 03)

## Acceptance (each item is a test or a verifiable result)

- [x] Each construct parses into the right IR node with positions
- [x] Table without caption is valid
- [x] Citation list with several keys
- [x] `{@eq:energy}` parsed as a reference node, not text
- [x] Raw Typst block is kept verbatim

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (doc applied) later: figure widths `5.cm`, `.5cm` and `5.%` are accepted and kept as written in `ir.Figure` Attrs (`internal/md/figures.go` isFigureWidth, which uses `config.ParseLength`). Doc 03 Figures does not define the number form. State it there, and let the emitter (backlog 031) write the parsed number, not the source string; add the cases to `internal/md/figures_test.go`
- [x] (doc applied) later: a repeated `-` in an attribute set (`{- -}`) is accepted without an error (`internal/md/attrs.go` ParseAttrs), while a second `#id` or `width` is rejected. The result is the same, so it is harmless; doc 03 Attributes should say that it is allowed
- [x] (code: reported) later: doc 03 Footnotes says a definition's paragraph "continues like any paragraph", but `[^1]: a` followed by `---` or `===` keeps that line as footnote text, while the same line turns an ordinary paragraph into a setext heading. Settle it together with the open setext question in the Follow-ups of backlog 012: document the exception, or remove setext headings, which makes both cases equal
- [x] (doc applied) later: doc 03 does not say that labels in the content of a faulty footnote definition (`[^a]: ![x](p){#fig:q}`) are registered, although that content is not in the IR (`internal/md/parse.go` `dropped`). The behaviour is sound, because the definition is always an error too; add one sentence to doc 03, Labels or Footnotes
- [x] (code: reported) new-task: in a CRLF file, inline code that crosses a line break keeps the carriage return: `` `a\r\nb` `` gives Code text `a\r b`, and the space next to the backticks is not stripped as it is with LF (`internal/md/parse.go` converter.inline, `*ast.CodeSpan`). No error is reported. Not caused by this task (same result at commit 3a43e4f); fix it together with the CRLF item in the Follow-ups of backlog 014
- [x] (code: reported) new-task: no backlog task emits `ir.RawTypst` or implements `--no-raw` (doc 03 Elements names the flag, doc 09 does not list it). Without a task, raw blocks parse but never reach the PDF. Add it to backlog 022 or create a task
- [x] (doc applied) later: a footnote in a figure or table caption would also appear in the list of figures or tables and take its own number there. Backlog 029 should strip footnotes in these lists, as D-22 does for `{chapter}`
- [x] (code: reported) later: an unclosed ordinary code fence runs to the end of its container or file without an error, while an unclosed raw block is `E-SRC-RAW`. Decide in doc 03 whether it should be an error too
- [x] (doc applied) later: owner's choice, made by `architect` as a default: a second reference to the same footnote id is an error in v1 (D-33). Relaxing it later is compatible with existing sources
- [x] (doc applied) later: owner's choice, made by `architect` as a default: a scheme is marked only by a `sch:` label (docs 03 and 07), so an unlabelled image is always a figure. The alternative is an explicit `.scheme` class. Confirm before backlog 026
