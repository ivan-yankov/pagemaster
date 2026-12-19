// Item 1 + 5: heading formats, outline numbers, heading references.
// --input variant=hier : levels "{h1}." "{h1}.{h2}." "{h1}.{h2}.{h3}."
// --input variant=roman: levels "{h1:roman}." "{h2}."  (flat roman, doc 05)
// --input variant=roman-n: levels "{h1:roman}." "{n}." (last pattern repeats)
#import "pm-num.typ": *
#set page(width: 12cm, height: auto, margin: 1cm)
#set text(lang: "en", hyphenate: false)

#let variant = sys.inputs.at("variant", default: "hier")
#let levels = if variant == "hier" {(
  ((t: "h1", s: "1"), "."),
  ((t: "h1", s: "1"), ".", (t: "h2", s: "1"), "."),
  ((t: "h1", s: "1"), ".", (t: "h2", s: "1"), ".", (t: "h3", s: "1"), "."),
)} else if variant == "roman" {(
  ((t: "h1", s: "I"), "."),
  ((t: "h2", s: "1"), "."),
)} else {(
  ((t: "h1", s: "I"), "."),
  ((t: "n", s: "1"), "."),
)}
#let appx = ((t: "n", s: "1"),)

#set heading(numbering: pm-heading-numbering(levels, appx), supplement: [Section])
// Number + gap + title (doc 05 gap = 0.5em); stand-in for the pgm show rule.
#show heading: it => block(context {
  if it.numbering != none { counter(heading).display(it.numbering); h(0.5em) }
  it.body
})

#outline(title: [Contents])

= Alpha <h-a>
== Alpha one <h-a1>
=== Alpha one one <h-a11>
=== Alpha one two <h-a12>
== Alpha two <h-a2>
= Beta <h-b>
== Beta one <h-b1>
=== Beta one one <h-b11>

REFS: a=@h-a a1=@h-a1 a11=@h-a11 a12=@h-a12 a2=@h-a2 b=@h-b b1=@h-b1 b11=@h-b11

// Bare number without supplement (refs.heading "{number}" variant).
BARE: #ref(<h-b11>, supplement: none) / #ref(<h-b11>, supplement: [])
