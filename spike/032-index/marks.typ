// Marks of index terms: --input case=<name> selects a case. The result is the number and
// the page of every mark that a query finds, or a comparison of widths.
#let case = sys.inputs.at("case", default: "outline")
#let idx(number) = [#metadata(number)<term>]
#let hide-copies = "hidden" in case
#set page(width: 200pt, height: 100pt, margin: 10pt)
#set text(size: 10pt, font: "Libertinus Serif", top-edge: 10pt, bottom-edge: 0pt, costs: (widow: 0%, orphan: 0%))
#set par(leading: 0pt, spacing: 0pt)
#set block(spacing: 0pt)
#show <term>: it => [#metadata(it.value)<idx>]

#let marks = context [#metadata(query(<idx>).map(it => str(it.value) + " " + str(it.location().page())))<result>]
// The widths of two contents, in which the show rule applies too.
#let same-width(a, b) = context [#metadata((
  repr(calc.round(measure(a).width.pt(), digits: 3)), repr(calc.round(measure(b).width.pt(), digits: 3)),
))<result>]

#let toc = {
  show <term>: it => if hide-copies { none } else { it }
  outline()
}
// The last line of page 1 has no room for the next word.
#let page-end(body) = block(height: 70pt) + par(box(width: 178pt, height: 10pt) + " " + body)

#let cases = (
  "outline": { toc; pagebreak(); [= One#idx(1)]; marks },
  "outline, hidden": { toc; pagebreak(); [= One#idx(1)]; marks },
  "table header on every page": {
    table(columns: 1, table.header([a#idx(1)]), ..range(18).map(i => [cell]), [b#idx(2)])
    marks
  },
  "mark before the term": { page-end[#idx(1);term]; marks },
  "mark after the term": { page-end[term#idx(1);]; marks },
  "mark after the term, which ends page 1": { block(height: 70pt); par[#box(width: 160pt)term#idx(1); next]; marks },
  "mark after the space after the term": { block(height: 70pt); par[#box(width: 160pt)term #idx(1);next]; marks },
  "smart quotes around a term": same-width(["a" b], ["a#idx(1);" b]),
  "smart quotes before a term": same-width(["a" b], ["#idx(1);a" b]),
  "apostrophe after a term": same-width([a's], [a#idx(1);'s]),
  "space before and after a mark": same-width([a b], [a #idx(1); b]),
  "space after a mark": same-width([a b], [a#idx(1); b]),
)
#cases.at(case)
