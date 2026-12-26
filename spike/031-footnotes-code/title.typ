// Spike 031, question 2. A title page with a note, then the next page. The number of text lines and
// of note lines runs over all combinations; "way" is how the box is drawn.
#let way = sys.inputs.at("way")
#let valign = (top: top, center: horizon, bottom: bottom).at(sys.inputs.at("valign", default: "bottom"))
#let notes = int(sys.inputs.at("notes", default: "1"))
#set page(width: 300pt, height: 250pt, margin: 30pt)
#set text(font: "Libertinus Serif", size: 10pt, top-edge: 0.95em, bottom-edge: -0.25em)
#set par(leading: 3pt, spacing: 0pt)
#set block(spacing: 0pt)
#set footnote.entry(gap: 2pt, clearance: 6pt)
#let entry(body) = [#super[1]#body]
#show footnote.entry: it => { box(width: 0pt, height: 0pt)[#metadata(none)<entry>]; entry(it.note.body + box(width: 0pt, height: 0pt)[#metadata(none)<entry-end>]) }
#let m(l) = [#metadata(none)#l]
#let line-m(l) = box(width: 0pt, height: 0pt, m(l))
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
#let text-of(n, k) = [#line-m(<first>)#lines(n) #linebreak() T#line-m(<mark>)#range(notes).map(i => footnote(lines(k))).join() #linebreak() last#line-m(<last>)]
#let a = (width: 100%, stroke: 0.5pt)
// The height of the notes with their separator, as Typst places them.
#let notes-height(k) = 6pt + measure(line(length: 30%, stroke: 0.5pt)).height + notes * (2pt + measure(width: 240pt, entry(lines(k))).height)
#let ways = (
  "measured": (body, k) => context {
    let need = measure(width: 240pt, block(..a, body)).height + notes-height(k)
    if need <= 190pt { block(height: 1fr, ..a, std.align(valign, body)) } else { block(..a, body) }
  },
  "measured in layout": (body, k) => layout(area => {
    let need = measure(width: area.width, block(..a, body)).height + notes-height(k)
    if need <= 190pt { block(height: 1fr, ..a, std.align(valign, body)) } else { block(..a, body) }
  }),
  "measured bare": (body, k) => context {
    let need = measure(width: 240pt, block(..a, body)).height + notes-height(k)
    if need <= 190pt { block(height: 1fr, ..a, std.align(valign, body)) } else { body }
  },
  "full": (body, k) => block(height: 100%, ..a, std.align(valign, body)),
  "1fr": (body, k) => block(height: 1fr, ..a, std.align(valign, body)),
  "fr-spacing": (body, k) => {
    if valign != top { v(1fr) }
    block(..a, body)
    if valign != bottom { v(1fr) }
  },
  "fr-box": (body, k) => {
    if valign != top { block(height: 1fr, ..a) }
    block(..a, breakable: true, body)
    if valign != bottom { block(height: 1fr, ..a) }
  },
  "fr-bare": (body, k) => {
    if valign != top { v(1fr) }
    body
    if valign != bottom { v(1fr) }
  },
)
#let only = sys.inputs.at("only", default: "")
#let cases = ()
#for n in range(0, 15) { for k in range(1, 15) { cases.push((n, k)) } }
#if only != "" { cases = (only.split("-").map(int),) }
#for (n, k) in cases {
  m(<case>)
  (ways.at(way))(text-of(n, k), k)
  pagebreak()
  [N#m(<next>)]
  pagebreak(weak: true)
}
#if only == "" [#context {
  let at(l) = query(l).map(m => m.location().position())
  let (cs, fs, ms, ls, ns, es, ends) = (at(<case>), at(<first>), at(<mark>), at(<last>), at(<next>), at(<entry>), at(<entry-end>))
  let counts = (cs, fs, ms, ls, ns).map(l => l.len())
  if counts.dedup().len() > 1 { [#metadata((lost-lines: str(cases.len() - ms.len())))<result>] } else {
  let blank = (); let split = (); let gone = (); let overlap = (); let shifted = ()
  for (i, c) in cases.enumerate() {
    let (p, q) = (cs.at(i).page, ns.at(i).page)
    let entries = es.filter(e => e.page >= p and e.page < q)
    let last-used = calc.max(ls.at(i).page, ..ends.filter(e => e.page >= p and e.page < q).map(e => e.page))
    let id = str(c.first() + 2) + "/" + str(c.last())
    if q > last-used + 1 { blank.push(id) }
    let (last, note) = (ls.at(i), entries.find(e => e.page == ls.at(i).page))
    if last.y > 220pt or (note != none and note.y < last.y + 2.5pt) { overlap.push(id) }
    // Where the text stands: its free space above and below, down to the notes.
    if last.page == p and note != none and note.page == p {
      let above = fs.at(i).y - 9.5pt - 30pt
      let below = note.y - 0.95em.to-absolute() * 0.85 - 8pt - (last.y + 2.5pt)
      let ok = if valign == top { above < 0.6pt } else if valign == bottom { calc.abs(below) < 1.5pt } else { calc.abs(above - below) < 1.5pt }
      if not ok { shifted.push(id) }
    }
    if fs.at(i).page > p { gone.push(id) }
    if entries.len() == 0 or entries.first().page != ms.at(i).page { split.push(id) }
  }
  let short(l) = if l.len() == 0 { "none" } else { str(l.len()) + " cases, first " + l.first() }
  [#metadata((cases: str(cases.len()), blank-page: short(blank), text-in-notes: short(overlap), valign-wrong: short(shifted), text-not-on-first-page: short(gone), note-not-with-marker: short(split)))<result>]
  }
}]
