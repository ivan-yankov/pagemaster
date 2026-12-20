// Spike 004, S0.10: running header with the text of the current level-1
// heading ({chapter}).
//
// --input rule=first-on-page (default) | last-before
//   last-before    the last level-1 heading that starts before the top of
//                  this page (query(heading.where(level: 1).before(here()))
//                  in the header, where here() is the top of the page).
//   first-on-page  the first level-1 heading that starts on this page, if
//                  any; otherwise last-before.
// Each header is "HDR p<page>: <chapter>|"; run.sh reads it with pdftotext.
// Case list:
//   page 1     text before any chapter          -> empty chapter
//   Ch1        starts in the middle of page 1 (text before it)
//   Ch1        continues over several pages (pages without any heading)
//   Ch2        starts in the middle of a page
//   Ch3        starts at the top of a page (pagebreak)
//   Ch4, Ch5   two chapters on one page
//   Ch6        heading body with emphasis and a footnote (does the footnote
//              repeat when the body is shown in the header?)

#let rule = sys.inputs.at("rule", default: "first-on-page")
// --input nofn=1 hides footnotes inside the header (show footnote: none).
#let nofn = sys.inputs.at("nofn", default: "0") == "1"
// --input src=heading (default) | meta
//   heading  the header shows heading.body (footnotes in it are copied)
//   meta     the emitter writes the header text of each level-1 heading as
//            #metadata(..)<pm-chapter> right after the heading; the header
//            queries that instead of heading.where(level: 1)
#let src = sys.inputs.at("src", default: "heading")
#let chap-sel = if src == "meta" { selector(<pm-chapter>) } else { heading.where(level: 1) }
#let chap-text(e) = if src == "meta" { e.value } else { e.body }
#let chap(body, plain) = { heading(level: 1, body); [#metadata(plain)<pm-chapter>] }

#let chapter-body() = {
  let last-before = query(chap-sel.before(here()))
  if rule == "first-on-page" {
    let p = here().page()
    let on = query(chap-sel).filter(h => h.location().page() == p)
    if on.len() > 0 { return chap-text(on.first()) }
  }
  if last-before.len() > 0 { chap-text(last-before.last()) } else { [] }
}

#set page(width: 300pt, height: 260pt, margin: (x: 20pt, top: 40pt, bottom: 20pt),
  header: context {
    show footnote: it => if nofn { none } else { it }
    [HDR p#here().page(): #chapter-body()|]
  })
#set text(font: "Libertinus Serif", size: 10pt, lang: "bg")
#set heading(numbering: "1.")

#let para = [Текст на абзац, който запълва страницата и показва къде сме. ]
#let lines(n) = for i in range(n) [#para]

#lines(2)

#chap[Първа глава][Първа глава]
#lines(30)

#chap[Втора глава][Втора глава]
#lines(6)

#pagebreak()
#chap[Трета глава][Трета глава]
#lines(4)

#pagebreak()
#chap[Четвърта глава][Четвърта глава]
#para
#chap[Пета глава][Пета глава]
#para

#pagebreak()
#chap[Шеста _глава_ с бележка#footnote[Бележка в заглавието.]][Шеста _глава_ с бележка]
#lines(3)

// Ch7 is pushed to the next page by the default sticky heading. With
// src=meta the metadata after it must land on the heading's page.
#pagebreak()
#block(height: 170pt, width: 100%, fill: luma(225))[filler 170pt]
#chap[Седма глава][Седма глава]
#lines(3)

// Check (src=meta): each <pm-chapter> is on the page of its heading.
#context {
  let hs = query(heading.where(level: 1))
  let ms = query(<pm-chapter>)
  let pairs = hs.zip(ms).map(((h, m)) => (h.location().page(), m.location().page()))
  [#metadata((name: "pm-chapter metadata on the heading page", got: pairs.filter(p => p.at(0) != p.at(1)).len(), expect: 0, pass: pairs.all(p => p.at(0) == p.at(1)), note: repr(pairs)))<pm-check>]
}
