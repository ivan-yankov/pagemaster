// Citations and the bibliography: --input case=<name> selects a case and --input style=<name>
// the citation style. The result is what the case puts in <result>, or the printed text.
#let case = sys.inputs.at("case", default: "outline")
#let style = sys.inputs.at("style", default: "iso-690-numeric")
#set page(width: 400pt, height: 300pt, margin: 10pt)
#set text(size: 10pt, font: "Libertinus Serif", top-edge: 10pt, bottom-edge: 0pt)
#set par(leading: 0pt, spacing: 0pt)
#set block(spacing: 0pt)

#let bib = bibliography("refs.bib", title: none, style: style)
#let result(value) = context [#metadata(value())<result>]
#let alfa = cite(label("alfa"))
#let bravo = cite(label("bravo"))
#let charlie = cite(label("a+b/c."))

// The list as the library draws it: carried as metadata, drawn by a show rule, and only
// when the document has citations. guarded draws it also in the first layout pass.
#let carried(guarded) = {
  show <carried>: it => context {
    let first-pass = query(<carried>).len() == 0
    if query(cite).len() > 0 or (guarded and first-pass) { it.value }
  }
  [#metadata(bib)<carried>]
}

#let cases = (
  // Printed as text: alfa is 2 if the copy in the outline does not count.
  "outline": { outline(); bravo; [= One #alfa two]; bib },
  "outline, hidden": { { show cite: none; outline() }; bravo; [= One #alfa two]; bib },
  "adjacent calls, text": { [#cite(label("alfa"));#cite(label("bravo"));(x)]; bib },
  "keys as labels": { charlie; bib; result(() => query(cite).map(it => str(it.key))) },
  // The height of three entries of one line, 10pt each, with a gap of 7pt or 0pt.
  "par spacing": { alfa; bravo; charlie; bib; result(() => measure(width: 380pt, { set par(spacing: 7pt); bib }).height.pt()) },
  "block spacing": { alfa; bravo; charlie; bib; result(() => measure(width: 380pt, { set block(spacing: 7pt); bib }).height.pt()) },
  "both": { alfa; bravo; charlie; bib; result(() => measure(width: 380pt, { set par(spacing: 7pt); set block(spacing: 7pt); bib }).height.pt()) },
  // The number of lists that are drawn, with and without citations.
  "carried, citations": { alfa; carried(false); result(() => query(bibliography).len()) },
  "carried, no citations": { carried(false); result(() => query(bibliography).len()) },
  "guarded, citations": { alfa; carried(true); result(() => query(bibliography).len()) },
  "guarded, no citations": { carried(true); result(() => query(bibliography).len()) },
)
#cases.at(case)
