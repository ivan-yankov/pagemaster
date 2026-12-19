// Spike 039, question "zero-gap block pairs": every ordered pair (A, B) of
// the block kinds, with native spacing zeroed (INV-STY-6) and exactly one
// v(0pt, weak: true) between A and B. One pair per page.
//
// --input edges=default|new  font=serif|noto|mono  strokes=centred|inside
//         codepad=0pt|2pt|3pt  only=all|0|1
#import "pm-edges.typ": *

#set page(width: 100mm, height: auto, margin: 8mm)
#set text(font: family, size: 11pt, lang: "en", hyphenate: false)
#show: setup

#for (ia, (na, ka)) in kinds.enumerate() {
  for (ib, (nb, kb)) in kinds.enumerate() {
    if ia + ib > 0 { pagebreak() }
    parts(na + ">" + nb, ((na, ka(T)), (nb, kb(T))))
  }
}
