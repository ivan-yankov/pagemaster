// Font discovery sample. Each line requests one family; with fallback
// enabled Typst substitutes another font and warns "unknown font family".
#set page(width: 150mm, height: auto, margin: 6mm)
#set text(lang: "bg", size: 12pt)

#text(font: "DejaVu Serif")[DejaVu Serif: Вълкът гледа към дъжда.]

#text(font: "Ubuntu")[Ubuntu: Вълкът гледа към дъжда.]

#text(font: "PgmNoSuchFont")[PgmNoSuchFont: Вълкът гледа към дъжда.]

#text(font: "PgmNoSuchFont", fallback: false)[PgmNoSuchFont, fallback false: Вълкът.]
