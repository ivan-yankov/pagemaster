#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-p("body")[Alfa \#x]

#v(6pt, weak: true)

#[
#set text(red)
*bravo* $x$ \ "c" &amp;

  #let d = [e] // comment
]

#v(6pt, weak: true)

#pm-p("body")[Charlie \[y\]]

#v(20pt, weak: true)

#pm-heading(2)[Delta]

#v(6pt, weak: true)

#[
]

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[echo \#x]

#v(6pt, weak: true)

#[
#line()
  foxtrot
]

#v(6pt, weak: true)

#pm-item("●", ("●",), 13.2pt)[]

#v(6pt, weak: true)

#[
golf
]

#v(12pt, weak: true)

#pm-quote(base: 13.2pt)[

#pm-p("quote")[hotel \#x]

#v(6pt, weak: true)

#[
india

  #v(1pt)
]
]

#v(18pt, weak: true)

#pm-box("abstract", base: 13.2pt)[

#[
#juliett
]

#v(18pt, weak: true)

#pm-p("abstract")[kilo \#x]
]
