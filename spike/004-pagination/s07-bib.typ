// Spike 004, S0.7: BibTeX input, style choice, Cyrillic sort order.
//
// --input style=<built-in name or .csl path>  (default "ieee")
// --input lang=bg|en                          (default "bg")
// The order of the bibliography entries is read from the PDF text and from
// query(bibliography) is not possible, so run.sh extracts it with pdftotext.
// Citation order in the text is deliberately not the alphabetical order.

#let style = sys.inputs.at("style", default: "ieee")
#let lang = sys.inputs.at("lang", default: "bg")

#set page(width: 420pt, height: auto, margin: 20pt)
#set text(font: "Libertinus Serif", size: 10pt, lang: lang)

Стил: #raw(style), език: #raw(lang).

Цитати поотделно: #cite(<yankov2001>), #cite(<adams1999>), #cite(<shterev2010>).
Група `[@a; @b]` като съседни cite: #cite(<jovkov2015>)#cite(<irecek1876>).
Още: #cite(<angelova2020>) #cite(<muller2018>) #cite(<aglov2005>) #cite(<petrov2012>).
С уточнение: #cite(<petrov2012>, supplement: [с. 12]).

#bibliography("refs.bib", style: style)
