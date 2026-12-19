// Spike 040: the one contact sheet. Compiled by run.sh in a temporary
// root that holds this file, intrusion.json, edges.json and the crops made
// by analyse.py (composite of both renders of a pair, red line = the block
// boundary, 600 ppi).
#let d = json("intrusion.json")
#let ed = json("edges.json")
#let lim = d.limit
#let val(key, name) = ed.find(e => e.key == key).values.find(v => v.name == name).value

#set page(width: 330mm, height: auto, margin: 8mm)
#set text(font: "Libertinus Serif", size: 9pt)

= Spike 040: constant measured text edges per font (49 ordered block pairs at gap 0)
Probe: #raw(val("libertinus", "probe")). Edges per font: `top-edge: <top>em, bottom-edge: -<bottom>em`, measured at 100pt with `"bounds"`.
Cell = max intrusion over the 49 pairs (pt; > #lim pt = OVERLAP) and the number of overlapping pairs.
Borders inside the frame, code padding 2pt, code blocks with their own (DejaVu Sans Mono) edges.

#let cell(v) = if v == none { [-] } else {
  let bad = v.max > lim
  box(fill: if bad { rgb("#f6c4c4") } else { rgb("#cdeccd") }, inset: 2pt,
    [#v.max pt #if bad [*OVERLAP* (#v.overlaps)] else [ok]])
}
#table(
  columns: (auto, auto, auto, auto, auto, auto, auto, auto),
  stroke: 0.4pt + gray, inset: 3pt,
  table.header([*font*], [*top / bottom (em)*], ..d.sizes.map(s => [*#int(s)pt measured*]),
    [*11pt ascender/descender (doc 04 today)*], [*11pt worst chars outside probe*]),
  ..d.table.keys().map(k => {
    let t = d.table.at(k)
    (d.families.at(k),
     [#calc.round(val(k, "top-edge (em)"), digits: 4) / #calc.round(val(k, "bottom-edge (em, depth below baseline)"), digits: 4)],
     ..d.sizes.map(s => cell(t.at(str(int(s)) + "-measured", default: none))),
     cell(t.at("11-new", default: none)),
     cell(t.at("outside-ink", default: none)))
  }).flatten()
)

== Worst pair per font with measured edges (over 9, 11, 14, 24pt)
#grid(columns: (1fr, 1fr), gutter: 6pt,
  ..d.examples.map(e => block(stroke: 0.4pt + gray, inset: 3pt, width: 100%)[
    *#d.families.at(e.key), #int(e.size)pt*, pair #e.pair: max intrusion #e.max pt (#e.side), #if e.max > lim [*OVERLAP*] else [no overlap] \
    #image(e.file, width: 100%)
  ])
)

== For contrast: the worst pair with the doc 04 edges today (ascender/descender), and characters outside the probe (11pt, measured edges, e6, worst two fonts)
#let outs = d.table.keys().filter(k => "outside-ink" in d.table.at(k)).sorted(key: k => -d.table.at(k).at("outside-ink").max).slice(0, 2)
#let r = d.reference
#grid(columns: (1fr, 1fr, 1fr), gutter: 6pt,
  block(stroke: 0.4pt + gray, inset: 3pt, width: 100%)[
    *#d.families.at(r.key), #int(r.size)pt, ascender/descender*, #r.pair: max intrusion #r.max pt (#r.side), #if r.max > lim [*OVERLAP*] else [no overlap] \
    #image(r.file, width: 100%)
  ],
  ..outs.map(k => {
    let o = d.table.at(k).at("outside-ink")
    block(stroke: 0.4pt + gray, inset: 3pt, width: 100%)[
      *#d.families.at(k), 11pt*, #o.pair: max intrusion #o.max pt (#o.side), #if o.max > lim [*OVERLAP*] else [no overlap] \
      #image("crop-outside-" + k + ".png", width: 100%)
    ]
  })
)
