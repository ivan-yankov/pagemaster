// Spike 031, question 1 with the real library (lib/pgm.typ: assets/typst/pgm.typ with the
// architect's pm-note). Pages of A4; the filler ends near the bottom of the page.
#import sys.inputs.at("lib", default: "lib/pgm.typ"): *
#let subject = sys.inputs.at("subject")
#let step = float(sys.inputs.at("step", default: "1"))
#let next = sys.inputs.at("next", default: "p")
#let from = float(sys.inputs.at("from", default: "560"))
#let costs = sys.inputs.at("costs", default: "")
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
#let m(l) = box(width: 0pt, height: 0pt)[#metadata(none)#l]
#let g = v(6pt, weak: true)
#let note(i) = [X#m(<mark>)#pm-note(i, [#m(<entry>)#lines(int(sys.inputs.at("note", default: "1")))])]
#let subjects = (
  "p-one": i => pm-p("body")[A #note(i)],
  "p-first": i => pm-p("body")[A #note(i) #linebreak() #lines(3)],
  "p-last": i => pm-p("body")[#lines(3) #linebreak() A #note(i)],
  "p-offset": i => pm-p("body", base: 20pt, indent: true)[#lines(3) #linebreak() A #note(i)],
  "item": i => pm-item([1.], ([1.],), 0pt)[#lines(3) #linebreak() A #note(i)],
  "head": i => pm-heading(1)[H #note(i)],
  // A heading without a note, before a paragraph with one (next=note): "alone" is then a stranded heading.
  "head-plain": i => pm-heading(1)[H #m(<head>)],
  "head-head": i => { pm-heading(1)[H #note(i)]; g; pm-heading(2)[H2] },
  "figure": i => pm-figure("figure", rect(height: 40pt), caption: [C #note(i)]),
  "box": i => pm-box("abstract")[#pm-p("body")[#lines(3) #linebreak() A #note(i)]],
  "table": i => pm-table((auto, auto), ([a], [b]), (([c], [d]), ([#note(i) #linebreak() x], [d]), ([c], [d]))),
)
#let nexts = (
  "p": i => pm-p("body")[N#m(<next>) #linebreak() #lines(4)],
  "note": i => pm-p("body")[N#m(<next>)#note(i)],
  "note4": i => pm-p("body")[N#m(<next>)#note(i) #linebreak() #lines(3)],
  "note-line2": i => pm-p("body")[N#m(<next>) #linebreak() #note(i) #linebreak() #lines(3)],
  "figure-note": i => pm-figure("figure", rect(height: 40pt), caption: [N#m(<next>) #note(i)]),
  // For a subject with a note of its own: this one has no marks.
  "note-too": i => pm-p("body")[N#m(<next>)#pm-note(1000 + i, [N]) #linebreak() #lines(3)],
  "p3": i => pm-p("body")[N#m(<next>) #linebreak() #lines(2)],
  "item": i => pm-item([1.], ([1.],), 0pt)[N#m(<next>) #linebreak() #lines(4)],
  "figure": i => pm-figure("figure", rect(height: 40pt), caption: [N#m(<next>)]),
  "table": i => pm-table((auto, auto), ([N#m(<next>)], [b]), (([c], [d]), ([c], [d]))),
)
#let xs = range(0, int((700 - from) / step)).map(i => from + i * step)
#show: pm-setup
// "page": the page has 2 columns; "div": the subject and the next block are in a columns() that
// starts at the filler, "div-last" in its last column.
#let columns-in = sys.inputs.at("columns", default: "no")
#set page(columns: 2) if columns-in == "page"
#let cols = if columns-in == "page" { 2 } else { 1 }
#let around(body) = if columns-in == "div" { columns(2, body) } else if columns-in == "div-last" { columns(2, colbreak() + body) } else { body }
#set text(costs: (orphan: 0%, widow: 0%)) if costs == "0"
#for (i, x) in xs.enumerate() {
  if i > 0 { pagebreak() }
  [#metadata(x)<case>]
  block(height: x * 1pt, width: 100%)
  g
  around({
    (subjects.at(subject))(i)
    g
    (nexts.at(next))(i)
  })
}
#context {
  // The page, plus 0.5 in its second column.
  let pages(l) = query(l).map(m => { let p = m.location().position(); p.page + if (cols == 2 and p.x > page.width / 2) { 0.5 } else { 0 } })
  let (cases, marks, entries, nxt) = (pages(<case>), pages(<mark>), pages(<entry>), pages(<next>))
  let heads = if subject == "head-plain" { pages(<head>) } else { marks }
  let ok = (marks.len(), entries.len(), nxt.len()).all(n => n == xs.len())
  let spans(f) = {
    let out = ()
    for (i, x) in xs.enumerate() { if f(i) { if out.len() > 0 and x - out.last().last() < step * 1.5 { out.last().last() = x } else { out.push((x, x)) } } }
    out.map(((a, b)) => str(a) + "-" + str(b)).join(" ", default: "none")
  }
  [#metadata((
    count: if ok { "ok" } else { repr((marks.len(), entries.len(), nxt.len())) },
    moves: spans(i => marks.at(i) > cases.at(i)),
    early: spans(i => entries.at(i) < marks.at(i)),
    late: spans(i => entries.at(i) > marks.at(i)),
    alone: spans(i => nxt.at(i) > heads.at(i)),
  ))<result>]
}
