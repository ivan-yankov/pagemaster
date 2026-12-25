// Spike 027: a header that is higher than its area must grow upwards, because it
// ends at a fixed distance above the text area. The result is the top of the first
// and of the last of its 8 lines of 10pt; the area is 35pt high.
#set text(size: 10pt, top-edge: 10pt, bottom-edge: 0pt)
#set par(leading: 0pt)
#let lines = grid(columns: 1fr, range(8).map(i => [x#metadata(i)<line>]).join(linebreak()))
#set page(margin: 50pt, header-ascent: 30%, header: lines)
text
#context [#metadata(query(<line>).map(l => repr(l.location().position().y)).join(" "))<result>]
