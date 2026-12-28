#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-lof(())

#v(6pt, weak: true)

#pm-lot(())

#v(8pt, weak: true)

#pm-p("body", after-kept: true)[Alfa]

#pagebreak()

#set page(..pm-page-layout("wide"))

#pm-p("body")[Bravo]

#colbreak()

#pm-p("body")[Charlie]

#pagebreak()

#set page(..pm-page-layout("default"))

#pm-heading(2)[Delta]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt, after-kept: true)[Echo]

#v(6pt, weak: true)

#columns(3)[

#pm-p("body", base: 13.2pt, after-kept: true)[Foxtrot]

#colbreak()

#pm-p("body", base: 13.2pt)[Golf]
]

#v(6pt, weak: true)

#pm-p("body", base: 13.2pt)[Hotel]

#pagebreak()

#pm-titlepage()[

#pm-p("titlepage")[India]
]

#pagebreak()

#set page(..pm-page-layout("wide"))

#pm-pages("I", 1)

#pm-p("body", base: 13.2pt)[Juliett]
