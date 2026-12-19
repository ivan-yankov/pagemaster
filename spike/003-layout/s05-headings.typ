// Spike 003, S0.5: numbered headings with measured number width + gap
// (and a minimum width), multi-line titles with a hanging indent.
//
// --input font=serif|mono   Libertinus Serif | DejaVu Sans Mono
// --input minw=0pt|40pt     heading number minimum width
//
// Config: indent_step 13.2pt, heading gap 6pt, sizes h1 16pt, h2 13pt,
// h3 11pt, bold. The number comes from Typst's heading counter (spike 002).
#import "pm-probe.typ": *
#import "pm-layout.typ": *

#let font = sys.inputs.at("font", default: "serif")
#let family = if font == "mono" { "DejaVu Sans Mono" } else { "Libertinus Serif" }
#let minw = float(sys.inputs.at("minw", default: "0pt").trim("pt")) * 1pt
#let M = 12mm
#set page(width: 105mm, height: 148mm, margin: M)
#set text(font: family, size: 11pt, lang: "en", hyphenate: false)
#set par(justify: true, spacing: 0pt)
#set block(spacing: 0pt)

#let cfg = (step: 13.2pt, gap: 6pt, sizes: (16pt, 13pt, 11pt))
#set heading(numbering: "1.1.")
#show heading: pm-heading-show.with(step: cfg.step, gap: cfg.gap, min-width: minw, sizes: cfg.sizes)
#let sp = v(8pt, weak: true)

#let t1 = "A first level title that is long enough to wrap onto a second line"
#let t2 = "A second level title that also runs over more than one line of text"
#let t3 = "A third level title, long enough to need two or three lines on this page"
#let body = "Body text under the heading starts at the scope offset of the heading level and wraps normally."

// (id, level, title) ; numbers: 1. 1.1. 1.1.1. then 13. 13.10. 13.10.1.
#let hs = (
  ("H1", 1, t1), ("H11", 2, t2), ("H111", 3, t3),
)
#for (id, k, t) in hs {
  heading(level: k, words(id, t))
  sp
  pm-body(base: (k - 1) * cfg.step, words(id + "-body", body))
  sp
}
#pagebreak()
#counter(heading).update((12,))
#heading(level: 1, words("W1", t1))
#sp
#counter(heading).update((13, 9))
#heading(level: 2, words("W11", t2))
#sp
#heading(level: 3, words("W111", t3))
#sp
#pm-body(base: 2 * cfg.step, words("W111-body", body))

#let hnum(num) = query(<pm-heading-num>).filter(m => m.value.num == num).first().value
#let all = (("H1", 1, "1."), ("H11", 2, "1.1."), ("H111", 3, "1.1.1."),
            ("W1", 1, "13."), ("W11", 2, "13.10."), ("W111", 3, "13.10.1."))
#for (id, k, num) in all {
  let mx = M + (k - 1) * cfg.step
  check("S0.5: " + num + " number at marker_x = (k-1)*indent_step", () => (pos("h:" + num + "/m").x, mx))
  check-lines("S0.5: " + num + " all title lines at marker_x + max(min, w(number) + gap)", id,
    () => mx + hnum(num).col, () => mx + hnum(num).col, min-lines: 2)
  // position against position: text start - number start >= measured width + gap
  check("S0.5: " + num + " title start - number start = max(min, w + gap) (w measured in heading style)", () => {
    let d = lines(id).first().x * 1pt - pos("h:" + num + "/m").x
    (d, calc.max(minw, hnum(num).width + cfg.gap))
  })
  record("S0.5: width of '" + num + "' in heading style (" + family + ", " + repr(cfg.sizes.at(k - 1)) + " bold)", () => hnum(num).width)
}
#check-lines("S0.5: body under h1 at 0", "H1-body", M, M, min-lines: 2)
#check-lines("S0.5: body under h2 at indent_step", "H11-body", M + cfg.step, M + cfg.step, min-lines: 2)
#check-lines("S0.5: body under h3 at 2*indent_step", "H111-body", M + 2 * cfg.step, M + 2 * cfg.step, min-lines: 2)
// The width must be measured in the heading's style: the body style gives
// a different number.
#check("S0.5: measuring '13.' in the body style would be wrong (differs from heading style)", () => {
  (calc.abs(measure("13.").width - hnum("13.").width) > 1pt, true,
   "body " + repr(measure("13.").width) + " vs heading " + repr(hnum("13.").width))
})
// Pitfall: an em-based indent_step resolves against the local font size.
#check("S0.5: 1.2em resolved inside a 16pt heading = 19.2pt, not 13.2pt", () => {
  let inside = measure(text(size: 16pt, box(width: 1.2em))).width
  (inside, 19.2pt, "Go must emit indent_step as an absolute length")
})
