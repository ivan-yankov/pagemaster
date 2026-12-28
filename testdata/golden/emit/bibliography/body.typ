#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-toc()

#v(24pt, weak: true)

#pm-lof(([Fig],))

#v(24pt, weak: true)

#pm-heading(1)[One #cite(label("a+b/c"));]
#metadata([One])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", after-kept: true)[Text #cite(label("иванов2001"));#cite(label("k:1.2"));(x), #text(style: "italic")[it #cite(label("k"));];\.]

#v(18pt, weak: true)

#pm-figure("figure", image("../a.png"), caption: [Fig #cite(label("k"));])

#v(12pt, weak: true)

#pm-item("●", ("●",), 0pt)[item #cite(label("k"));]

#v(24pt, weak: true)

#pm-bibliography(bibliography("bibliography.bib", title: none, style: "iso-690-numeric"))

#v(6pt, weak: true)

#pm-p("body")[last]
