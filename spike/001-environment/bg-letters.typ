// Bulgarian letter-form sample.
// Inputs (typst compile --input key=value):
//   font  - font family name (default "Libertinus Serif")
//   lang  - text language (default "bg")
//   ss    - stylistic set number, 0 = none (default "0")
//   bare  - "1" omits the caption line, so PNGs of different runs can be
//           compared byte for byte (default "0")
#let font = sys.inputs.at("font", default: "Libertinus Serif")
#let lang = sys.inputs.at("lang", default: "bg")
#let ss = int(sys.inputs.at("ss", default: "0"))
#let bare = sys.inputs.at("bare", default: "0") == "1"

#set page(width: 170mm, height: auto, margin: 8mm)
#set text(font: font, lang: lang, size: 14pt, hyphenate: false,
  stylistic-set: if ss == 0 { none } else { ss })

#if not bare [#text(size: 9pt, font: "DejaVu Sans Mono", lang: "en")[font: #font, lang: #lang, stylistic-set: #ss]]

#text(size: 40pt)[в г д ж и к л п т ц ч ш щ ю]

#text(size: 40pt)[В Г Д Ж И К Л П Т Ц Ч Ш Щ Ю]

// Further letters that have Bulgarian forms in some fonts.
#text(size: 40pt)[б з й ъ ь б]

Вълкът гледа към дъжда, а жълтата птица чуруликаше; щъркелът юначно прелиташе над целия кът.
