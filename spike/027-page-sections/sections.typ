// Spike 027: where Typst puts metadata at page breaks, and what a header can read
// from it. Every case is a document of its own, chosen with --input case=<name>.
// The result is the page of each marker, and the number of pages.
#set page(width: 200pt, height: 200pt, margin: 50pt)
#let mark(name) = [#metadata(name)<mark>]
#let section(name) = { pagebreak(weak: true); mark(name) }
// The same with a break that is not weak; for a page that is not empty.
#let strong(name) = { pagebreak(); mark(name) }
#let tall = block(height: 75pt, width: 10pt)
#let cases = (
  "section at the start": { section("s"); [a] },
  "two sections": { [a]; section("s"); section("t"); [b] },
  "section, break": { [a]; section("s"); pagebreak(); mark("after"); [b] },
  "strong section, break": { [a]; strong("s"); pagebreak(); mark("after"); [b] },
  "strong section, second marker": { [a]; strong("s"); mark("t"); [b] },
  "strong section at the end": { [a]; strong("s") },
  "section at the start, break": { section("s"); pagebreak(); mark("after"); [b] },
  "break, section": { [a]; pagebreak(); section("s"); [b] },
  "two breaks, section": { [a]; pagebreak(); pagebreak(); section("s"); [b] },
  "break at the end": { [a]; pagebreak() },
  "section at the end": { [a]; section("s") },
  "break at the start": { pagebreak(); mark("after"); [b] },
  // Without keep_with_next, a heading that ends the page: a marker after it is on
  // the next page, with the next block.
  "heading at the end of a page": { tall; [= x \ ]; mark("after"); block(height: 20pt)[b] },
)
#set block(spacing: 0pt)
#show heading: it => block(sticky: false, it.body.children.filter(c => c.func() == text).map(c => block(height: 20pt, c)).join())
#show heading: set block(spacing: 0pt)
#cases.at(sys.inputs.case)
#context [#metadata((
  marks: query(<mark>).map(m => m.value + " " + str(m.location().page())).join(", "),
  headings: query(heading).map(h => h.location().page()),
  pages: counter(page).final().first(),
))<result>]
