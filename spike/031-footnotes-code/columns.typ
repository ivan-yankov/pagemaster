// Spike 031, question 3: notes in a page with 2 columns and in columns() on a page with one.
#set page(width: 300pt, height: 250pt, margin: 30pt)
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 0.95em, bottom-edge: -0.25em)
#set par(leading: 3pt, spacing: 0pt)
#set block(spacing: 0pt)
#set footnote.entry(gap: 2pt, clearance: 6pt)
#set columns(gutter: 15pt)
#show footnote.entry: it => layout(size => {
  let n = counter(footnote).at(it.note.location()).first()
  [#metadata((n, size.width))<entry>]
  it
})
#let l(n) = range(n).map(i => [x]).join(linebreak()) + linebreak()
#let f = [A#footnote[note]#[#metadata(none)<mark>]]
#let b(body) = block(width: 100%, body)
#let cases = (
  "page columns, notes in both": { set page(columns: 2); [#l(3)#f#colbreak()#l(2)#f] },
  "page columns, text flows over 2 pages": { set page(columns: 2); for i in range(10) { b[#l(5)#f] } },
  "div, notes in both": { b[#l(2)#f]; columns(2)[#b[#l(2)#f]#colbreak()#b[#l(2)#f]]; b[after #f] },
  "div, text flows over 2 pages": { b[#l(2)#f]; columns(2, for i in range(8) { b[#l(5)#f] }); b[after #f] },
  "div on a page with 2 columns": { set page(columns: 2); b(f); columns(2)[#b[#l(2)#f]#colbreak()#b(f)] },
  "div with one long column, note low in the first column, then the second": { columns(2)[#b[#l(9)#f]#colbreak()#b(f)] },
)
#cases.at(sys.inputs.case)
#context {
  let place(it) = { let p = it.location().position(); "p" + str(p.page) + " x" + str(calc.round(p.x.pt())) + " y" + str(calc.round(p.y.pt())) }
  [#metadata((
    markers: query(<mark>).enumerate().map(((i, m)) => str(i + 1) + ": " + place(m)).join(", "),
    notes: query(<entry>).map(e => str(e.value.first()) + ": " + place(e) + " width " + str(calc.round(e.value.last().pt()))).join(", "),
  ))<result>]
}
