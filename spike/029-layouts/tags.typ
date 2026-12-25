// The structure of the PDF with a heading, a figure and a paragraph drawn in a grid cell
// (--input grid=yes) or in an unbreakable block.
#let keep(body) = if sys.inputs.grid == "yes" {
  block(sticky: true, grid(columns: 1fr, grid.cell(breakable: false, body)))
} else { block(sticky: true, breakable: false, body) }
#set heading(numbering: "1.")
#show heading: it => keep(it.body)
#show figure: it => keep(it.body + it.caption.body)
#outline()
= Alfa <a>
#keep[See @a and @f.]
#figure(rect(), caption: [Bravo]) <f>
