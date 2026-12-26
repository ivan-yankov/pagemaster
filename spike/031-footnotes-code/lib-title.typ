// Spike 031, question 2 with the real library: a title page of A4 with a note, then text. The
// number of lines of the text (n) and of the note (k) run over all combinations.
#import sys.inputs.at("lib"): *
#let m(l) = box(width: 0pt, height: 0pt)[#metadata(none)#l]
#let lines(n) = range(n).map(i => [l#i]).join(linebreak())
#let valign = sys.inputs.at("valign")
#let notes = int(sys.inputs.at("notes", default: "1"))
#let wrapped = sys.inputs.at("wrapped", default: "no") == "yes" // a note of k * 7 words instead of k lines
#show: pm-setup
#let cases = ()
#for n in range(1, 47, step: 5) { for k in range(1, 58, step: 3) { cases.push((n, k)) } }
#for (i, (n, k)) in cases.enumerate() {
  [#metadata(none)<case>]
  pm-titlepage[
    #pm-p("body")[Title#m(<first>)]
    #v(6pt, weak: true)
    #pm-p("body")[#lines(n)]
    #v(6pt, weak: true)
    #pm-p("body")[M#m(<mark>)#range(notes).map(j => pm-note(i * notes + j, [#m(<entry>)#(if wrapped { lorem(k * 7) } else { lines(k) })#m(<entry-end>)])).join()]
    #v(6pt, weak: true)
    #pm-p("body")[last#m(<last>)]
  ]
  pagebreak()
  pm-p("body")[N#m(<next>)]
  pagebreak(weak: true)
}
#context {
  let at(l) = query(l).map(m => m.location().position())
  let all = (<case>, <first>, <mark>, <last>, <next>, <entry>, <entry-end>).map(at)
  let (cs, fs, ms, ls, ns, es, ends) = all
  let want = (1, 1, 1, 1, 1, notes, notes).map(c => c * cases.len())
  if all.map(l => l.len()) != want { [#metadata((marks: repr(all.map(l => l.len())), want: repr(want)))<result>] } else {
    let (blank, overlap, split, one-page, tops, bottoms) = ((), (), (), 0, (), ())
    for (i, (n, k)) in cases.enumerate() {
      let id = "text " + str(n) + " note " + str(k)
      let (e, end, l) = (es.at(i * notes), ends.at(i * notes + notes - 1), ls.at(i))
      let p = cs.at(i).page
      if ns.at(i).page > calc.max(l.page, end.page) + 1 { blank.push(id) }
      if e.page == l.page and e.y < l.y + 8pt { overlap.push(id) }
      if ls.at(i).y > 841.9pt - 70.8pt { overlap.push(id) }
      if e.page != ms.at(i).page { split.push(id) }
      if l.page == p and end.page == p { one-page += 1; tops.push(fs.at(i).y - 70.87pt); bottoms.push(e.y - l.y) }
    }
    let short(l) = if l.len() == 0 { "none" } else { str(l.len()) + " cases, " + l.first() + " to " + l.last() }
    let r(l) = str(calc.round(calc.min(..l).pt(), digits: 1)) + " to " + str(calc.round(calc.max(..l).pt(), digits: 1)) + "pt"
    let diff = tops.zip(bottoms).map(((a, b)) => a - b)
    [#metadata((
      cases: str(cases.len()), on-one-page: str(one-page), blank-page: short(blank), overlap: short(overlap),
      note-not-with-marker: short(split), top-to-title: r(tops), last-line-to-note: r(bottoms), difference: r(diff),
    ))<result>]
  }
}
