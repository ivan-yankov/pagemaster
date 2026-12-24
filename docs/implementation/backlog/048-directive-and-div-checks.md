# 048. Directive and fenced div checks

**Type:** change  
**Depends on:** 006, 007, 008, 014, 015, 020  
**Read (design docs):** `docs/design/03-source-format.md` (Attributes, Block directives, Fenced divs), `docs/design/06-page-layout.md` (layout.yml, INV-PAGE-1, INV-PAGE-6, INV-PAGE-7), `docs/design/04-config-and-styles.md` (Files, INV-CFG-1, Built-in style names, Config error codes), `docs/design/01-architecture.md` (Stages and contracts, Error policy)  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-ups of tasks 014, 015 and 020. Affected component: `internal/resolve` (`Check`) and the layout schema in `internal/config`.

- Doc 03 (Block directives) assigns context checks to `resolve.Check`, but they do not exist.
- Doc 03 does not define a div with no class, with several classes, or with a repeated class or key, and nothing checks that the class exists.
- `page_layouts` and `columns` (doc 06) are not in `internal/config/schema.go`, so the checks have nothing to read.

Reproduce: run `pgm check` on a project whose content file has each of these in turn.

| Input | Expected | Actual |
|---|---|---|
| `{layout nosuch}` | error | no error |
| `{appendix}` twice | error at the second | no error |
| `{colbreak}` without columns | error | no error; Typst makes it a page break |
| `{colbreak}` in a `keep_together` block | error | no error; Typst ignores it |
| `{pagebreak}` in a div, list item or blockquote | error | no error; Typst fails later |
| `{appendix}` in a blockquote | error | no error; the rest of the document becomes an appendix |
| `::: {.typo}`, `::: {k=v}`, `::: {.a .b}`, `::: {.columns n=1}` | error | no error |
| `layout: { columns: 2 }` in `layout.yml` | loads | `E-CFG-UNKNOWN-KEY` |

## Decisions (owner, final)

1. An entry of `page_layouts` may set `columns`. `page_layouts` and `columns` are added to `internal/config/schema.go`.
2. An unknown `{layout}` name is an error.
3. A second `{appendix}` is an error.
4. `{colbreak}` without columns, or inside a `keep_together` block, is an error.
5. `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` inside a container (div, list item, blockquote) are errors.
6. A fenced div has exactly one class, which is a built-in class or a style in `styles.yml`. No class, several classes, a repeated class and a repeated key are errors.
7. The `n` of `.columns` is an integer from 2.
8. All document errors above are reported by `resolve.Check` with `E-SRC-*` codes.

## Goal

`pgm check` reports every misplaced directive and every invalid fenced div before rendering, so tasks 026-029 can emit them without further checks.

## Before starting

The design docs were updated for this task (docs 01, 03, 04 and 06; decision D-49 in doc 00).

`doc-keeper` must change the design docs first. Do not start the task until they say:

- Doc 03, Block directives: decisions 3 and 4 (decisions 2 and 5 are already there), all `E-SRC-DIRECTIVE`. Also:
  - that an `{appendix}` in a container is only an error: it does not start the appendix and does not count as the first one (suggested);
  - which layout is active after an unknown `{layout}` name, so that a following `{colbreak}` gives no misleading second error (suggested: `{colbreak}` is not checked for columns until the next valid `{layout}`).
- Doc 03, Fenced divs: decisions 6 and 7. Also:
  - the codes (suggested: `E-SRC-DIV-CLASS` for class errors and `E-SRC-DIV-KEY` for key and `n` errors), reported at the opening fence, and how many errors one div can give;
  - that "a style in `styles.yml`" means the merged styles (base, template, project), so `titlepage` and `abstract` are found there and `columns` is the only built-in class that is not a style;
  - what a user style named `columns` means;
  - whether `.columns` without `n` is an error (suggested: yes), the accepted spelling of `n` (suggested: digits only, as for `start` of `{pages}`), and whether a key the class does not use, such as `{.abstract n=2}`, is an error (suggested: yes).
- Doc 03, Attributes: the rule on repeated classes and keys is for fenced divs only; other elements do not change.
- Doc 06:
  - `columns` in a `page_layouts` entry; INV-PAGE-7 must then allow columns for a page layout too;
  - whether an entry without `columns` takes the document's `columns` (suggested) or 1;
  - which other keys an entry accepts. The sketch uses `size` and `orientation`, but the schema has only `page.width` and `page.height`;
  - how to return to the default layout after `{layout name}`, because an unknown name is now an error;
  - INV-PAGE-6: `{colbreak}` anywhere inside a block whose style has `keep_together: true` is an error, whether the `.columns` div is inside or outside that block (suggested). Name the blocks that count (suggested: divs, list items and blockquotes, each by its style).
- Doc 04: `columns` is an integer from 1; the code for a wrong value (suggested: `E-CFG-VALUE`, whose meaning is now "invalid value from a fixed set") and for a non-integer (suggested: `E-CFG-TYPE`).
- Doc 01, stage 4: `resolve.Check` also validates the classes and keys of fenced divs and a second `{appendix}`.
- Doc 00: a decision log entry (D-30 and D-31 cover divs and directives today).

## Scope

- `internal/config/schema.go`: `layout.columns` and `layout.page_layouts` (a map by name, with `columns` and the other keys doc 06 lists)
- `internal/config`: the check of the `columns` value. Decoding of integers in `decode.go` is delivered by task 024
- `assets/templates/base/layout.yml`: the default `columns: 1`
- `internal/resolve/`: a new file with the directive and div checks, called from `Check` in `resolve.go`; the appendix state in `labels.go`
- Tests in `internal/config` and `internal/resolve`. The sources in `internal/resolve/continue_test.go` use `::: {.note}`, so their configuration needs a style `note`
- A new `pgm check` fixture in `internal/project/testdata/`, used in `internal/cli/check_document_test.go`

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Emitting directives, layouts, columns and divs (tasks 026-029)
- Other doc 06 keys: header, footer, `page_numbering`, `toc` (task 024), named page sizes for the whole document
- Parsing of fences and attribute sets in `internal/md`, and the whitespace rule for `:::` (task 044)
- Repeated classes and keys on other elements
- Checks of `{continue}` (`E-NUM-CONTINUE`, task 020)

## Acceptance (each item is a test or a verifiable result)

Configuration:

- [x] `layout: { columns: 2, page_layouts: { wide: { columns: 3 } } }` loads, and the values are in the resolved configuration. The test fails before the change
- [x] With no project `layout.yml`, `columns` is 1. `page_layouts` merges by name and by key across base, template and project
- [x] `columns` of 0, -1, 1.5 and `two`, at both places, give the doc 04 codes at the value and do not panic; a misspelt key in a `page_layouts` entry is `E-CFG-UNKNOWN-KEY` with a hint
- [x] `page` and `margins` in a `page_layouts` entry load with the value checks of the top-level keys; values the entry does not set, also a single `width` or `top`, and `columns`, come from the document's own layout
- [x] An entry named `default` in `page_layouts` is `E-CFG-VALUE` at the key, also with a null value
- [x] An entry with a null value (`wide:`) is declared like `wide: {}`: `{layout wide}` is accepted, and all its values come from lower layers or the document's own layout
- [x] A user style named `columns` loads without an error and can be a `based_on` parent

Directives (all `E-SRC-DIRECTIVE` at the `{`, with a fix hint):

- [x] An unknown `{layout}` name is an error, with a did-you-mean hint when a name is close; a known name is not
- [x] A second `{appendix}` is an error that names the position of the first, also when it is in another content file
- [x] `{pagebreak}`, `{pages}`, `{layout}` and `{appendix}` are errors in a div, a list item and a blockquote, and in nested containers; at the top level they are not
- [x] An `{appendix}` in a container changes the label kinds of later headings only if doc 03 says so
- [x] `{colbreak}` is accepted inside `.columns`, in a list item or div inside `.columns`, with document `columns: 2`, and after a `{layout}` whose entry has more than one column, also across content files
- [x] `{colbreak}` is an error with one column, after a closed `.columns` div, and after a switch from a layout with columns to one with a single column
- [x] `{colbreak}` inside a `keep_together` block is an error for each kind of block doc 06 names, also when `keep_together` is inherited through `based_on`
- [x] `{colbreak}` after an unknown `{layout}` name gives what doc 03 says
- [x] `{layout default}` is accepted without an entry, and the document's own `columns` then decide whether `{colbreak}` is allowed
- [x] A `{layout}` in a container gives one error, also with an unknown name, and does not change the active layout
- [x] `{colbreak}` in a `.columns` div with a missing or invalid `n` gives no error of its own; in a `keep_together` block without columns it gives one error, the `keep_together` one
- [x] `{colbreak}` anywhere inside a div with no, several, repeated or unknown classes, or with an `E-SRC-DIV-SYNTAX` fence, gives no missing-columns error; `keep_together` of a class of that div does not count, but that of another enclosing block does

Fenced divs (doc 03 codes, at the opening fence, with a fix hint):

- [x] `titlepage`, `abstract`, `columns` with `n=2`, and a style from the project's or the template's `styles.yml` are accepted
- [x] An unknown class is an error, with a did-you-mean hint when a name is close
- [x] No class (`{k=v}`), several classes (`{.a .b}`), a repeated class (`{.a .a}`) and a repeated key (`{.columns n=2 n=3}`) are errors, also in nested divs
- [x] `n` of 0, 1, -2, 2.5, `x` and an empty value are errors; 2 and 3 are not; a missing `n` and an unused key give what doc 03 says
- [x] The number of errors per div is as doc 03 says: at most one class error, one key error per key name, and only repeated keys checked when the class is in error
- [x] With a user style named `columns`, `.columns` is still the multi-column div: it requires `n`, and `keep_together` of that style does not count for `{colbreak}`

Together:

- [x] All errors of one document are reported together, in document order with the other errors of `resolve.Check`
- [x] `pgm check` on the new fixture prints a directive error and a div error at the right `file:line:col` and exits with 1; the existing valid fixtures still pass
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-CFG-1, INV-PAGE-6 and INV-PAGE-7 (check side only; task 029 covers the output)

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [ ] later: `page_layouts` entry names that `{layout}` can never select load without an error: a name with a space, a tab, `=`, `{` or `}`, one that starts with `#` or `.`, and `-`
- [ ] later: "margins larger than page" (doc 04, Config validation checklist) has no code and no check, and negative `page` and `margins` values are not rejected; both hold for the document's own layout and for `page_layouts` entries
- [x] (fixed) fix-now: doc 03, Classes and keys, accepts every `n` of digits only that is "2 or more", but `isColumnCount` (`internal/resolve/directives.go`) rejects one that does not fit an integer: `::: {.columns n=99999999999999999999}` is `E-SRC-DIV-KEY`, and the hint "use a whole number, 2 or more, written with digits only" describes exactly what was written. `TestDivKeys` fixes the code's behaviour. State the upper limit in doc 03 (also for `start` of `{pages}`, which has the same gap) and name it in the message or hint
- [ ] later: a `columns` value in `layout.yml` that does not fit an integer (`columns: 99999999999999999999999`) gives `E-CFG-TYPE` "expected a whole number, got number 99999999999999999999999", which misleads; `integer` in `internal/config/decode.go`
- [ ] later: no test for a null entry reached through a YAML alias (`wide: *n`, with `&n` on a null value): without the alias lines in `mapping` (`internal/config/decode.go`) all tests of `config`, `resolve` and `cli` still pass, but `{layout wide}` becomes an unknown layout. The same lines also change style names
- [ ] later: the rule for the argument of `{layout}` is written twice, in `isLayoutName` (`internal/resolve/directives.go`) and `checkLayout` (`internal/md/directives.go`), and no test compares them; a change of one would leave a wrong active layout or a second error
- [ ] later: doc 06: the new heading "Page layouts" was put before the paragraphs on placeholders and `{chapter}` and before INV-PAGE-1 to INV-PAGE-7, so they now read as part of that section; give them their own heading
- [ ] later: a `start` of `{pages}` above the 64-bit limit is reported, but its hint does not say that the number is too large, unlike the hint for `n` of `.columns`; `checkPages` in `internal/md/directives.go`
