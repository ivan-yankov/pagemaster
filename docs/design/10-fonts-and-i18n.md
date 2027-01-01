# 10. Fonts and localisation

## Fonts

- The build searches three sources: the directories in `fonts.paths` (default: project `fonts/`; passed with `--font-path`), the system fonts unless `fonts.ignore_system: true` (recommended for reproducible builds, requires all other fonts of the document in `fonts.paths`), and the fonts embedded in the pinned Typst binary (always on, D-14).
- The code default of `fonts.ignore_system` is `false` (doc 04), but new projects of the built-in types `article`, `book` and `presentation` set it to `true` (D-74, D-77). A font that is only on the system is then not found (`W-FONT-MISSING`, see below). Remedies: copy its files into `fonts/`, or set `ignore_system: false`.
- The same font in two sources: if a system font and a font in `fonts.paths` have the same family, style, weight and stretch, Typst uses the system font and gives no message. Only `fonts.ignore_system: true` guarantees that the system font is not used. This was measured with Typst 0.15.1 on Linux only (backlog 067, Results). No order is known between an embedded font and one in `fonts.paths`: with DejaVu Sans Mono the PDF was identical with and without the installed files.
- Typst 0.15.1 embeds Libertinus Serif, New Computer Modern, New Computer Modern Math and DejaVu Sans Mono. Formulas use New Computer Modern Math (doc 07, Math).
- A style names one font family (`font.family`). A family not found is a warning `W-FONT-MISSING`. Typst itself only warns (`unknown font family`, exit 0) and falls back to another available font; `pgm build` maps that warning (doc 08). The warning does not name the fallback font: Typst chooses fallbacks per character and never reports them.
- `pgm fonts` lists the fonts visible to the build on stdout, without blank lines. Each family is followed by all its variants (style, weight, stretch, path); embedded fonts show `(embedded)` as path. Families are sorted case-insensitively, variants by style (in the order normal, italic, oblique), weight, stretch, path:

  ```text
  Ubuntu
    normal 400 100% /usr/share/fonts/truetype/ubuntu/Ubuntu-C.ttf
    normal 400 100% /usr/share/fonts/truetype/ubuntu/Ubuntu-R.ttf
  ```

- A variable font is one line in this list. Its weight and stretch are ranges if the font has these axes, for example `normal 400-700 100% <path>`, and it is sorted by the start of the range. A font with an italic or slant axis also has only one line, under the style of the axis default, so its italic is not visible in the list.
- After the list, `pgm fonts` compares it with the used families: `font.family` of every resolved style, including `code` (the set that `pgm.typ` measures, INV-BE-2). The match is on the whole name, case-insensitive. Each missing family gives one warning on stderr, sorted by family, with the style names in alphabetical order, without a position. Spellings that differ only in case give one warning, with the spelling of the alphabetically first style:

  ```text
  pgm: warning W-FONT-MISSING: font family "X" not found; used by styles: body, h1 (hint: ...)
  ```

- Decision (D-16): `pgm.typ` never sets `fallback: false`. Reason: backlog 001 showed (`spike/001-environment/out/font-path-compile.log`) that with `fallback: false` text in a missing family is dropped silently with only a warning; with the default `fallback: true` the text is kept in another font and `pgm` reports `W-FONT-MISSING`.
- Known limit: with `fonts.ignore_system: true`, as in new projects, a character that no available font has is printed as a box, and the build gives no message. It is an error only with `output.pdf_standard`.
- No usable font at all is the error `E-FONT-NONE` (exit code 1; detection: doc 08, Diagnostics). Hint: `add font files to a directory in fonts.paths, set fonts.ignore_system: false, or install the official Typst <version>`, where `<version>` is the pinned version (D-14).
- PageMaster has a font library in `assets/fonts/<Family>/` of its repository (D-73). Each family has static `.ttf` files for Regular, Italic, Bold and BoldItalic, as far as it has these variants, and its licence file. `assets/fonts/README.md` gives the source URL, version and SHA-256 of every file.

  | Group | Families (directory) |
  |---|---|
  | Embedded in `pgm`, and installed by every `pgm init` in `fonts/<Family>/` of the project | Noto Serif (`NotoSerif`), DejaVu Sans Mono (`DejaVuSansMono`), Noto Sans (`NotoSans`), Noto Sans Mono (`NotoSansMono`, no italic) |
  | Only in the library | JetBrains Mono (`JetBrainsMono`), Liberation Serif (`LiberationSerif`), Liberation Sans (`LiberationSans`), Liberation Mono (`LiberationMono`) |

  The first group is exactly the set of families that `font.family` names in the built-in templates, including `base`; a test compares them. `base`, `article` and `book` use Noto Serif and DejaVu Sans Mono, and `presentation` uses Noto Sans and Noto Sans Mono. Every new project gets all four, whatever its type (D-78). What `init` writes: doc 11, INV-INIT-7.
- Users put other font files in the project `fonts/` directory, from the library or from elsewhere. No command installs a family from the library. The build and `pgm fonts` treat installed fonts like any other files in `fonts.paths`.
- Recommended open-licensed families (backlog 001, S0.1; JetBrains Mono: backlog 067):

  | Family | Licence | Bulgarian forms (`locl` for `cyrl/BGR`) | Status |
  |---|---|---|---|
  | Source Serif 4 | OFL-1.1 | reported (`locl`, also `ss01`); not yet verified locally | candidate |
  | Source Sans 3 | OFL-1.1 | reported (since 3.006R); not yet verified locally | candidate |
  | IBM Plex Sans/Serif/Mono | OFL-1.1 | reported (Plex Sans also `ss06`); not yet verified locally. If Plex Sans has Bulgarian forms only in `ss06`, v1 does not use them (D-15) | candidate |
  | DejaVu Serif/Sans/Mono | Bitstream Vera and Arev licences; DejaVu changes are public domain | none: Russian forms | verified: DejaVu Serif, DejaVu Sans Mono; candidate: DejaVu Sans |
  | Liberation Serif/Sans/Mono | OFL-1.1 (2.x) | none: Russian forms | candidate |
  | Noto Serif/Sans/Sans Mono | OFL-1.1 | not confirmed; Russian forms in the tested Noto Sans Mono | verified: Noto Serif; candidate: Noto Sans, Noto Sans Mono |
  | JetBrains Mono | OFL-1.1 | not confirmed | candidate |
  | PT Serif | OFL-1.1 | not confirmed | candidate |

  A candidate becomes verified after it passes the zero-gap matrix of spike 040; edges are measured for any font automatically, verification only confirms it. The matrix covers regular text with the edges of the regular variant only, so "verified" says nothing about bold and italic text or about the four-variant method of D-18.

  Typst's default font, Libertinus Serif, has no Bulgarian forms. The three "reported" families must be checked by eye before user documentation recommends them for Bulgarian forms.

  The zero-gap matrix of backlog 040 is `spike/040-measured-edges/run.sh` (no overlap at a 0pt gap at 9, 11, 14 and 24pt). It is a manual check, not part of `go test`.
- Monospace and proportional fonts both work because offsets are lengths (INV-NUM-6).
- Text edges are per font family (D-18, doc 04 Spacing model): `pgm.typ` measures the probe string (its built-in probe, never replaced, followed by the user's `text.edge_probe_extra`, default `""`; doc 04) in each family used by a style, including the code font, and sets constant top and bottom edges for that family: the maximum over its regular, bold, italic and bold italic variants. The code style never uses the body font's edges. The measurement runs with normal font fallback (D-16), so characters of the probe that a family lacks are measured in the fallback font that will draw them. Backlog 040 (regular text only) found no overlap at a 0pt gap within the probe for Libertinus Serif, Noto Serif, DejaVu Sans Mono, DejaVu Serif, Inter, Fira Sans, Crimson Text, FreeSerif, Cardo and Gelasio at 9, 11, 14 and 24pt (`spike/040-measured-edges/out/intrusion-table.txt`).
- Platform notes:
  - Typst finds system fonts itself. Linux: it reads the fontconfig configuration files (`$FONTCONFIG_FILE`, `~/.config/fontconfig/fonts.conf`, `/etc/fonts/fonts.conf`) without calling libfontconfig; fallback directories `/usr/share/fonts`, `/usr/local/share/fonts`, `~/.fonts`, `~/.local/share/fonts`. macOS (not verified on a Mac): `/Library/Fonts`, `/System/Library/Fonts`, `/System/Library/AssetsV2/com_apple_MobileAsset_Font*`, `/Network/Library/Fonts`, `~/Library/Fonts`.
  - `internal/fonts` lists fonts by running `typst fonts --variants` with the same `--font-path` and `--ignore-system-fonts` flags as the build. It does not scan OS directories itself, so the list matches what the build sees. Font-related platform code stays only in `internal/fonts`.
  - Ambiguous variants: two files of the same source can declare the same family, style, weight and stretch (e.g. `Ubuntu-C.ttf`, Ubuntu Condensed, declares family Ubuntu like `Ubuntu-R.ttf`). Typst may then pick either (seen in backlog 001: `font: "Ubuntu"` gave Ubuntu Condensed). This is a known risk; `typst fonts --variants` shows such duplicates. The same holds for two copies in `fonts.paths`: no rule is known. For a system font and a font in `fonts.paths` see "The same font in two sources" above.
- INV-FONT-1: PDF embeds all used fonts (engine behaviour). An integration test builds with `ignore_system: true` and two embedded families and asserts that each expected `/FontName` is present and that the number of `/Type/FontDescriptor` objects equals the number of `/FontFile` references.

## Language

- `language: bg` in `pgm.yml` is passed to the engine as `lang` so that Bulgarian letter forms (OpenType `locl`) are used when the font provides them. No PageMaster code is needed beyond passing it; documentation recommends suitable fonts. Confirmed in backlog 001: `lang: "bg"` turns on the font's `cyrl/BGR` `locl` rules; whether the result looks Bulgarian depends only on the font.
- `language` has no code default (INV-CFG-2). When it is not set, `pgm` emits no `lang`, and Typst uses its own default, `en`.
- Some fonts put Bulgarian forms in a stylistic set instead of `locl` (FreeSerif `ss01`, IBM Plex Sans `ss06`). Decision (D-15): not in v1. `pgm` passes only `lang`; styles cannot set `stylistic-set` or other OpenType features, so such fonts give Russian forms. Fonts reported to have Bulgarian forms in `locl` (Source Serif 4, Source Sans 3) are candidates: user documentation recommends them for Bulgarian forms only after the check by eye (see Fonts above).
- Hyphenation is off (FW-01). Quotes are straight by default, typographic with `text.smart_quotes: true` (D-07, doc 04).

## Locale files

`assets/locales/bg.yml` and `en.yml` embedded (loaded by `internal/i18n`); project `locales/<lang>.yml` overrides keys. `locales/<lang>.yaml` is not read; for the set `language` it is the error `E-PRJ-FILE-NAME` (doc 04, Misnamed config files).

```yaml
names:
  chapter: "Глава"
  section: "Раздел"
  appendix: "Приложение"
  figure: "Фигура"
  table: "Таблица"
  scheme: "Схема"
  equation: "Формула"
  contents: "Съдържание"
  list_of_figures: "Списък на фигурите"
  list_of_tables: "Списък на таблиците"
  index: "Азбучен указател"
  bibliography: "Литература"
  abstract: "Резюме"
  keywords: "Ключови думи"
```

- The example is `bg.yml`. `en.yml` has the same keys with the English labels, such as `index: "Index"`.
- `names.section` (en "Section", bg "Раздел") is used by references to headings of every level, except level-1 appendix headings, which use `names.appendix` (doc 05, `refs`).
- `names.chapter`, `names.abstract` and `names.keywords` are never printed. Authors who need these words type them in the text.
- INV-I18N-1: No user-visible label is hard-coded in Go or Typst; everything comes from locale keys. A missing key is an error (`E-I18N-LABEL`).

### Locale error codes

`pgm check` loads the locale of the set `language`, including the project override, so it reports `E-I18N-LANG`, errors in the locale file and a misnamed locale file (`E-PRJ-FILE-NAME`, not for an unknown language). An empty string counts as set and is an unknown language.

When `language` is not set, no locale is loaded. An element that prints a label is then `E-I18N-LANG` at that element, reported by `resolve.Check` (D-46). These elements are `{toc}`, `{lof}`, `{lot}`, `{index}`, `{bibliography}`, a numbered figure, scheme or table, a numbered level-1 appendix heading, and a reference whose format contains `{name}` (doc 05). A reference that already has another error is not reported again. For a document without such an element nothing is reported.

| Code | Meaning | Position |
|---|---|---|
| `E-I18N-LANG` | `language` names a language that has no built-in locale; the one-line hint lists the available languages | the `language:` key in `pgm.yml` (line:col) |
| `E-I18N-LANG` | `language` is not set, but the document has an element that prints a label; hint: set `language` in `pgm.yml` | the element in the content file (line:col) |
| `E-I18N-LABEL` | the locale has no label for a key; the message names the key and the language; hint: the built-in locale is incomplete, report it as a PageMaster bug | file `locales/<lang>.yml`, no line |

`E-I18N-LABEL` has no line because no file declares the key: project overrides cannot add unknown keys, so a missing label means that the built-in locale is incomplete. A syntax error in a locale file is `E-CFG-SYNTAX`, as for config files (doc 04, Config error codes). Decision: D-39.
