// Spike 031, question 1. One page pair for each case: a filler of height x, then a subject with
// one footnote, then other text. x runs in small steps. Records where the marker, the footnote and
// the next block are. The blocks are drawn as pgm.typ draws them (pm-frame, pm-unbreakable).
#let subject = sys.inputs.at("subject")
#let next = sys.inputs.at("next", default: "par")
#let note-lines = int(sys.inputs.at("note", default: "1"))
#let step = float(sys.inputs.at("step", default: "0.5"))
#let reserve = float(sys.inputs.at("reserve", default: "0")) * 1pt
#let cols = int(sys.inputs.at("cols", default: "1"))

#set page(width: 300pt, height: 250pt, margin: 30pt, columns: cols)
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 0.95em, bottom-edge: -0.25em)
#set par(leading: 3pt, spacing: 0pt)
#set block(spacing: 0pt)
#set footnote.entry(gap: 2pt, clearance: 6pt)

#let mark = box(width: 0pt, height: 0pt)[#metadata(none)<mark>]
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
// The mark is at the start of the note, because a long note can go on on the next page.
#let body = [#box(width: 0pt, height: 0pt)[#metadata(none)<entry>]#lines(note-lines)]
#let note = [X#mark#footnote(body)]
#let blk(sticky: false, breakable: true, ..a, body) = block(width: 100%, sticky: sticky, breakable: breakable, ..a, body)
#let grid1(body) = grid(columns: 1fr, grid.cell(breakable: false, body))
#let gap = v(6pt, weak: true)
// The footnote itself, without a visible marker, in a block of no height.
#let carrier(l) = block(breakable: false, height: 0pt, { show footnote: none; [#footnote(body)#l] })

#let subjects = (
  // ordinary text
  "bare-first": l => [A #note #linebreak() #lines(3)],
  "bare-last": l => [#lines(3) #linebreak() A #note],
  "bare-one": l => [A #note],
  "par-first": l => blk[A #note #linebreak() #lines(3)],
  "par-mid": l => blk[#lines(3) #linebreak() A #note #linebreak() #lines(3)],
  "par-last": l => blk[#lines(3) #linebreak() A #note],
  "par-one": l => blk[A #note],
  "single-one": l => blk(breakable: false)[A #note],
  // sticky blocks
  "head": l => blk(sticky: true)[H #note],
  "head-single": l => blk(sticky: true, breakable: false)[H #note],
  "head-reserve": l => { blk(sticky: true, breakable: false, inset: (bottom: reserve))[H #note]; v(-reserve) },
  "head2-reserve": l => {
    blk(sticky: true)[H1]; gap
    blk(sticky: true, breakable: false, inset: (bottom: reserve))[H #note]; v(-reserve)
  },
  "head-next": l => { blk(sticky: true)[H X#mark#footnote(l)] },
  // keep_together
  "keep": l => blk(grid1[#lines(2) #linebreak() A #note #linebreak() #lines(3)]),
  "keep-single": l => blk(breakable: false)[#lines(2) #linebreak() A #note #linebreak() #lines(3)],
  "keep-carrier": l => { blk(sticky: true, grid1[#lines(2) #linebreak() A X#mark#footnote(l) #linebreak() #lines(3)]); carrier(l) },
  "keep-bottom": l => blk(grid1[#lines(2) #linebreak() A X#mark#footnote(l) #linebreak() #lines(3)#place(bottom, carrier(l))]),
  // table rows
  "row": l => blk(table(columns: 2, inset: 5pt, stroke: 0.5pt, ..range(3).map(i => [c]), [#note #linebreak() #lines(2)], ..range(4).map(i => [c]))),
)
#let mark-n = box(width: 0pt, height: 0pt)[#metadata(none)<next>]
#let nexts = (
  "par": l => blk[N#mark-n #linebreak() #lines(4)],
  "one": l => blk[N#mark-n],
  "bare": l => [N#mark-n #linebreak() #lines(4)],
  "keep": l => blk(grid1[N#mark-n #linebreak() #lines(4)]),
  "carry": l => blk[#{ show footnote: none; [#footnote(body)#l] }N#mark-n #linebreak() #lines(4)],
  "carry-bare": l => [#{ show footnote: none; [#footnote(body)#l] }N#mark-n #linebreak() #lines(4)],
)
#let xs = range(0, int(189 / step)).map(i => i * step)
#for (i, x) in xs.enumerate() {
  let l = label("n" + str(i))
  if i > 0 { pagebreak() }
  [#metadata(x)<case>]
  block(height: x * 1pt, width: 100%)
  gap
  (subjects.at(subject))(l)
  gap
  (nexts.at(next))(l)
}
#context {
  // The page, plus 0.5 in its second column.
  let pages(l) = query(l).map(m => { let p = m.location().position(); p.page + if (cols == 2 and p.x > page.width / 2) { 0.5 } else { 0 } })
  let (cases, marks, entries, nxt) = (pages(<case>), pages(<mark>), pages(<entry>), pages(<next>))
  let ok = (marks.len(), entries.len(), nxt.len()).all(n => n == xs.len())
  let list(f) = xs.enumerate().filter(((i, x)) => f(i)).map(((i, x)) => x)
  let spans(l) = { // joins consecutive steps
    let out = ()
    for x in l { if out.len() > 0 and x - out.last().last() < step * 1.5 { out.last().last() = x } else { out.push((x, x)) } }
    out.map(((a, b)) => str(a) + "-" + str(b)).join(" ", default: "none")
  }
  [#metadata((
    count: if ok { "ok" } else { repr((marks.len(), entries.len(), nxt.len())) },
    moves: spans(list(i => marks.at(i) > cases.at(i))),
    early: spans(list(i => entries.at(i) < marks.at(i))),
    late: spans(list(i => entries.at(i) > marks.at(i))),
    alone: spans(list(i => nxt.at(i) > marks.at(i))),
  ))<result>]
}
