// Spike 040, the 49-pair zero-gap matrix (same harness as
// spike/039-text-edges/e1-pairs.typ): every ordered pair (A, B) of the
// block kinds, native spacing zeroed (INV-STY-6), exactly one
// v(0pt, weak: true) between A and B, one pair per page. Every block that
// has text holds the whole probe string on one line (checked by parts()).
//
// --input font=<key> size=<n>pt edges=measured|new|default only=all|0|1
#import "pm-edges.typ": *

#set page(width: content-width + 16mm, height: auto, margin: 8mm)
#set text(font: family, size: size, lang: "en", hyphenate: false)
#show: setup

#for (ia, (na, ka)) in kinds.enumerate() {
  for (ib, (nb, kb)) in kinds.enumerate() {
    if ia + ib > 0 { pagebreak() }
    parts(na + ">" + nb, ((na, ka(probe)), (nb, kb(probe))))
  }
}
