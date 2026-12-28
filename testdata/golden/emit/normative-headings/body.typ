#import "pgm.typ": pm-p, pm-heading, pm-item, pm-equation, pm-figure, pm-table, pm-code, pm-box, pm-quote, pm-titlepage, pm-ref, pm-note, pm-toc, pm-lof, pm-lot, pm-idx, pm-index, pm-bibliography, pm-appendix-start, pm-pages, pm-page-layout

#pm-heading(1)[First point]
#metadata([First point])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", indent: true, after-kept: true)[Text under first point; may start with a tab (tab optional)\.]

#v(6pt, weak: true)

#pm-p("body")[Text continues here\.]

#v(20pt, weak: true)

#pm-heading(2)[First sub\-point]

#v(6pt, weak: true)

#pm-p("body", base: 20pt, after-kept: true)[Text under the first sub\-point\.]

#v(24pt, weak: true)

#pm-heading(1)[Second point]
#metadata([Second point])<pm-chapter>

#v(8pt, weak: true)

#pm-p("body", after-kept: true)[Text under second point\.]
