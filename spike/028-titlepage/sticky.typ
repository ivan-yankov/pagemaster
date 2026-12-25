// Spike 028: whether a block keeps with the next one when it is moved to the right
// by pad, or by its own inset and outset. The page body is 100pt high; the first block
// leaves 30pt, enough for the block of 20pt but not for the one after it. The result is
// the page of the block of 20pt: 2 when it is kept with the next one.
#set page(width: 200pt, height: 200pt, margin: 50pt)
#set block(spacing: 0pt)
#let kept(..args) = block(sticky: true, height: 20pt, width: 100%, ..args)[#metadata(none)<kept>]
#let cases = (
  "plain": kept(),
  "in pad": pad(left: 10pt, kept()),
  "inset and outset": kept(inset: (left: 10pt), outset: (left: -10pt)),
)
#for (i, case) in cases.values().enumerate() {
  if i > 0 { pagebreak() }
  [#metadata(none)<start>]
  block(height: 70pt)
  case
  block(height: 20pt, breakable: false)[next]
}
#context [#metadata(cases.keys().zip(query(<start>), query(<kept>)).map(((name, start, it)) =>
  name + ": page " + str(it.location().page() - start.location().page() + 1)
).join(", "))<result>]
