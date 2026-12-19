// Items 2-5: equations, figures/tables/schemes, appendix switch,
// references and outline.
// --input eq=h1     : equation "({h1}.{n})", reset_on: h1
// --input eq=global : equation "({n})",      reset_on: never
// --input noreset=1: control run, no explicit counter resets emitted
// --input appx=arabic (default) appendix "{n}"; appx=alpha: "{n:alpha_upper}"
#import "pm-num.typ": *
#set page(width: 14cm, height: auto, margin: 1cm)
#set text(lang: "en", hyphenate: false)

#let eqmode = sys.inputs.at("eq", default: "h1")
#let appx = if sys.inputs.at("appx", default: "arabic") == "alpha" {
  ((t: "n", s: "A"),)
} else { ((t: "n", s: "1"),) }

// Headings: main body "{h1:roman}." then "{h1}.{h2}." so that the switch
// of {h1} (roman -> appendix style) is visible.
#let levels = (
  ((t: "h1", s: "I"), "."),
  ((t: "h1", s: "1"), ".", (t: "h2", s: "1"), "."),
)
#let eqpat = if eqmode == "h1" {
  ("(", (t: "h1", s: "1"), ".", (t: "n", s: "1"), ")")
} else { ("(", (t: "n", s: "1"), ")") }
#let figpat = ((t: "h1", s: "1"), ".", (t: "n", s: "1"))
// Kinds with reset_on: h1 (Go emits this from config).
#let resets = if eqmode == "h1" { ("equation", image, table, "scheme") } else { (image, table, "scheme") }
#let resets = if sys.inputs.at("noreset", default: "0") == "1" { () } else { resets }

#set heading(numbering: pm-heading-numbering(levels, appx), supplement: [Section])
#set math.equation(numbering: pm-elem-numbering(eqpat, appx), supplement: [Equation])
#set figure(numbering: pm-elem-numbering(figpat, appx))
#set figure.caption(separator: [. ])
#show figure.where(kind: image): set figure(supplement: [Figure])
#show figure.where(kind: table): set figure(supplement: [Table])

#show heading: it => block(context {
  if it.numbering != none {
    // Appendix level-1 headings: "<label word> <number>" (word = supplement).
    if it.level == 1 and pm-appendix.get() { it.supplement; [ ] }
    counter(heading).display(it.numbering); h(0.5em)
  }
  it.body
})

#let fig(body, cap, lbl) = [#figure(rect(width: 2cm, height: 0.4cm, body), caption: cap)#lbl]
#let tab(cap, lbl) = [#figure(table(columns: 2, [a], [b]), caption: cap)#lbl]
#let sch(cap, lbl) = [#figure(rect(width: 2cm, height: 0.4cm)[s], kind: "scheme", supplement: [Scheme], caption: cap)#lbl]

#outline(title: [Contents])

FWD: appendix-h1=@ap1 appendix-h2=@ap1s appendix-eq=@eq-ap1 appendix-fig=@fig-ap1

#pm-h1(resets: resets, lbl: <h1>)[One]
$ a = 1 $ <eq-1-1>
$ b = 2 $ <eq-1-2>
#fig([f], [Fig one one], <fig-1-1>)
#tab([Tab one one], <tab-1-1>)
#sch([Sch one one], <sch-1-1>)
== One sub <h1s>
$ c = 3 $ <eq-1-3>
#fig([f], [Fig one two], <fig-1-2>)

#pm-h1(resets: resets, lbl: <h2>)[Two]
$ d = 4 $ <eq-2-1>
#fig([f], [Fig two one], <fig-2-1>)
#tab([Tab two one], <tab-2-1>)
#tab([Tab two two], <tab-2-2>)
#sch([Sch two one], <sch-2-1>)

#pm-appendix-start(resets: resets)
#pm-h1(resets: resets, supplement: [Appendix], lbl: <ap1>)[First appendix]
== Appendix sub <ap1s>
$ e = 5 $ <eq-ap1>
$ f = 6 $ <eq-ap2>
#fig([f], [Fig appx one], <fig-ap1>)
#tab([Tab appx one], <tab-ap1>)
#pm-h1(resets: resets, supplement: [Appendix], lbl: <ap2>)[Second appendix]
$ g = 7 $ <eq-ap3>
#fig([f], [Fig appx two], <fig-ap2>)
#pm-h1(resets: resets, supplement: [Appendix], lbl: <ap3>)[Third appendix]

BACK: h1=@h1 h1s=@h1s h2=@h2 ap2=@ap2 ap3=@ap3

EQREFS: @eq-1-1 @eq-1-2 @eq-1-3 @eq-2-1 @eq-ap1 @eq-ap2 @eq-ap3

EQBARE: #ref(<eq-1-3>, supplement: none) #ref(<eq-ap3>, supplement: none)

FIGREFS: @fig-1-1 @fig-1-2 @fig-2-1 @fig-ap1 @fig-ap2

TABREFS: @tab-1-1 @tab-2-1 @tab-2-2 @tab-ap1

SCHREFS: @sch-1-1 @sch-2-1

#outline(title: [Figures], target: figure.where(kind: image))
#outline(title: [Tables], target: figure.where(kind: table))
