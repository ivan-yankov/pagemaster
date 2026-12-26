// Spike 031, question 4: notes in a heading listed by two tables of contents, in the header of a
// table over several pages, and in a caption with a list of figures. pm-note is that of the library.
#import sys.inputs.at("lib"): *
#show: pm-setup
#let g = v(6pt, weak: true)
#let cell = [c]
#pm-toc()
#g
#pm-p("body")[First#pm-note(1)[PAR-A].]
#pagebreak()
#pm-heading(1)[Heading#pm-note(2)[HEAD] one]
#g
#pm-p("body")[Text#pm-note(3)[PAR-B].]
#g
#pm-table((auto, auto), ([H#pm-note(4)[TABLEHEAD]], [b]), range(100).map(i => ([r#i], [x])), caption: [Cap#pm-note(5)[CAPTION]])
#g
#pm-figure("figure", rect(height: 40pt), caption: [Fig#pm-note(6)[FIGCAP]])
#g
#pm-heading(2)[*Second* #pm-note(7)[HEAD-TWO]]
#g
#pm-p("body")[End#pm-note(8)[PAR-C].]
#pagebreak()
#pm-toc()
#g
#pm-lof(([Fig],))
#g
#pm-p("body")[After#pm-note(9)[LAST].]
