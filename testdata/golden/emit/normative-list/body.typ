#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-item("1.", ("1.", "2."), 0pt)[First point]

#v(6pt, weak: true)

#pm-p("body", indent: true)[Text under first point; may start with a tab (tab optional)\.]

#v(6pt, weak: true)

#pm-p("body")[Text continues here\.]

#v(6pt, weak: true)

#pm-item("1.1.", ("1.1.",), 20pt)[First sub\-point]

#v(6pt, weak: true)

#pm-p("body", base: 20pt)[Text under the first sub\-point\.]

#v(6pt, weak: true)

#pm-item("2.", ("1.", "2."), 0pt)[Second point]

#v(6pt, weak: true)

#pm-p("body")[Text under second point\.]
