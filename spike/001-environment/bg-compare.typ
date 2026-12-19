// Side-by-side comparison of Cyrillic letter forms with lang "ru" and lang "bg"
// for every font in the list. Fonts that are not installed fall back and are
// reported by Typst as "unknown font family" warnings.
#set page(width: 260mm, height: auto, margin: 6mm)
#set text(hyphenate: false)

#let letters = "б в г д ж з и й к л п т ц ч ш щ ъ ь ю"
#let fonts = (
  "New Computer Modern",
  "Libertinus Serif",
  "Ubuntu",
  "FreeSerif",
  "DejaVu Serif",
  "DejaVu Sans",
  "Liberation Serif",
  "Noto Sans Mono",
  "C059",
)

#let row(f, lang, ss: none) = (
  text(font: "DejaVu Sans Mono", size: 8pt, lang: "en")[#f \ lang: #lang#if ss != none [, ss0#ss]],
  text(font: f, lang: lang, size: 22pt, stylistic-set: ss, letters),
)

#table(
  columns: (45mm, 1fr),
  stroke: 0.3pt + gray,
  align: horizon,
  ..for f in fonts {
    row(f, "ru") + row(f, "bg")
  },
  ..row("FreeSerif", "bg", ss: 1),
)
