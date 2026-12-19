// Spike 003, S0.4: list layout with measured marker width, hanging indent
// and scope offsets; the normative example of requirements.en.md section 4.
//
// --input font=serif   Libertinus Serif (proportional, embedded in Typst)
// --input font=mono    DejaVu Sans Mono (monospace, embedded in Typst)
//
// Config used (all absolute lengths, as Go would emit them):
//   indent_step 13.2pt, gap 5pt, marker_min_width 15pt, tab_size 16.5pt
#import "pm-probe.typ": *
#import "pm-layout.typ": *

#let font = sys.inputs.at("font", default: "serif")
#let family = if font == "mono" { "DejaVu Sans Mono" } else { "Libertinus Serif" }
#let M = 12mm
#set page(width: 105mm, height: 148mm, margin: M)
#set text(font: family, size: 11pt, lang: "en", hyphenate: false)
#set par(justify: true, spacing: 0pt)
#set block(spacing: 0pt)

#let cfg = (step: 13.2pt, gap: 5pt, minw: 15pt, tab: 16.5pt)
#set heading(numbering: "1.")
#show heading: pm-heading-show.with(step: cfg.step, gap: cfg.gap, min-width: cfg.minw, sizes: (11pt, 11pt, 11pt))

#let item = pm-item.with(step: cfg.step, gap: cfg.gap, min-width: cfg.minw)
#let sp = v(6pt, weak: true)   // a summed gap, as Go would emit it
// (without any v, two text blocks are only cap-height-to-baseline apart and
// glyphs overlap, see S0.3 par-none)
// expected marker column width of a level, computed from measured markers
#let col(markers) = pm-marker-col(markers, cfg.gap, cfg.minw).col

// =========================================================================
// Part A: the normative example (requirements.en.md section 4), headings
// =========================================================================
//   1. First point
//   	Text under first point; may start with a tab (tab optional).
//   Text continues here.
//     1.1. First sub-point
//     Text under the first sub-point.
//   2. Second point
//   Text under second point.
#let t-first = "Text under first point; may start with a tab (tab optional). Text continues here and wraps to the next line, which starts at the left edge of the scope."
#let t-sub = "Text under the first sub-point, long enough to wrap so that every continuation line can be checked against the scope offset."
#let t-second = "Text under second point, again long enough to wrap onto a second line of the page."

#heading(level: 1, words("A-h1", "First point"))
#sp
#pm-body(base: 0pt, tab: cfg.tab, words("A-b1", t-first))
#sp
#heading(level: 2, words("A-h11", "First sub-point"))
#sp
#pm-body(base: cfg.step, words("A-b11", t-sub))
#sp
#heading(level: 1, words("A-h2", "Second point"))
#sp
#pm-body(base: 0pt, words("A-b2", t-second))

#check("S0.4/A: h1 '1.' marker_x = 0 (level 1 not indented)", () => (pos("h:1./m").x, M))
#check("S0.4/A: h2 '1.1.' marker_x = indent_step", () => (pos("h:1.1./m").x, M + cfg.step))
#check("S0.4/A: h1 '2.' marker_x = 0", () => (pos("h:2./m").x, M))
#check-lines("S0.4/A: body under 1. (tab): first line +tab_size, continuation at base 0", "A-b1", M + cfg.tab, M, min-lines: 2)
#check-lines("S0.4/A: body under 1.1. at base = (2-1)*indent_step, no tab", "A-b11", M + cfg.step, M + cfg.step, min-lines: 2)
#check-lines("S0.4/A: body under 2. at base 0", "A-b2", M, M, min-lines: 2)

// =========================================================================
// Part B: the same example as a list (items, with paragraphs under them)
// =========================================================================
#pagebreak()
#let L1 = ("1.", "2.")
#let L2 = ("1.1.",)
#item("B-1", level: 1, markers: L1, marker: "1.", words("B-1", "First point"))
#sp
#pm-body(base: 0pt, tab: cfg.tab, words("B-b1", t-first))
#sp
#item("B-11", level: 2, markers: L2, marker: "1.1.", words("B-11", "First sub-point"))
#sp
#pm-body(base: cfg.step, words("B-b11", t-sub))
#sp
#item("B-2", level: 1, markers: L1, marker: "2.", words("B-2", "Second point"))
#sp
#pm-body(base: 0pt, words("B-b2", t-second))

#check("S0.4/B: item '1.' marker_x = 0", () => (pos("B-1/m").x, M))
#check("S0.4/B: item '1.1.' marker_x = indent_step", () => (pos("B-11/m").x, M + cfg.step))
#check-lines("S0.4/B: text of '1.' at col(level 1)", "B-1", () => M + col(L1), () => M + col(L1))
#check-lines("S0.4/B: text of '1.1.' at indent_step + col(level 2)", "B-11", () => M + cfg.step + col(L2), () => M + cfg.step + col(L2))
#check-lines("S0.4/B: body under 1. (tab)", "B-b1", M + cfg.tab, M, min-lines: 2)
#check-lines("S0.4/B: body under 1.1.", "B-b11", M + cfg.step, M + cfg.step, min-lines: 2)
#check-lines("S0.4/B: body under 2.", "B-b2", M, M, min-lines: 2)

// =========================================================================
// Part C: lists in a heading scope, widths, hanging indent, INV-NUM-8
// =========================================================================
#pagebreak()
#heading(level: 2, words("C-h", "Lists in a scope"))
// scope: heading level 2 -> base = (2-1) * indent_step
#let base = cfg.step
#let E1 = range(1, 11).map(i => str(i) + ".")
#let E2 = ("a)", "b)")
#let long1 = "A long first item whose text runs over several lines so that the hanging indent of every continuation line is visible and measurable."
#let long2 = "A long nested item, also running over more than one line, to check the hanging indent at level two."
#let long10 = "The tenth item has the widest marker of the level; its text must start where the text of item one starts."

#sp
#item("C-1", base: base, level: 1, markers: E1, marker: "1.", words("C-1", long1))
#sp
#item("C-2", base: base, level: 1, markers: E1, marker: "2.", words("C-2", "Short item two."))
#sp
#item("C-2a", base: base, level: 2, markers: E2, marker: "a)", words("C-2a", long2))
#sp
#item("C-2b", base: base, level: 2, markers: E2, marker: "b)", words("C-2b", "Short nested item."))
#sp
#pm-body(base: base, tab: cfg.tab, words("C-2p", "A paragraph after the nested list belongs to the scope of item two and starts at its marker, with a tab indent on the first line."))
#for i in range(3, 10) {
  sp
  item("C-" + str(i), base: base, level: 1, markers: E1, marker: str(i) + ".", words("C-" + str(i), "Item " + str(i) + "."))
}
#sp
#item("C-10", base: base, level: 1, markers: E1, marker: "10.", words("C-10", long10))

// bullets: filled dot, hollow dot, dash (R-NUM-7)
#let B1 = ("•",)
#let B2 = ("◦",)
#let B3 = ("–",)
#sp
#item("D-1", base: base, level: 1, markers: B1, marker: "•", words("D-1", long1))
#sp
#item("D-2", base: base, level: 2, markers: B2, marker: "◦", words("D-2", long2))
#sp
#item("D-3", base: base, level: 3, markers: B3, marker: "–", words("D-3", "A level three bullet item, long enough to wrap to a second line as well."))

#let mx(k) = M + base + (k - 1) * cfg.step
#for (id, k) in (("C-1", 1), ("C-2", 1), ("C-9", 1), ("C-10", 1), ("C-2a", 2), ("C-2b", 2), ("D-1", 1), ("D-2", 2), ("D-3", 3)) {
  check("S0.4/C: " + id + " marker_x = base + (k-1)*indent_step, k=" + str(k), () => (pos(id + "/m").x, mx(k)))
}
#check-lines("S0.4/C: '1.' long: all lines at text_x(1)", "C-1", () => mx(1) + col(E1), () => mx(1) + col(E1), min-lines: 3)
#check-lines("S0.4/C: '2.' at text_x(1)", "C-2", () => mx(1) + col(E1), () => mx(1) + col(E1))
#check-lines("S0.4/C: '10.' long: all lines at text_x(1)", "C-10", () => mx(1) + col(E1), () => mx(1) + col(E1), min-lines: 2)
#check-lines("S0.4/C: 'a)' long: all lines at text_x(2)", "C-2a", () => mx(2) + col(E2), () => mx(2) + col(E2), min-lines: 2)
#check-lines("S0.4/C: paragraph under item 2: tab, then base of item scope", "C-2p", mx(1) + cfg.tab, mx(1), min-lines: 2)
#check-lines("S0.4/C: bullet level 1", "D-1", () => mx(1) + col(B1), () => mx(1) + col(B1), min-lines: 2)
#check-lines("S0.4/C: bullet level 2", "D-2", () => mx(2) + col(B2), () => mx(2) + col(B2), min-lines: 2)
#check-lines("S0.4/C: bullet level 3", "D-3", () => mx(3) + col(B3), () => mx(3) + col(B3), min-lines: 2)
// INV-NUM-8, position against position (no computed expectation)
#check("S0.4/C: INV-NUM-8 text of '1.' and '10.' start at the same x", () => (lines("C-1").first().x, lines("C-10").first().x))
#check("S0.4/C: INV-NUM-8 text of '2.' and '9.' start at the same x", () => (lines("C-2").first().x, lines("C-9").first().x))
// the text column equals max(min, widest + gap)
#check("S0.4/C: level-1 text offset from marker = max(min, widest('10.') + gap)", () =>
  (lines("C-1").first().x * 1pt - pos("C-1/m").x, calc.max(cfg.minw, measure("10.").width + cfg.gap)))
#check("S0.4/C: bullet column = marker_min_width (bullet + gap is narrower)", () =>
  (lines("D-1").first().x * 1pt - pos("D-1/m").x, cfg.minw))

// measured widths (evidence)
#for m in ("1.", "9.", "10.", "a)", "b)", "1.1.", "•", "◦", "–", "0") {
  record("S0.4/width '" + m + "' (" + family + ", 11pt)", () => measure(m).width)
}
#if font == "mono" {
  check("S0.4/mono: width('10.') = 3 * width('0') (cell width)", () => (measure("10.").width, 3 * measure("0").width))
  check("S0.4/mono: width('1.') = 2 * width('0')", () => (measure("1.").width, 2 * measure("0").width))
}
#check("S0.4/C: W-NUM-WIDE recorded for level 1 enum ('10.' + gap > min)", () => {
  let w = query(<pm-w-num-wide>).map(m => m.value.id)
  (w.contains("C-10") and w.contains("C-1"), true, "flagged items: " + w.join(","))
})

// =========================================================================
// Part E: a long item split by a page break keeps its hanging indent
// =========================================================================
#pagebreak()
#block(width: 100%, height: 148mm - 2 * M - 32pt, breakable: false, fill: luma(230))
#let longE = "This item starts near the bottom of the page and is long enough to continue on the next page; every line on both pages must start at the text offset of level one, not at the marker."
#item("E-1", base: 0pt, level: 1, markers: E1, marker: "7.", words("E-1", longE))
#check-lines("S0.4/E: item split across a page break: all lines at text_x(1)", "E-1",
  () => M + col(E1), () => M + col(E1), min-lines: 3)
#check("S0.4/E: the item really spans two pages", () => {
  (lines("E-1").map(l => l.page).dedup().len(), 2)
})
