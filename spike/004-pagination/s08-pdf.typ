// Spike 004, S0.8: one small document with the elements pgm emits
// (title, headings, paragraph, list, table, figure, inline and display math,
// footnote, link), compiled with each --pdf-standard value by run.sh.
// --input title=0 omits document.title (to see which standards need it).
// --input alt=1 gives every equation and the figure an alt text
// (math.equation(alt:), figure(alt:)), needed by PDF/A-*a and PDF/UA-1.

#let with-title = sys.inputs.at("title", default: "1") == "1"
#let with-alt = sys.inputs.at("alt", default: "0") == "1"
#let alt(s) = if with-alt { s } else { none }
#set document(title: if with-title { "Пробен документ" } else { none }, author: "Spike 004")
#set page(paper: "a5", margin: 20mm)
#set text(font: "Libertinus Serif", size: 10pt, lang: "bg")
#set heading(numbering: "1.1")
#set math.equation(numbering: "(1)")

= Въведение

Обикновен абзац на български с бележка под линия#footnote[Бележка.] и връзка
#link("https://example.org")[example.org]. Формула в реда #math.equation(alt: alt("a на квадрат плюс b на квадрат равно на c на квадрат"), $a^2 + b^2 = c^2$).

#math.equation(block: true, alt: alt("интеграл от 0 до 1 от x на квадрат dx равно на една трета"), $integral_0^1 x^2 dif x = 1/3$) <eq1>

- първи елемент
- втори елемент

#table(columns: 2, table.header[*Колона*][*Стойност*], [а], [1], [б], [2])

#figure(rect(width: 50%, height: 20pt, fill: luma(200)), alt: alt("Сив правоъгълник"), caption: [Фигура (векторна)])

= Заключение

Препратка към @eq1.
