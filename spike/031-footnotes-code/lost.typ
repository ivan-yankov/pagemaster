// Spike 031: a line that Typst 0.15.1 loses. Plain Typst, without any library: a breakable block
// with 11 lines and a footnote of 14 lines in line 10. Line "T" is not in the PDF.
#set page(width: 300pt, height: 250pt, margin: 30pt)
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 0.95em, bottom-edge: -0.25em)
#set par(leading: 3pt, spacing: 0pt)
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
#let note-lines = int(sys.inputs.at("k", default: "14"))
#let body = [#lines(int(sys.inputs.at("n", default: "9"))) #linebreak() T#footnote(lines(note-lines)) #linebreak() last]
#if sys.inputs.at("bare", default: "no") == "yes" { body } else { block(width: 100%, body) }
