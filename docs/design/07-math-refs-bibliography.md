# 07. Math, references, bibliography

## Math (R-MATH-*)

- Syntax is Typst math, passed through unchanged except for the wrapper (D-02). There is no converter in v1: `internal/emit/math.go` is the single place where math text is handled, so a LaTeX converter (FW-06) is added there.
- `$x$` (no inner leading/trailing space rule from doc 03) emits Typst inline math.
- `$$ x $$` emits a block equation in style `equation`, centred, numbered via `numbering.equation`.
- `$$ x $$ {#eq:name}` adds a label. `$$ x $$ {-}` is unnumbered. `{-#...}` is not valid.
- INV-REF-1: An unlabelled display formula is numbered but cannot be referenced.
- INV-REF-2: The number is placed at the right margin, vertically centred on the formula.
- Documentation must include a short Typst-vs-LaTeX math cheat sheet (user guide).

## Cross-references

- `{@label}` resolves to the displayed number per `refs.<kind>` (doc 05).
- INV-REF-3: Unknown label, duplicate label, or kind mismatch is an error before rendering (R-TOOL-4).
- INV-REF-4: References are dynamic in Typst (counters), so they follow renumbering. Labels are emitted as Typst labels with a deterministic mangling `pm-<kind>-<name>`.
- Optional later: page references `{@sec:x page}`.

## Citations and bibliography

- Input: BibTeX file(s) listed in `pgm.yml: bibliography`. Hayagriva/CSL-JSON are future work.
- Style: a CSL style name or path (`bibliography_style`). Ship one or two at start (chosen in backlog task 030).
- `[@key]` and `[@a; @b]` emit Typst citations. `{bibliography}` places the list (style `bibliography`, title from locale).
- INV-REF-5: A citation key missing in the .bib is an error; an unused entry is a warning.
- Cyrillic sorting and Bulgarian national style: verified in spike S0.7 (backlog 004); deferred improvements in FW-11.
