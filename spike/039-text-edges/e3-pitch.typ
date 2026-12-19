// Spike 039, question "line spacing and line_gap default": baseline-to-
// baseline pitch inside a paragraph for the same par(leading: 0.65em) with
// the default edges and with ascender/descender edges, the font metrics
// behind it, and the leading that gives the same pitch with the new edges.
//
// --input font=serif|noto|mono   (11pt body text)
//
// line_gap definition (owner, follow-up): the clear space between line
// boxes; 0 means the lines touch. With ascender/descender edges the line
// box is ascender..descender, so line_gap is exactly par(leading:). The
// target is the current look: the Libertinus Serif 11pt pitch with default
// edges and leading 0.65em, 14.388pt (backlog 003).
// Native spacing zeroed (INV-STY-6); edges are set per sample here, the
// `edges` input is not used.
#import "pm-edges.typ": *

#set page(width: 100mm, height: auto, margin: 8mm)
#set text(font: family, size: 11pt, lang: "en", hyphenate: false)
#show: setup.with(edges: "default")

// Each word in a box that starts with a mark: a box sits on the baseline
// and its top is the line's top edge, so the y of the marks of one line
// are equal and the difference between lines is the baseline pitch.
#let words(id, s) = s.split(" ").enumerate().map(((i, w)) => box[#mark(id + ":" + str(i))#w]).join(" ")
#let lines(id) = {
  let ps = query(<pm-mark>).filter(m => type(m.value) == str and m.value.starts-with(id + ":")).map(m => m.location().position())
  ps.map(p => calc.round(p.y.pt(), digits: 3)).dedup()
}
#let pitch(id) = { let l = lines(id); (l.at(1) - l.at(0)) * 1pt }
#let gap-pitch(a, b) = (lines(b).first() - lines(a).last()) * 1pt

#let long = "Lorem ipsum dolor sit amet, consectetur adipiscing elit, sed do eiusmod tempor incididunt ut labore et dolore magna aliqua fgjpqy ÉÅ рдуцщ бвйф."
#let E-def = (top-edge: "cap-height", bottom-edge: "baseline")
#let E-new = (top-edge: "ascender", bottom-edge: "descender")
#let lead = 0.65em

// Font metrics at 11pt (edge heights measured on one glyph)
#let mh(top, bot, s: "x") = measure(text(top-edge: top, bottom-edge: bot, s)).height
#let cap() = mh("cap-height", "baseline")
#let asc() = mh("ascender", "baseline")
#let desc() = mh("baseline", "descender")
// Ink of the test text (bounding boxes of the actual glyphs)
#let ink-up(s) = mh("bounds", "baseline", s: s)
#let ink-down(s) = mh("baseline", "bounds", s: s)
// Leading with new edges that keeps the default baseline pitch:
// default pitch = cap + 0 + leading; new pitch = asc + desc + leading'
#let lead-new() = 0.65 * 11pt + cap() - asc() - desc()
// line_gap (= leading with new edges) that gives the target pitch
#let target = 14.388pt
#let lead-target() = target - asc() - desc()

#[ #set text(..E-def); #set par(leading: lead); #par(words("def1", long)) #par(words("def2", long)) ]
#[ #set text(..E-new); #set par(leading: lead); #par(words("new1", long)) #par(words("new2", long)) ]
#context [ #set text(..E-new); #set par(leading: lead-new()); #par(words("eq1", long)) #par(words("eq2", long)) ]
#context [ #set text(..E-new); #set par(leading: lead-target()); #par(words("tg1", long)) ]

#record("metric cap-height (" + family + " 11pt)", cap)
#record("metric ascender", asc)
#record("metric descender", desc)
#record("metric ascender + descender", () => asc() + desc())
#for s in ("fgjpqy", "ÉÅ", "рдуцщ", "бвйф", T) {
  record("ink above baseline '" + s + "'", () => ink-up(s))
  record("ink below baseline '" + s + "'", () => ink-down(s))
}
// > 0: the ink of T stays inside the new edges; < 0: it sticks out
#record("margin ascender - ink above baseline (T)", () => asc() - ink-up(T))
#record("margin descender - ink below baseline (T)", () => desc() - ink-down(T))
#check("ink of T above cap-height (default top edge too low)", () => (ink-up(T) > cap(), true))
#check("ink of T below baseline (default bottom edge too high)", () => (ink-down(T) > 0pt, true))
#record("pitch in paragraph, default edges, leading 0.65em", () => pitch("def1"))
#record("pitch in paragraph, new edges, leading 0.65em", () => pitch("new1"))
#record("pitch paragraph->paragraph gap 0, default edges", () => gap-pitch("def1", "def2"))
#record("pitch paragraph->paragraph gap 0, new edges, leading 0.65em", () => gap-pitch("new1", "new2"))
#record("leading with new edges for the default pitch (pt)", lead-new)
#context [#metadata((name: "leading with new edges for the default pitch (em)", value: calc.round(lead-new() / 11pt, digits: 4)))<pm-value>]
#record("line_gap (new edges) for the target pitch 14.388pt (pt)", lead-target)
#context [#metadata((name: "line_gap (new edges) for the target pitch 14.388pt (em at 11pt)", value: calc.round(lead-target() / 11pt, digits: 4)))<pm-value>]
#record("pitch in paragraph, new edges, leading = that line_gap", () => pitch("tg1"))
#check("new edges, leading = line_gap for target: pitch = 14.388pt", () => (pitch("tg1"), target))
#check("default pitch = cap-height + 0.65em", () => (pitch("def1"), cap() + 0.65 * 11pt))
#check("new pitch = ascender + descender + 0.65em", () => (pitch("new1"), asc() + desc() + 0.65 * 11pt))
#check("new edges with leading' give the default pitch", () => (pitch("eq1"), pitch("def1")))
#check("new edges, gap 0: paragraph->paragraph pitch = ascender + descender", () => (gap-pitch("new1", "new2"), asc() + desc()))
#check("new edges, leading': in-paragraph pitch - gap-0 pitch = leading'", () => (pitch("eq1") - gap-pitch("eq1", "eq2"), lead-new()))
