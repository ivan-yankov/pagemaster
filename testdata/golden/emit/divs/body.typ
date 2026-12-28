#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-titlepage()[

#pm-heading(1)[Alfa]
#metadata([Alfa])<pm-chapter>

#v(12pt, weak: true)

#pm-p("titlepage", after-kept: true)[Bravo #text(style: "italic")[b]; \#x]
]

#pagebreak()

#pm-heading(2)[Charlie]

#v(12.5pt, weak: true)

#pm-box("abstract", base: 13.2pt)[

#pm-p("abstract")[Delta]

#v(3012pt, weak: true)

#pm-item("●", ("●",), 0pt)[echo]

#v(4012pt, weak: true)

#pm-p("abstract")[foxtrot]

#v(12pt, weak: true)

#pm-heading(3)[Golf]

#v(12pt, weak: true)

#pm-p("abstract", base: 26.4pt, after-kept: true)[Hotel]
]

#v(15pt, weak: true)

#pm-p("body", base: 13.2pt)[India]

#v(3pt, weak: true)

#pm-p("body", base: 13.2pt)[Juliett]

#v(3004pt, weak: true)

#pm-item("1)", ("1)",), 13.2pt)[]

#v(4030pt, weak: true)

#pm-box("note", base: 13.2pt, markers: ("1)",))[

#pm-p("note")[Kilo]

#v(52pt, weak: true)

#pm-box("abstract")[

#pm-p("abstract")[Lima]
]
]

#v(30pt, weak: true)

#pm-box("note", base: 13.2pt)[

#pm-p("note")[Mike]
]

#pagebreak()

#pm-titlepage()[

#pm-p("titlepage")[November]
]

#pagebreak()

#pm-pages("I", 1)

#pm-p("body", base: 13.2pt)[Oscar]

#pagebreak()

#pm-titlepage()[

#pm-p("titlepage")[Papa]
]
