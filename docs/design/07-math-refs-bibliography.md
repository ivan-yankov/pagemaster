# 07. Math, references, bibliography

## Math (R-MATH-*)

- Syntax is Typst math, passed through unchanged except for the wrapper (D-02). There is no converter in v1: `internal/emit/math.go` is the single place where math text is handled, so a LaTeX converter (FW-06) is added there.
- `$x$` (no inner leading/trailing space rule from doc 03) emits Typst inline math (form: doc 08, Emission rules). It has no number and does not change the equation counter. Its size follows the text around it. Height of lines with a formula: doc 04, Spacing model.
- Known limit: bold and italic do not change an inline formula, and an underline is interrupted at it. Write the style in the formula, for example `$bold(x)$`.
- Inline and display math use Typst's default math font, New Computer Modern Math, which is embedded in Typst (doc 10). There is no config key for it.
- `$$ x $$` emits a block equation in style `equation`, centred by default (doc 05, Layout model), numbered via `numbering.equation`.
- The rows of a multi-line formula are separated by Typst's own row gap of `0.65em`. The `line_gap` of the style `equation` does not apply between them, because rows of tall formulas nearly touch with `line_gap` (doc 04, Spacing model).
- `$$ x $$ {#eq:name}` adds a label. `$$ x $$ {-}` is unnumbered. `{-#...}` is not valid (`E-SRC-MATH-SYNTAX`); write `{#eq:name -}`. Only `#id` and `-` are allowed: a class or a `key=value` pair (`{.big size=3}`) is `E-SRC-MATH-SYNTAX` too, and the whole set is dropped (doc 03, Attributes; D-71).
- A label on display math must have kind `eq`. Another known kind is a kind mismatch, reported by `resolve` (INV-REF-3).
- INV-REF-1: An unlabelled display formula is numbered but cannot be referenced.
- INV-REF-2: The number ends at the right margin. For a formula of one line it stands on the baseline of the formula; for a formula of several lines it is vertically centred on the formula. This is the native Typst placement.
- Documentation must include a short Typst-vs-LaTeX math cheat sheet (user guide).

## Cross-references

- `{@label}` resolves to the displayed number per `refs.<kind>` (doc 05). Syntax and syntax errors: doc 03, Cross-references.
- A label on a figure must have kind `fig` or `sch`, a label on a table kind `tbl`. Another known kind is a kind mismatch, reported by `resolve` (INV-REF-3). `internal/md` registers these labels and reports syntax and duplicate errors at the start of the figure or table (doc 03, Labels).
- A label on a level-1 heading after `{appendix}` must have kind `app`, numbered or not. A label on any other heading, including deeper headings in an appendix, must have kind `sec`. Another known kind is a kind mismatch (INV-REF-3).
- A `{@label}` to an unnumbered (`{-}`) heading, equation, figure, scheme or table is an error `E-REF-UNNUMBERED`, because there is no number to show. It is reported at the `{` of every such reference: also when a label is referenced several times, for forward references, and across content files. The error is on the reference: a label on an unnumbered element that nothing refers to is valid.
- With `numbering.heading.enabled: false` every heading outside the appendix is unnumbered (doc 05 INV-NUM-1), so every reference to one is `E-REF-UNNUMBERED`, by the same rules. References to numbered headings in the appendix, of every level, and to numbered equations, figures, schemes and tables work as before.
- The label kind selects the counter: `sch` makes an image a scheme; an image without a label is a figure.
- INV-REF-3: Unknown label, duplicate label, kind mismatch, or a reference to an unnumbered heading, equation, figure, scheme or table is an error before rendering (R-TOOL-4). Duplicate labels are reported by `internal/md` as `E-SRC-LABEL-DUPLICATE` (doc 03, Labels); `resolve` does not report them again.
- INV-REF-4: References are dynamic in Typst (counters), so they follow renumbering. Labels are emitted as Typst labels with a deterministic mangling `pm-<kind>-<name>`.
- Optional later: page references `{@sec:x page}`.

## Citations and bibliography

- Input: one BibTeX file, named in `pgm.yml: bibliography`. An empty string counts as not set. Hayagriva/CSL-JSON are future work. A file that is not valid UTF-8 is `E-PRJ-ENCODING`, in `pgm check` and `pgm build` (doc 04, Encoding of referenced files).
- Input format: classic BibTeX fields (`journal`, `address`, `school`, `month = jan`, TeX accents such as `{\"u}`) are read by Typst `bibliography()` (backlog 004, S0.7).
- `pgm` reads only the entry keys and the fields `crossref` and `xdata`, with the lexical rules of Typst 0.15.1: `%` starts a comment outside values, a backslash in a value escapes the next character, and `@comment` ends at the first `}`. Malformed or duplicate entries (a duplicate key, `@book(...)` in parentheses, no comma after the key, an entry that is not closed) are not reported by `pgm check`; Typst rejects the file at build.
- Parent fields: `crossref` holds one key (a comma is part of the key), `xdata` a comma-separated list of keys. As in Typst 0.15.1:
  - Field names are read in any case. If a field is repeated in an entry, the last one wins.
  - In `xdata`, white space around the commas and empty items are ignored. White space at the very start or end of either value is part of the key, so that parent is not found.
  - Known limitation: `pgm` reads only plain braced and quoted values. Typst also resolves `@string` names, `#` concatenation, bare numbers, inner braces and escapes; a parent named that way can get `W-CITE-UNUSED`.
- Faults in parent fields are not reported by `pgm check`:
  - A parent key that is not in the file: Typst is silent too, and the inherited fields are absent.
  - Entries that name each other or themselves (a cycle), cited or not: Typst 0.15.1 crashes at build. `pgm check` still terminates.
- Style: `bibliography_style` in `pgm.yml` (doc 04, D-57).
  - A value ending in `.csl` is the path of a CSL file (doc 11, Referenced paths); anything else is a built-in Typst style name. The ending is case-sensitive, so `own.CSL` is taken as a style name, and so is an empty string; `pgm check` reports neither, and in `pgm build` Typst reports a file that is not found or an unknown style without a name. `pgm` ships no CSL files.
  - The default is `iso-690-numeric` for every language. Recommended: `iso-690-numeric` and `iso-690-author-date`; any other built-in name works too. Typst has no built-in Bulgarian national style.
  - A CSL file that is missing or cannot be read is `E-PRJ-MISSING-FILE` or `E-PRJ-READ`, one that is not valid UTF-8 is `E-PRJ-ENCODING`, and one in `build/` is `E-PRJ-BUILD-PATH` (doc 04), in `pgm check` and `pgm build`, also when `bibliography` is not set. An unknown name or invalid CSL content is `E-TYPST-COMPILE`, only in `pgm build`; an unknown name is reported at the line of `{bibliography}`.
  - Note styles (such as `chicago-notes`) are not tested.
- Language: `pgm` sets `text(lang)` from the document language, because the bibliography sort order and the localized terms (title, "и", "и съавт.", "с.", "том") depend on it. With `lang: bg`, the built-in author-date styles `apa`, `chicago-author-date` and `iso-690-author-date` sort in Bulgarian letter order with Cyrillic before Latin; with `en` or `de`, Latin comes first. A custom CSL file that sorts on a name variable (`<key variable="author"/>`) does not get Bulgarian order even with `lang: bg`; sorting through a macro does (FW-11). Numeric styles such as `ieee` use citation order.
- `[@key]` and `[@a; @b]` emit Typst citations; `[@a; @b]` becomes adjacent `cite` calls, which Typst groups per style. Typst also groups citations with only white space between them: `[@a] [@b]` is printed like `[@a; @b]`. `{bibliography}` places the title from the locale in style `toc_title` and the list in style `bibliography` (doc 06, Bibliography). Citations in headings and captions are printed there, but not in their copies in the table of contents, `{lof}`, `{lot}` and `{chapter}`.
- INV-REF-5: A citation key missing in the .bib is an error; an unused entry is a warning. Typst already rejects a missing key, but `pgm` reports it before rendering (R-TOOL-4). Typst is silent about unused entries, so `pgm` computes that warning itself. An entry is used if it is cited or reached from a cited entry through `crossref` or `xdata`: over any number of steps, through any mix of the two fields, in any file order, also within a cycle. A parent named only by an uncited entry is unused, like that entry; both get the warning.
- Known Bulgarian locale defects in Typst 0.15.1 (backlog 004, S0.7), deferred to FW-11: "Doctoral dissertation" not translated; `ieee` month abbreviation "Яну"; `apa` prints "(2015,)" for inproceedings/misc; `chicago-author-date` leaves stray conference text; `iso-690` prints `\url{..}` from `howpublished` literally.
- Known limits of the citation styles (Typst 0.15.1):
  - Quotation marks inside entries come from the citation style, not from `text.smart_quotes`: `ieee` prints curly quotes.
  - `iso-690-numeric` and `iso-690-author-date` print `Vol.`, `no.`, `p.`, `In`, `Online`, `Accessed` and `Available from` in English, also with `lang: bg`. So their lists do not have the localized terms "с." and "том".
  - `iso-690-author-date` can print the year twice, leaves a stray full stop in the entry of a web page (`Сайт. . Online.`), and has no hanging indent.

## Reference and citation codes

| Code | Meaning | Reported at |
|---|---|---|
| `E-REF-UNKNOWN` | reference to an undefined label | the `{` |
| `E-REF-KIND` | label kind does not fit its element | the start of the element |
| `E-REF-UNNUMBERED` | reference to an unnumbered heading (`{-}`, or heading numbers are off), equation, figure, scheme or table; every such reference is reported | the `{` |
| `E-CITE-UNKNOWN` | key not in the `.bib` file; every citation that has the missing key is reported, a key repeated within one citation once; not reported when the `.bib` file has `E-PRJ-READ` or `E-PRJ-ENCODING` (doc 04) | the `[` of the citation |
| `E-CITE-NO-BIBLIOGRAPHY` | the document has citations but no `{bibliography}`; reported once, only when `bibliography` is set in `pgm.yml` | the `[` of the first citation |
| `W-CITE-UNUSED` | `.bib` entry neither cited nor reached from a cited entry through `crossref` or `xdata` (INV-REF-5) | the `@` of the entry |

Keys are case-sensitive, also in `crossref` and `xdata`. At the same `[`, `E-CITE-UNKNOWN` comes before `E-CITE-NO-BIBLIOGRAPHY`. A reference to a label that has the wrong kind is not a second error. This also holds when the element is unnumbered: only the element's `E-REF-KIND` is reported, no `E-REF-UNNUMBERED`.
