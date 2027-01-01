# Fonts and language

How to get correct Bulgarian text and suitable fonts.

## Fonts

The font of the whole document is set in the style `body`, and that of program code in the style `code`:

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  body:
    font: { family: "Libertinus Serif", size: 11pt }
  code:
    font: { family: "DejaVu Sans Mono", size: 9pt }
```

The name is the one that `pgm fonts` shows. By default the text uses Noto Serif and the code uses DejaVu Sans Mono. A presentation uses Noto Sans and Noto Sans Mono. Formulas always use New Computer Modern Math.

`pgm` can find fonts in three places:

1. in the directory `fonts/` of the project;
2. among the fonts of the system, unless `pgm.yml` has `ignore_system: true`. A new article, book or presentation has it, so there the fonts of the system are not used;
3. in Typst itself: Libertinus Serif, New Computer Modern, New Computer Modern Math and DejaVu Sans Mono.

`pgm init` puts Noto Serif, DejaVu Sans Mono, Noto Sans and Noto Sans Mono in `fonts/` of every new project, whatever its type, so you do not have to install them. In a project without them, for example an older one, copy them from the library below.

A project without `ignore_system: true`, for example an older one, also uses the fonts of the system. If the same font is then both installed on the computer and in `fonts/`, the one on the computer is used, without a message. It may be another version. To use only the files of the project, see "The same result on every computer" below.

### More fonts from the PageMaster library

The directory [assets/fonts](../../../assets/fonts/) of the PageMaster repository has these fonts, each in its own directory with its licence:

| Font | Directory | In a new project |
|---|---|---|
| Noto Serif | `NotoSerif` | yes |
| DejaVu Sans Mono | `DejaVuSansMono` | yes |
| Noto Sans | `NotoSans` | yes |
| Noto Sans Mono (no italic) | `NotoSansMono` | yes |
| JetBrains Mono | `JetBrainsMono` | no |
| Liberation Serif | `LiberationSerif` | no |
| Liberation Sans | `LiberationSans` | no |
| Liberation Mono | `LiberationMono` | no |

No command adds a font from the library to a project. Copy it by hand, for example JetBrains Mono:

1. Copy the whole directory `assets/fonts/JetBrainsMono/` of the repository into `fonts/` of your project, so that you have `fonts/JetBrainsMono/`. Keep the licence file in it.
2. Set the font in `styles.yml`. The name has spaces, unlike the name of the directory:

<!-- snippet: yaml file=styles.yml -->
```yaml
styles:
  code:
    font: { family: "JetBrains Mono", size: 9pt }
```

3. Run `pgm fonts` in the project. The list must have `JetBrains Mono` with files from `fonts/JetBrainsMono/`, and there must be no warning `W-FONT-MISSING` for it.

You can add fonts from other places in the same way.

### Suitable fonts

These fonts have Cyrillic letters and an open licence:

| Font | Licence | Bulgarian letter forms |
|---|---|---|
| Noto Serif, Noto Sans, JetBrains Mono | OFL | not confirmed |
| Noto Sans Mono | OFL | no, in the version that we tested |
| DejaVu Serif, DejaVu Sans, DejaVu Sans Mono | free (Bitstream Vera and Arev) | no |
| Liberation Serif, Liberation Sans, Liberation Mono | OFL | no |
| PT Serif | OFL | not confirmed |
| Source Serif 4, Source Sans 3 | OFL | reported, but not checked by us |

For the Bulgarian forms see "Bulgarian language" below.

### The same result on every computer

A new article, book or presentation has this line in `pgm.yml`, and the fonts of the built-in templates in `fonts/`. In an older project, put all the fonts that you need in `fonts/` and write the line yourself:

<!-- snippet: yaml file=pgm.yml -->
```yaml
fonts: { paths: [fonts], ignore_system: true }
```

Then `pgm` does not use the fonts installed on the computer, only those in `fonts/` and in Typst itself, and the result is the same everywhere. `paths` can have other directories too.

A font that is only installed on the computer is then not found: `pgm build` gives the warning `W-FONT-MISSING` and uses another font. There are two ways to use such a font:

- copy its files into `fonts/`. The result stays the same on every computer;
- set `ignore_system: false`. Then all fonts of the system are used, and the result can be different on another computer.

With `ignore_system: true`, so also in a new project, a character that no available font has is printed as a box, and `pgm build` gives no message. Without the fonts of the system this can happen more often. There is an error only if `output.pdf_standard` is set. So look at unusual characters in the finished PDF, and add a font that has them to `fonts/`.

## Checking fonts

<!-- snippet: sh project=article -->
```sh
pgm fonts
```

<!-- snippet: output -->
```text
...
DejaVu Sans Mono
  normal 400 100% (embedded)
...
Libertinus Serif
  normal 400 100% (embedded)
...
```

The line without an indent is the name of the font. Below it are its variants: kind (`normal` or `italic`), weight (400 is regular, 700 is bold), width and file. `(embedded)` means that the font is built into Typst.

If a style uses a font that is missing, the list is followed by the warning `W-FONT-MISSING` with the name of the font and the styles that use it. `pgm build` gives the same warning. The PDF is created, but with another font. Add the font files to `fonts/`, or change `family` in `styles.yml`. If the font is installed on the computer, you can also set `ignore_system: false` in `pgm.yml`, see "The same result on every computer" above.

`pgm check` does not check fonts.

## Bulgarian language

<!-- snippet: yaml file=pgm.yml -->
```yaml
language: bg
```

This is the value in a new project. It decides:

- the words that `pgm` adds: "Фигура" (figure), "Таблица" (table), "Съдържание" (contents) and others;
- which forms of the letters are used, if the font has more than one.

The possible languages are `bg` and `en`.

### Bulgarian letter forms

In Bulgarian typography, letters such as "д", "л" and "т" have a form of their own, different from the Russian one. Whether you see it depends only on the font:

- Source Serif 4 and Source Sans 3 are reported to have the Bulgarian forms and to use them for Bulgarian text, but we have not checked them. If you choose one of them, look at the letters in the finished PDF.
- DejaVu, Liberation and Libertinus Serif have only the Russian forms.
- Some fonts, for example FreeSerif, keep the Bulgarian forms as an additional set. `pgm` cannot turn it on, and the text keeps the Russian forms.

## Labels

The words "Figure", "Table", "Appendix" and "Contents" come from a built-in list for the language of the document. To change some of them in a Bulgarian document, create the file `locales/bg.yml` in the project:

<!-- snippet: yaml file=locales/bg.yml -->
```yaml
names:
  figure: "Фиг."
  table: "Табл."
  bibliography: "Използвана литература"
```

Write only the labels that you change. For an English document the file is `locales/en.yml`:

<!-- snippet: yaml file=locales/en.yml -->
```yaml
names:
  figure: "Fig."
  bibliography: "Bibliography"
```

| Key | Bulgarian | English | Where it appears |
|---|---|---|---|
| `figure` | Фигура | Figure | captions and cross-references |
| `table` | Таблица | Table | captions and cross-references |
| `scheme` | Схема | Scheme | captions and cross-references |
| `section` | Раздел | Section | cross-references to headings |
| `appendix` | Приложение | Appendix | headings of appendices and cross-references |
| `equation` | Формула | Equation | cross-references, if their format has `{name}` |
| `contents` | Съдържание | Contents | title of `{toc}` |
| `list_of_figures` | Списък на фигурите | List of Figures | title of `{lof}` |
| `list_of_tables` | Списък на таблиците | List of Tables | title of `{lot}` |
| `index` | Азбучен указател | Index | title of `{index}` |
| `bibliography` | Литература | References | title of `{bibliography}` |

The list also has the keys `chapter` ("Chapter"), `abstract` ("Abstract") and `keywords` ("Keywords"), but `pgm` does not print these words. If you need them, type them in the text.

## Quotes and hyphenation

By default quotes are printed as they are written. If you want typographic quotes, type them directly:

<!-- snippet: markdown -->
```md
The book “Two New Sciences” is from the year 1638.

Книгата „Две нови науки“ е от 1638 година.

These are "straight" quotes.
```

Straight quotes can be turned into typographic ones automatically. Write in `pgm.yml`:

<!-- snippet: yaml file=pgm.yml -->
```yaml
text: { smart_quotes: true }
```

Words are not hyphenated at the end of a line, and this cannot be turned on:

<!-- snippet: yaml file=pgm.yml error=E-CFG-VALUE -->
```yaml
text: { hyphenation: true }
```

<!-- snippet: output -->
```text
pgm.yml:1:22: error E-CFG-VALUE: text.hyphenation: hyphenation is not available in version 1 (hint: remove the key or write hyphenation: false)
```

If the spaces between words become too large with justified text, set `align: left` in the style `body`.
