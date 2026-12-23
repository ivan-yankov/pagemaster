# 015. Block directives

**Depends on:** 013  
**Read (design docs):** `docs/design/03-source-format.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Goal

Parse standalone `{name args}` lines against a registry.

## Scope

- `internal/md/directives.go`: registry (name, argument schema) for pagebreak, continue, toc, lof, lot, bibliography, index, appendix, pages, layout, colbreak
- Disambiguation from attribute sets

## Acceptance (each item is a test or a verifiable result)

- [x] Each directive parses with valid arguments
- [x] Unknown directive gives `E-SRC-DIRECTIVE`
- [x] `{pagebreak odd}` is an error saying 'reserved for future use'
- [x] `{pages format=roman start=1}` validates format and start
- [x] `{-}` and `{#a}` on their own line are not directives

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) fix-now: a directive line with a nested or extra brace becomes literal text without an error: `{pages format={roman} start=1}`, `{layout {x}}`, `{toc {x}}`, `{layout a}}` (`internal/md/directives.go`, `splitDirective`, the `strings.ContainsAny(inner, "{}\r\n")` test). Doc 03 (Block directives) excludes only a `{...}` whose first item is not a name, and D-31 says such a line is "never text". Either report `E-SRC-DIRECTIVE` or state the exception in doc 03 and D-31; add a test.
- [x] (fixed) fix-now: a UTF-8 BOM at the start of a content file turns a directive on the first line into text without an error: `\ufeff{pages format=roman start=1}` gives a paragraph, no directive (doc 11 puts `{pages ...}` first in `preface.md`). Same for `# H` and `:::`, so the cause is older than this task (`internal/md/parse.go`, `parse`); doc 03 does not mention a BOM. Strip it, keep positions right, and add a test.
- [x] (fixed) fix-now: doc 06 (Title page, abstract, keywords, line 48) describes a directive `{keywords}` ("optional in v1") that is not in the doc 03 table or the registry, so it gives `E-SRC-DIRECTIVE`. Remove it from doc 06 or add it to doc 03 and the registry.
- [x] (fixed) fix-now: doc 05 INV-NUM-11 (line 106) and task 020 give `{continue}` without a predecessor the code `E-NUM-CONTINUE`, but doc 03 (Block directives) and D-31 say context checks in `resolve.Check` use the same code, `E-SRC-DIRECTIVE`. State the exception in doc 03.
- [x] (fixed) fix-now: doc 03 (Block directives, Containment) allows every directive in a list item, blockquote or div, but `{pagebreak}`, `{pages}` and `{layout}` cannot start a page there (doc 06 INV-PAGE-2, INV-PAGE-3): Typst fails with "pagebreaks are not allowed inside of containers" and "page configuration is not allowed inside of containers" (checked with `block`, `pad`, `columns`). Decide in doc 03 where these are allowed and with which error code; also decide `{appendix}` in a container.
- [x] (code: reported) later: task 020 has no acceptance item for the checks doc 03 assigns to `resolve.Check`: unknown `{layout}` name, `{colbreak}` without columns, page-starting directives and `{appendix}` inside containers. Until they exist nothing reports them; Typst turns `#colbreak()` outside columns into a page break without an error.
- [x] (code: reported) later: task 016 needs an acceptance item that a `{word}` line inside `$$...$$` is math, not a directive (doc 03, Block directives). Now `$$`, `{alpha}`, `$$` on three lines gives `E-SRC-DIRECTIVE`, and `{toc}` there becomes a directive without an error.
- [x] (code: reported) later: doc 06 does not say whether an entry of `page_layouts` may set `columns`: INV-PAGE-7 allows columns only "for the whole document or `.columns` divs", while the `{colbreak}` row in doc 03 speaks of "the active page layout". Clarify before tasks 020 and 029.
- [x] (doc applied) later: doc 01 (Stages and contracts, line 31) does not list the layout-name and `{colbreak}` checks among the duties of `resolve.Check`.
- [x] (doc applied) later: doc 03 (Block directives) does not state three behaviours: `start=007` is accepted and stays `start=007` in the IR; a name typed with a combining mark (decomposed letter) stays text, although D-31 wants look-alike names reported; a directive line inside a multi-line inline code span splits the span.
- [x] (doc applied) later: a lone carriage return inside the braces is accepted as part of an argument without an error: `{layout a\rb}` with a raw CR gives the argument `a<CR>b` (`internal/md/directives.go`, `splitDirective`; before the brace fix the line was text). Doc 03 does not say what a lone CR is; decide it there first.
- [x] (doc applied) later: doc 03 (Block directives, Containment) says "one that is not indented"; "a directive that is not indented" is clearer. D-31 "never text" should refer to the matching-brace rule of doc 03 (`{layout a}}` is text).
- [x] (code: reported) later: task 020 needs doc 06 in its reading list; task 027 emits `{pagebreak}` and `{pages}` but does not depend on 020, which rejects them inside containers.
- [x] (code: reported) later: task 018 needs an acceptance item that front matter after a UTF-8 byte order mark is recognised.
- [x] (code: reported) new-task: keywords (R-STR-7): write front matter metadata to the PDF, and decide whether `pgm` must print the keywords itself (a `{keywords}` directive with the locale label). The directive was removed from doc 06 because no task renders it.
- [x] (code: reported) later: doc 03 (Block directives, Containment) allows `{colbreak}` in any container that has columns, but Typst 0.15.1 ignores `#colbreak()` without an error inside `block(breakable: false)`, which is the mapping of `keep_together` (doc 06 INV-PAGE-6). Decide in task 029 (or 020) whether `{colbreak}` in a `keep_together` container is an error.
