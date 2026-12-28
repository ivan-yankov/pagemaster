# 055. Unclosed raw text in math

**Type:** bug  
**Depends on:** 016, 026, 045  
**Read (design docs):** `docs/design/03-source-format.md` (Math capture rules), `docs/design/07-math-refs-bibliography.md` (Math), `docs/design/08-typst-backend.md` (Emission rules, closing `$` of math), `docs/design/12-testing.md`  
**Agents:** test-writer -> go-implementer -> design-reviewer

## Problem

Follow-up of task 026. Affected component: the check for unclosed strings and comments in math (`unclosedDelimiter` in `internal/md/math.go`, task 045).

The results were recorded during 026. For this task they were compared with the current code by reading only; reproduce them before changing anything.

1. A content file with the display formula ``$$ a #[`] b $$``; run `pgm check`.
   - Expected: `E-SRC-MATH-DELIMITER` at the opening `$$`.
   - Actual: no error.
2. The same file with a second such formula later; run `pgm build`.
   - Expected: the same error for each formula, exit code 1, no PDF.
   - Actual: exit code 0. The generated Typst code between the two formulas is printed in the PDF as raw text.

Cause: in embedded markup a backtick opens Typst raw text, which runs over the closing `$` up to the next backtick. `unclosedDelimiter` knows only strings and comments, and `displayMath` (`internal/emit/math.go`) writes the source unchanged. Its line end before the closing `$` does not end raw text.

Inline math uses the same function (`converter.inline` in `internal/md/parse.go`), so ``$a #[`] b$`` has no error either. Its output has no task yet (`E-EMIT-UNSUPPORTED`), so today only `pgm check` shows the fault.

## Goal

A formula, inline or display, with raw text that is not closed inside it is an error in `pgm check` and `pgm build`. Generated Typst code is never printed because of it.

## Before starting

Order of the steps in `/task 055`:

1. Run the Typst check below, at most 15 minutes. If the results change decision 1 or 4, stop and ask the owner.
2. `doc-keeper` changes doc 03, Math capture rules.
3. Only then start the tests and the code.

### Step 1: check with Typst 0.15.1 (at most 15 minutes)

The rule depends on these points. Unless a source is named, they are assumptions, not verified for this task:

- a. In math mode, outside embedded code and markup, a backtick is an ordinary character and opens no raw text (``$ a ` b $``).
- b. Raw text opens in embedded markup `#[...]` and in embedded code, also directly after `#`. Partly known: ``$#`"`.text$`` compiles (Follow-ups of task 045).
- c. A run of one, or of three or more, backticks opens raw text that ends at the first place with as many backticks in a row. A run of exactly two is empty raw text and opens nothing.
- d. In raw text a backslash, `"`, `/*` and `//` mean nothing. Outside it, ``\` `` opens nothing, in markup and in math.
- e. A backtick in a string or a comment opens nothing. In markup, `"` starts no string and the `//` of a URL starts no comment.
- f. An unclosed `[`, `(` or `{` after `#` also lets the content run past the closing `$`, which then opens a new formula. Find out whether any document with such formulas builds with exit code 0. Try at least `$$ a #[ b $$` followed by `$$ c ] d $$`, the same with `#(` and `#{`, and inline `$#[https://x.org/a$`, where the URL may take in the `$`.

### Decisions of the owner

The owner approved the choices marked "decided". Decisions 1 and 4 are open again only if step 1 contradicts them.

1. Where a backtick counts:
   - (A, decided) only after the first `#` of the formula that is not escaped and not in a string or comment. Before it the formula is in math mode, so ``$a `b$`` stays valid, as `TestMathCodePrecedence` pins today. After it, every unescaped backtick outside strings and comments counts, also one that is back in math mode; that is a false error, avoided with ``\` ``. Accepted by the owner after the review: such a backtick can also pair with the one that really opens raw text, so unclosed raw text is missed (``$$ #[x] ` a #[```] b $$``), with the same consequence as in decision 2. Doc 03 states this limit.
   - (B) everywhere in the formula. Simpler, but it rejects ``$a `b$``.
   - (C) exactly as Typst, by tracking math, code and markup. No false errors and no gaps, but much more code, and probably more than one session.
2. With A or B, a backtick that `pgm` places in a string or comment, but Typst does not, is still missed: ``#[5" ` 6"]`` and ``#[https://x.org `]``. Decided: state this as a limit in doc 03. Such formulas can still print generated code with exit code 0.
3. Quotes and comment signs in closed raw text, such as ``$#[`5"`]$``: decided: they stay errors, as doc 03 says today; the new check only adds errors.
4. An unclosed `[`, `(` or `{` (point f). Decided: out of scope, because Typst is expected to report an error. If the check finds a case with exit code 0, report it to the owner, who decides between this task and a new one.

### What doc 03 must say

- The rule for unclosed raw text: same code `E-SRC-MATH-DELIMITER`, position, rank and IR as for strings and comments (suggested), with backtick runs of different length, escapes, strings and comments as checked above.
- The limits that follow from decisions 1 to 4. The present "Limit" item names raw text and must agree with them.
- `pgm` also ignores raw text when it looks for an unescaped `$`. So ``$#[`$`]$`` starts with the formula ``#[` ``, which becomes this error, and ``$$ #[`$`] $$`` stays `E-SRC-MATH-SYNTAX`.

## Scope

- `internal/md/math.go`: the check, its message and its hint (suggested hint: add the closing backticks before the closing `$`, or write ``\` `` for the character)
- `internal/md/math_delimiter_test.go`, and `internal/md/math_test.go` if decision 1 changes a pinned case
- `internal/cli`: tests for `pgm check` and `pgm build`

`internal/md/parse.go` and `internal/emit/math.go` should need no change.

## Out of scope

- Any change to `docs/design/` (`doc-keeper` does it before the task starts)
- Output of inline math
- Brackets that are not closed, unless the owner decides otherwise (decision 4)
- Any other check of Typst math syntax
- Raw Typst blocks (`{=typst}`)

## Acceptance (each item is a test or a verifiable result)

Regression tests; each fails before the fix and passes after:

- [x] ``$$ a #[`] b $$`` gives `E-SRC-MATH-DELIMITER` at the opening `$$`, and the formula stays in the IR as written
- [x] ``$a #[`] b$`` gives the same error at the opening `$`
- [x] `pgm build` of a file with two such display formulas and text between them reports one error for each, exits with 1 and writes no PDF; `pgm check` reports the same errors. The test needs no Typst

Further cases, each as inline and as display math:

- [x] Unclosed: a run of one and of three backticks; a run of three followed by a shorter run; a second raw text after a closed one; raw text directly after `#`; a backslash before the opening backtick (``#[\`a`]``)
- [x] Closed, no error: runs of one, two, three and four backticks; a shorter run inside a longer one; raw text over a line break; a backslash before the closing backtick (``#[`a\`]``)
- [x] No error: ``\` `` in embedded markup, and a backtick in a string, in a block comment and in a line comment
- [x] A backtick in math mode, before and after an embedded expression, and after `\#`, gives what doc 03 says
- [x] Quotes and comment signs in raw text, and the limits of decision 2, give what doc 03 says
- [x] ``$#[`$`]$`` and ``$$ #[`$`] $$`` give what doc 03 says

Other results:

- [x] A formula with unclosed raw text and another math fault gives one error, by the rank in doc 03
- [x] The message names raw text, and the hint gives a form that has no error when it is applied
- [x] Every other case in `TestINV_SRC_7_Delimiters`, `TestMathDelimiterInline`, `TestMathDelimiterEmbeddedMarkup` and `TestMathDelimiterRank` gives the same result as before, except where doc 03 changed
- [x] Integration: the closed cases compile as display math with Typst 0.15.1, and the text after the formula is printed as normal text (skipped without Typst)
- [x] `go vet ./... && go test ./...` is green

## Invariants covered

INV-SRC-7

## Done when

All acceptance items pass, `go vet ./... && go test ./...` is green, `design-reviewer` says PASS, and the status in `README.md` is set to `done`.

## Follow-ups

- [x] (fixed) The owner accepted the limit: stated in doc 03 and decision 1, pinned in `TestINV_SRC_7_Delimiters` ("limit, ..."). Finding: silent wrong result in `scanDelimiters` (`internal/md/math.go`): after the first `#`, a backtick that is back in math mode is paired with the backtick that really opens raw text, so the unclosed raw text is missed. Two formulas ``$$ #[x] ` a #[```] b $$`` and ``$$ #[x] ` c #[```] d $$`` with text between them: `pgm check` gives no error, `pgm build` exits with 0 and prints `#pm-p("body")[...` in the PDF (Typst 0.15.1). The same with inline math, and with ``$$ #[x] ` a #[`] b $$`` followed by ``$$ c ` ] d $$``. Doc 03 (Math capture rules) describes the simplification only as a false error, and its limit on missed backticks names only strings and comments. Either report these formulas or, if the owner accepts it, state the limit in doc 03; add tests for both forms.
- [x] (fixed) Acceptance text corrected with the approval of the owner. Finding: Acceptance, "Unclosed", lists "a backslash before the only closing backtick", but by point d, doc 03 and Typst 0.15.1 that raw text is closed. The tests are right (``#[`a\`]`` closed, ``#[\`a`]`` unclosed); correct the acceptance text before ticking it.
- [ ] later: doc 03, Math capture rules, last item: the example `` `$`x`$` `` is written in single backticks, so it renders as code `$`, a plain x and code `$`; it needs double backticks (fault from before this task).
