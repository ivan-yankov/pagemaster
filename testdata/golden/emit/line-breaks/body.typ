#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-p("body")[Alfa#linebreak();bravo #text(style: "italic")[charlie#linebreak();delta]; #raw("echo");#linebreak();$x$#linebreak();foxtrot\.]

#v(6pt, weak: true)

#pm-item("●", ("●",), 0pt)[golf#linebreak();hotel]

#v(12pt, weak: true)

#pm-quote()[

#pm-p("quote")[india#linebreak();juliett]
]

#v(18pt, weak: true)

#pm-box("abstract")[

#pm-p("abstract", noted: true)[kilo#linebreak();lima#pm-note(1)[papa#linebreak();quebec];]
]

#v(12pt, weak: true)

#pm-p("body")[mike#linebreak();november#pm-idx(1); oscar]

#v(24pt, weak: true)

#pm-index((
  ([mike november], (1,)),
))
