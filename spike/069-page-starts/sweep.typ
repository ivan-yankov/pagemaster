// Spike 069: a heading with a footnote next to a page break. One case for each height x of a
// filler: the filler, the subject, a page break, then text that starts the next page. Records where
// the marker, the start and the end of the note and the next text are. The heading is drawn as
// pgm.typ draws it (spike/031-footnotes-code, subject head-reserve).
#let subject = sys.inputs.at("subject")
#let note-lines = int(sys.inputs.at("note", default: "1"))

#set page(width: 300pt, height: 250pt, margin: 30pt)
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 0.95em, bottom-edge: -0.25em)
#set par(leading: 3pt, spacing: 0pt)
#set block(spacing: 0pt)
#set footnote.entry(gap: 2pt, clearance: 6pt)

#let at(l) = box(width: 0pt, height: 0pt)[#metadata(none)#l]
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
#let note = [X#at(<mark>)#footnote[#at(<entry>)#lines(note-lines)#at(<end>)]]
// The reserve of pgm.typ: a gap of 6pt and three lines of body.
#let heading-with(reserve, body) = {
  block(width: 100%, sticky: true, breakable: false, inset: (bottom: reserve), body); v(-reserve)
}
#let subjects = (
  "before, reserve": () => heading-with(48pt)[H #note],
  "before, no reserve": () => heading-with(0pt)[H #note],
  "before, plain sticky block": () => block(width: 100%, sticky: true)[H #note],
  "before, paragraph": () => [A #note],
  "after": () => [A#at(<mark>)],
)
#let xs = range(0, 180)
#for (i, x) in xs.enumerate() {
  if i > 0 { pagebreak() }
  [#metadata(x)<case>]
  block(height: x * 1pt, width: 100%)
  v(6pt, weak: true)
  (subjects.at(subject))()
  pagebreak()
  if subject == "after" { heading-with(48pt)[#at(<next>)H #at(<head>)#footnote[#at(<entry>)#lines(note-lines)#at(<end>)]] } else [N#at(<next>)]
}
#context {
  let pages(l) = query(l).map(m => m.location().position().page)
  let (cases, marks, entries, ends, nxt) = (<case>, <mark>, <entry>, <end>, <next>).map(pages)
  // The marker of the note: in the subject, or in the heading after the break.
  let home = if subject == "after" { nxt } else { marks }
  let spans(f) = { // joins consecutive heights
    let out = ()
    for i in xs.filter(f) { if out.len() > 0 and i == out.last().last() + 1 { out.last().last() = i } else { out.push((i, i)) } }
    out.map(((a, b)) => str(a) + "-" + str(b)).join(" ", default: "none")
  }
  [#metadata((
    moves: spans(i => marks.at(i) > cases.at(i)),
    early: spans(i => entries.at(i) < home.at(i)),
    late: spans(i => entries.at(i) > home.at(i)),
    split: spans(i => ends.at(i) > entries.at(i)),
    extra-page: spans(i => nxt.at(i) != marks.at(i) + 1),
  ))<result>]
}
