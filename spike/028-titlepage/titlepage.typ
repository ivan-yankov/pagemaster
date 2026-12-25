// Spike 028: how to tell whether content fits in the page body, and on which pages
// the markers of a title page are. Every case is a document of its own, chosen with
// --input case=<name>. The page body is 100pt high.
#set page(width: 200pt, height: 200pt, margin: 50pt)
#set block(spacing: 0pt)
#let mark(name) = [#metadata(name)<mark>]
#let line(height) = block(height: height, width: 10pt)
// Like the figure of pgm.typ: as high as the area it is in, whatever that is.
#let figure = layout(area => block(width: 10pt, height: calc.min(area.height, 9999pt)))
#let boxed(body) = block(width: 100%, inset: 10pt, body)
#let cases = (
  "fits": line(60pt),
  "nearly full": line(99.9pt),
  "fits exactly": line(100pt),
  "too high by 1pt": { line(100pt); line(1pt) },
  "four pages": for _ in range(13) { line(30pt) },
  "figure": figure,
  "figure in a box": boxed(figure),
  "text and figure": { line(20pt); figure },
  "too high in one piece": block(breakable: false, for _ in range(5) { line(30pt) }),
)
#let content = cases.at(sys.inputs.case)
before
#pagebreak()
#layout(size => {
  let height(limit, body) = measure(width: size.width, height: limit, body).height
  // measure() returns at most the limit, so the free height below the content is
  // carried out as a width: that of a block of 1fr.
  let free = measure(height: size.height, {
    block(width: size.width, content)
    block(height: 1fr, layout(area => block(width: size.width + area.height)))
  }).width - size.width
  [#metadata((
    "limited " + repr(height(size.height, content)),
    "unlimited " + repr(height(auto, content)),
    "free " + repr(free),
  ).join(", "))<heights>]
  block(width: 100%, { mark("start"); content; mark("end") })
})
#pagebreak()
#mark("after")
#context [#metadata((
  heights: query(<heights>).first().value,
  marks: query(<mark>).map(m => m.value + " " + str(m.location().page())).join(", "),
))<result>]
