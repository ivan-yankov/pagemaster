// Spike 040: line height with and without tall glyphs, measured with
// measure(), and the line pitch that the line_gap default is based on.
//
// --input font=<key> size=<n>pt
// Checks (query <pm-check>), measured edges:
//   1 line:  par(plain) and par(probe) have the same height
//   2 lines: par(plain \ plain) and par(probe \ probe) have the same height
//   frame:   the 1-line height is (top + bottom) * size
// Values (query <pm-value>): pitch (baseline to baseline = height of 2
// lines - height of 1 line, leading 0) for measured edges, for the doc 04
// edges today (ascender/descender) and for the old Typst default look
// (cap-height/baseline, leading 0.65em), and the line_gap that gives the
// measured edges the same pitch.
#import "pm-edges.typ": *

#set text(font: family, size: size, lang: "en", hyphenate: false)

// no glyph above the x-height or below the baseline (plus "o" overshoot)
#let plain = "acemnorsuvwxz"

#let h(c, top, bot, leading) = measure(
  { set text(top-edge: top, bottom-edge: bot); set par(leading: leading); par(c) },
  width: 44 * size).height
#let pitch(top, bot, leading) = h([#plain \ #plain], top, bot, leading) - h(plain, top, bot, leading)

#let tag = family + " " + str(size.pt()) + "pt"
#check(tag + ": 1 line, plain = probe", () => {
  let e = measure-edges(family)
  (h(plain, e.top * 1em, -e.bottom * 1em, 0pt), h(probe, e.top * 1em, -e.bottom * 1em, 0pt))
})
#check(tag + ": 2 lines, plain = probe", () => {
  let e = measure-edges(family)
  (h([#plain \ #plain], e.top * 1em, -e.bottom * 1em, 0pt), h([#probe \ #probe], e.top * 1em, -e.bottom * 1em, 0pt))
})
#check(tag + ": 1 line = (top + bottom) * size", () => {
  let e = measure-edges(family)
  (h(probe, e.top * 1em, -e.bottom * 1em, 0pt), (e.top + e.bottom) * size)
})
// contrast (no check): with the doc 04 edges the heights are equal too
// (font metrics are constant), with "bounds" they are not.
#record(tag + ": bounds edges, 1 line plain / probe", () => (
  calc.round(h(plain, "bounds", "bounds", 0pt).pt(), digits: 3),
  calc.round(h(probe, "bounds", "bounds", 0pt).pt(), digits: 3)))
#record(tag + ": pitch measured edges, leading 0", () => {
  let e = measure-edges(family)
  pitch(e.top * 1em, -e.bottom * 1em, 0pt)
})
#record(tag + ": pitch ascender/descender, leading 0 (doc 04 today)", () => pitch("ascender", "descender", 0pt))
#record(tag + ": pitch default edges, leading 0.65em (old look)", () => pitch("cap-height", "baseline", 0.65em))
#context {
  let e = measure-edges(family)
  let pm = pitch(e.top * 1em, -e.bottom * 1em, 0pt)
  let pn = pitch("ascender", "descender", 0pt)
  let po = pitch("cap-height", "baseline", 0.65em)
  [#metadata((name: tag + ": line_gap for the doc 04 pitch (em)", value: calc.round((pn - pm) / size, digits: 4)))<pm-value>]
  [#metadata((name: tag + ": line_gap for the old pitch (em)", value: calc.round((po - pm) / size, digits: 4)))<pm-value>]
  [#metadata((name: "data", value: (family: family, size: size.pt(), top: e.top, bottom: e.bottom,
    pitch-measured: pm.pt(), pitch-doc04: pn.pt(), pitch-old: po.pt())))<pm-data>]
}
// the line_gap proposal itself: leading = line_gap, pitch grows by it
#check(tag + ": pitch with leading 0.1em = pitch + 0.1em", () => {
  let e = measure-edges(family)
  (pitch(e.top * 1em, -e.bottom * 1em, 0.1em), pitch(e.top * 1em, -e.bottom * 1em, 0pt) + 0.1 * size)
})
