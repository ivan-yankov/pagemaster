// Spike 039: measurement pages for O1 to O5 (and X1, X2), one per page.
// Case definitions and sources: ocases-def.typ.
//
// --input edges=default|new  only=all|0|1|2
// Native spacing zeroed as in doc 04 INV-STY-6 (setup). Spike 002 used
// native spacing, which does not matter for O5 (an overlap inside one
// block).
#import "pm-edges.typ": *
#import "ocases-def.typ": *

#set text(font: "Libertinus Serif", size: 11pt, lang: "en")
#show: setup

#for (n, id) in o-ids.enumerate() {
  let W = o-width.at(id, default: 80mm)
  page(width: W + 20mm, height: auto, margin: 10mm, ocase(id))
}
