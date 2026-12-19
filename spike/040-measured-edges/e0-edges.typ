// Spike 040, method steps 1 to 3: the probe string and the measured edges
// of one font, plus the checks that the constant edges do what they should.
//
// --input font=<key>
// Values (query <pm-value>): probe, top/bottom in em, Typst ascender and
// descender in em (for comparison), the code font edges.
// Checks (query <pm-check>):
//   sign      top-edge 1em, bottom-edge -0.2em gives a 1.2em frame, so a
//             bottom edge below the baseline is a negative length
//   frame     at 100pt, the probe set with the constant edges has exactly
//             the height of its bounds (top + bottom)
//   scale     at 9pt the same frame is (top + bottom) * 9pt (em scales)
#import "pm-edges.typ": *

#set text(font: family, lang: "en", hyphenate: false)

#record("family", () => family)
#record("probe", () => probe)
#record("probe-codepoints", () => probe.codepoints().filter(c => c != " ").map(c => "U+" + upper(str(c.to-unicode(), base: 16))).join(" "))
#context {
  let e = measure-edges(family)
  let c = measure-edges(code-family)
  let m(t, b, s, sz) = measure(text(size: sz, top-edge: t, bottom-edge: b, s)).height
  [#metadata((name: "top-edge (em)", value: calc.round(e.top, digits: 5)))<pm-value>]
  [#metadata((name: "bottom-edge (em, depth below baseline)", value: calc.round(e.bottom, digits: 5)))<pm-value>]
  [#metadata((name: "set text", value: "top-edge: " + str(calc.round(e.top, digits: 5)) + "em, bottom-edge: -" + str(calc.round(e.bottom, digits: 5)) + "em"))<pm-value>]
  [#metadata((name: "typst ascender (em)", value: calc.round(m("ascender", "baseline", "x", 100pt) / 100pt, digits: 5)))<pm-value>]
  [#metadata((name: "typst descender (em)", value: calc.round(m("baseline", "descender", "x", 100pt) / 100pt, digits: 5)))<pm-value>]
  [#metadata((name: "measured top - ascender (em)", value: calc.round(e.top - m("ascender", "baseline", "x", 100pt) / 100pt, digits: 5)))<pm-value>]
  [#metadata((name: "measured bottom - descender (em)", value: calc.round(e.bottom - m("baseline", "descender", "x", 100pt) / 100pt, digits: 5)))<pm-value>]
  [#metadata((name: "code font (" + code-family + ") top/bottom (em)", value: (calc.round(c.top, digits: 5), calc.round(c.bottom, digits: 5))))<pm-value>]
  // per character of the probe: which one sets the top and the bottom
  let per = probe.clusters().filter(c => c != " ").map(ch => (ch, m("bounds", "baseline", ch, 100pt) / 100pt, m("baseline", "bounds", ch, 100pt) / 100pt))
  let tmax = per.sorted(key: x => -x.at(1)).first()
  let bmax = per.sorted(key: x => -x.at(2)).first()
  [#metadata((name: "probe char setting the top", value: tmax.at(0) + " " + str(calc.round(tmax.at(1), digits: 5))))<pm-value>]
  [#metadata((name: "probe char setting the bottom", value: bmax.at(0) + " " + str(calc.round(bmax.at(2), digits: 5))))<pm-value>]
  // the same characters in the embedded Libertinus Serif (the fallback
  // font for glyphs the font under test lacks)
  [#metadata((name: "probe chars setting top/bottom, in Libertinus Serif (top, bottom em)", value: (
    tmax.at(0) + " " + str(calc.round(measure(text(font: "Libertinus Serif", size: 100pt, top-edge: "bounds", bottom-edge: "baseline", tmax.at(0))).height / 100pt, digits: 5)),
    bmax.at(0) + " " + str(calc.round(measure(text(font: "Libertinus Serif", size: 100pt, top-edge: "baseline", bottom-edge: "bounds", bmax.at(0))).height / 100pt, digits: 5)))))<pm-value>]
  let cper = probe.clusters().filter(c => c != " ").map(ch => (ch, measure(text(font: code-family, size: 100pt, top-edge: "bounds", bottom-edge: "baseline", ch)).height / 100pt))
  let ctop = cper.sorted(key: x => -x.at(1)).first()
  [#metadata((name: "code font char setting the top", value: ctop.at(0) + " " + str(calc.round(ctop.at(1), digits: 5))))<pm-value>]
}
#check("sign", () => (measure(text(size: 100pt, top-edge: 1em, bottom-edge: -0.2em, "x")).height, 120pt))
#check("frame at 100pt = bounds of probe", () => {
  let e = measure-edges(family)
  (measure(text(size: 100pt, top-edge: e.top * 1em, bottom-edge: -e.bottom * 1em, probe)).height,
   measure(text(size: 100pt, top-edge: "bounds", bottom-edge: "bounds", probe)).height)
})
#check("frame at 9pt = (top + bottom) * 9pt", () => {
  let e = measure-edges(family)
  (measure(text(size: 9pt, top-edge: e.top * 1em, bottom-edge: -e.bottom * 1em, "x")).height,
   (e.top + e.bottom) * 9pt)
})
