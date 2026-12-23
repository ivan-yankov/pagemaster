# 07. Math, references, bibliography

## Math (R-MATH-*)

- Syntax is Typst math, passed through unchanged except for the wrapper (D-02). There is no converter in v1: `internal/emit/math.go` is the single place where math text is handled, so a LaTeX converter (FW-06) is added there.
- `$x$` (no inner leading/trailing space rule from doc 03) emits Typst inline math.
- `$$ x $$` emits a block equation in style `equation`, centred, numbered via `numbering.equation`.
- `$$ x $$ {#eq:name}` adds a label. `$$ x $$ {-}` is unnumbered. `{-#...}` is not valid (`E-SRC-MATH-SYNTAX`); write `{#eq:name -}`.
- A label on display math must have kind `eq`. Another known kind is a kind mismatch, reported by `resolve` (INV-REF-3).
- INV-REF-1: An unlabelled display formula is numbered but cannot be referenced.
- INV-REF-2: The number is placed at the right margin, vertically centred on the formula.
- Documentation must include a short Typst-vs-LaTeX math cheat sheet (user guide).

## Cross-references

- `{@label}` resolves to the displayed number per `refs.<kind>` (doc 05). Syntax and syntax errors: doc 03, Cross-references.
- A label on a figure must have kind `fig` or `sch`, a label on a table kind `tbl`. Another known kind is a kind mismatch, reported by `resolve` (INV-REF-3). `internal/md` registers these labels and reports syntax and duplicate errors at the start of the figure or table (doc 03, Labels).
- The label kind selects the counter: `sch` makes an image a scheme; an image without a label is a figure.
- INV-REF-3: Unknown label, duplicate label, or kind mismatch is an error before rendering (R-TOOL-4).
- INV-REF-4: References are dynamic in Typst (counters), so they follow renumbering. Labels are emitted as Typst labels with a deterministic mangling `pm-<kind>-<name>`.
- Optional later: page references `{@sec:x page}`.

## Citations and bibliography

- Input: BibTeX file(s) listed in `pgm.yml: bibliography`. Hayagriva/CSL-JSON are future work.
- Input format: classic BibTeX fields (`journal`, `address`, `school`, `month = jan`, TeX accents such as `{\"u}`) are read by Typst `bibliography()` (backlog 004, S0.7).
- Style: a built-in Typst style name or a CSL file path (`bibliography_style`). An unknown name is a Typst error. Typst has no built-in Bulgarian national style. Ship one or two at start (chosen in backlog task 030).
- Language: `pgm` sets `text(lang)` from the document language, because the bibliography sort order and the localized terms (title, "и", "и съавт.", "с.", "том") depend on it. With `lang: bg`, the built-in author-date styles `apa`, `chicago-author-date` and `iso-690-author-date` sort in Bulgarian letter order with Cyrillic before Latin; with `en` or `de`, Latin comes first. A custom CSL file that sorts on a name variable (`<key variable="author"/>`) does not get Bulgarian order even with `lang: bg`; sorting through a macro does (FW-11). Numeric styles such as `ieee` use citation order.
- `[@key]` and `[@a; @b]` emit Typst citations; `[@a; @b]` becomes adjacent `cite` calls, which Typst groups per style. `{bibliography}` places the list (style `bibliography`, title from locale).
- INV-REF-5: A citation key missing in the .bib is an error; an unused entry is a warning. Typst already rejects a missing key, but `pgm` reports it before rendering (R-TOOL-4). Typst is silent about unused entries, so `pgm` computes that warning itself.
- Known Bulgarian locale defects in Typst 0.15.1 (backlog 004, S0.7), deferred to FW-11: "Doctoral dissertation" not translated; `ieee` month abbreviation "Яну"; `apa` prints "(2015,)" for inproceedings/misc; `chicago-author-date` leaves stray conference text; `iso-690` prints `\url{..}` from `howpublished` literally.
