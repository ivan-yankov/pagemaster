// Spike 004, S0.6 (part 1): keep_with_next and keep_together.
//
// keep_with_next  -> block(sticky: true)      (Typst 0.15.1 block.sticky)
// keep_together   -> block(breakable: false)  (Typst 0.15.1 block.breakable)
//
// Small pages (300pt x 300pt, margin 20pt, body height 260pt) and fixed-height
// filler blocks put each test element close to the page bottom, so every
// result is a page number read from a mark. Each test starts on a new page.
// Every rule is tested next to a control without the rule, to prove that the
// test situation really forces a break.

#import "probe.typ": *

#set page(width: 300pt, height: 300pt, margin: 20pt)
#set text(font: "Libertinus Serif", size: 10pt, lang: "bg")
#set block(spacing: 10pt)
#set par(spacing: 10pt, justify: true)

#let filler(id, h) = block(height: h, width: 100%, fill: luma(225), breakable: false)[#mark(id)#h filler]
// fp(id): page of the filler of a test; expectations are relative to it.
#let fp(id) = page-of(id)
#let big(id) = block(height: 40pt, width: 100%, fill: luma(200), breakable: false)[#mark(id)next block (40pt, unbreakable)]
#let text-par = [Тестов абзац с няколко реда текст, който трябва да се пренесе на повече от един ред, за да се види къде започва и къде свършва. ]

// ---- Test A: keep_with_next on a one-line paragraph ----------------------
// Control: no rule. The line fits on the page, the next block does not.
#filler("A0-fill", 225pt)
#block[#mark("A0-line")A0: line without keep_with_next]
#big("A0-next")
#check("A0 control: line stays on its page", () => (page-of("A0-line"), fp("A0-fill")))
#check("A0 control: next block moves on", () => (page-of("A0-next"), fp("A0-fill") + 1))
#pagebreak()
// Rule: sticky. The line must move with the next block.
#filler("A1-fill", 225pt)
#block(sticky: true)[#mark("A1-line")A1: line with keep_with_next (sticky)]
#big("A1-next")
#check("A1 sticky: line moves to next page", () => (page-of("A1-line"), fp("A1-fill") + 1))
#check("A1 sticky: same page as next block", () => (page-of("A1-line"), page-of("A1-next")))
#pagebreak()

// ---- Test B: keep_with_next followed by a breakable paragraph ------------
// Is it enough that the next paragraph STARTS on the same page?
#filler("B-fill", 195pt)
#block(sticky: true)[#mark("B-line")B: sticky line before a long paragraph]
#block[#mark("B-par-start")#text-par #text-par #text-par #mark("B-par-end")]
#check("B sticky + breakable next: line stays", () => (page-of("B-line"), fp("B-fill")))
#check("B next paragraph starts on the same page", () => (page-of("B-par-start"), fp("B-fill")))
#check("B next paragraph ends on the next page", () => (page-of("B-par-end"), fp("B-fill") + 1))
#pagebreak()

// ---- Test C: headings are sticky by default; style can switch it off ----
#filler("C1-fill", 225pt)
#heading(level: 1)[#mark("C1-h")C1 heading, default]
#big("C1-next")
#check("C1 heading default sticky: moves on", () => (page-of("C1-h"), page-of("C1-next")))
#check("C1 heading default sticky: moved off the filler page", () => (page-of("C1-h"), fp("C1-fill") + 1))
#pagebreak()
#filler("C2-fill", 225pt)
#[
  #show heading: set block(sticky: false)
  #heading(level: 1)[#mark("C2-h")C2 heading, sticky false]
]
#big("C2-next")
#check("C2 heading sticky:false stays on its page", () => (page-of("C2-h"), fp("C2-fill")))
#check("C2 next block on next page", () => (page-of("C2-next"), fp("C2-fill") + 1))
#pagebreak()

// ---- Test D: keep_together ------------------------------------------------
// Control: breakable paragraph splits over two pages.
#filler("D0-fill", 215pt)
#block[#mark("D0-start")#text-par #text-par #mark("D0-end")]
#check("D0 control: paragraph starts on the filler page", () => (page-of("D0-start"), fp("D0-fill")))
#check("D0 control: paragraph ends on the next page", () => (page-of("D0-end"), fp("D0-fill") + 1))
#pagebreak()
// Rule: breakable false. The whole paragraph moves to the next page.
#filler("D1-fill", 215pt)
#block(breakable: false)[#mark("D1-start")#text-par #text-par #mark("D1-end")]
#check("D1 keep_together: starts on next page", () => (page-of("D1-start"), fp("D1-fill") + 1))
#check("D1 keep_together: ends on the same page", () => (page-of("D1-end"), fp("D1-fill") + 1))
#pagebreak()

// ---- Test E: chain of keep_with_next (heading, sticky line, unbreakable) ---
#filler("E-fill", 185pt)
#heading(level: 2)[#mark("E-h")E heading]
#block(sticky: true)[#mark("E-line")E: sticky caption-like line]
#big("E-next")
#check("E chain: heading with next block", () => (page-of("E-h"), page-of("E-next")))
#check("E chain: sticky line with next block", () => (page-of("E-line"), page-of("E-next")))
#check("E chain: all moved to the next page", () => (page-of("E-h"), fp("E-fill") + 1))
#pagebreak()

// ---- Test F: keep_together and keep_with_next on one block ----------------
#filler("F-fill", 200pt)
#block(sticky: true, breakable: false)[#mark("F-start")#text-par#mark("F-end")]
#big("F-next")
#check("F sticky+unbreakable: start with next", () => (page-of("F-start"), page-of("F-next")))
#check("F sticky+unbreakable: not split", () => (page-of("F-start"), page-of("F-end")))
#check("F sticky+unbreakable: moved off the filler page", () => (page-of("F-start"), fp("F-fill") + 1))
#pagebreak()

// ---- Test G: keep_together on a block taller than the page -----------------
// What does Typst do? (Recorded, no expectation.)
#block(breakable: false, stroke: 0.5pt)[#mark("G-start")#for i in range(12) [#text-par ]#mark("G-end")]
#block[#mark("G-after")after G]
#record("G oversize unbreakable: start page", () => page-of("G-start"))
#record("G oversize unbreakable: end page", () => page-of("G-end"))
#record("G oversize unbreakable: end y (pt, page height 300)", () => calc.round(pos("G-end").y.pt(), digits: 1))
#record("G following block page", () => page-of("G-after"))
