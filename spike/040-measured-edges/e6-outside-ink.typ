// Spike 040: ink check for characters outside the probe. Same harness as
// e1-pairs.typ (measured edges, gap 0), with a paragraph holding the probe
// as A and a paragraph holding the worst overshooting characters of this
// font (found by e5-outside.typ, written by run.sh to
// out/outside-<font>.extra.txt) as B, and the reverse order for the
// bottom edge. Both orders are pages of one document.
//
// --input font=<key> size=<n>pt only=all|0|1
#import "pm-edges.typ": *

#set page(width: content-width + 16mm, height: auto, margin: 8mm)
#set text(font: family, size: size, lang: "en", hyphenate: false)
#show: setup

#let extra = read("out/outside-" + font + ".extra.txt").trim()
#parts("probe>outside", (("paragraph", par(probe)), ("paragraph", par(extra))))
#pagebreak()
#parts("outside>probe", (("paragraph", par(extra)), ("paragraph", par(probe))))
