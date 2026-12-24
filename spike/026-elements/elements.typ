// Spike 026: native equations and figures drawn by a show rule. The results are
// metadata with the label <result>; run.sh prints them.
#set page(width: 200pt, height: 200pt, margin: 20pt) // text area 160pt x 160pt
#set text(font: "Libertinus Serif", size: 10pt)
#set block(spacing: 0pt)
#let result(what, value) = [#metadata((what, repr(value)))<result>]
#let mark(name) = [#metadata(name)<mark>]
#let at(name) = query(<mark>).filter(m => m.value == name).first().location().position()
#let pic(w, h) = bytes("<svg xmlns='http://www.w3.org/2000/svg' width='" + str(w) + "' height='" + str(h) + "'><rect width='100%' height='100%'/></svg>")

// 1. A caption drawn above the body, inside the show rule of the native figure:
// the counter shows the number of this figure, and a reference shows the same.
#let number(..n) = "<" + str(n.pos().last()) + ">"
#show figure: it => context {
  result("caption counter of figure " + repr(it.caption.body), counter(figure.where(kind: it.kind)).display(it.numbering))
  it.body
}
#for (i, l) in (<fa>, <fb>).enumerate() [
  #figure(kind: "table", supplement: none, numbering: number, caption: [#i], table([x]))#l
]
#context result("number at the reference", number(..counter(figure.where(kind: "table")).at(<fb>)))
See #ref(<fb>, supplement: none).

// 2. align inside a show-set rule moves a block equation, set align around it does not.
#let start(name, body) = context result("start of the formula, " + name, at(name).x)
#pagebreak()
#set math.equation(numbering: number)
#{ set align(left); $ #mark("around") x $ }
#start("around", none)
#[#show math.equation.where(block: true): set align(left)
  #pad(left: 30pt, $ #mark("show-set") x $)]
#start("show-set", none)

// 3. Images: natural size, reduced to the area; in a block that is not breakable.
#let size-of(name, img) = {
  pagebreak()
  block(height: 100pt)[#mark(name + "-page")]
  block(breakable: false, width: 100%, layout(size => { let m = measure(img, ..size); result("image, " + name, (area: size, image: m)) }) + img + mark(name))
  context result("image, " + name + ", pages before and after", (at(name + "-page").page, at(name).page))
}
#size-of("wide", image(pic(400, 100)))
#size-of("tall", image(pic(100, 400)))
#size-of("tall, width 100%", image(pic(100, 400), width: 100%))

// 4. The content of a figure does not break across pages, unless a rule sets it.
#let rows(name) = table(..range(15).map(i => [#mark(name + str(i))x]))
#pagebreak()
#[#show figure: it => it.body
  #figure(rows("a"))]
#context result("pages of the first and last row, default", (at("a0").page, at("a14").page))
#pagebreak()
#[#show figure: it => { set block(breakable: true); it.body }
  #figure(rows("b"))]
#context result("pages of the first and last row, breakable", (at("b0").page, at("b14").page))

// 5. A sticky block stays with the next one across counter and state updates and
// a weak v.
#pagebreak()
#block(height: 130pt)[]
#block(sticky: true, height: 20pt)[#mark("sticky")x]
#state("s", 0).update(1)
#v(5pt, weak: true)
#counter(heading).update(0)
#block(height: 20pt)[#mark("next")y]
#context result("pages of a sticky block and the next one", (at("sticky").page, at("next").page))

// 6. The content of a figure decides about its page breaks inside layout(). The
// height that layout() gives is that of the page, also in the middle of a page. A
// sticky block before the figure still moves with it, although the block around
// the figure is breakable.
#pagebreak()
#block(height: 100pt)[]
#block(sticky: true, height: 20pt)[#mark("before")x]
#v(5pt, weak: true)
#[#show figure: it => {
    set block(breakable: true)
    layout(area => {
      result("area of the figure", area)
      block(breakable: false, height: 60pt)[#mark("inside")#it.body]
    })
  }
  #block(width: 100%, breakable: true, pad(left: 10pt, figure[y]))]
#context result("pages of a sticky block and the figure after it", (at("before").page, at("inside").page))

// 7. An image without a size is not enlarged to the block around it; with a set
// rule it is.
#let small = image(pic(20, 10))
#block(width: 80pt, height: 40pt, layout(size => result("image in a larger block", measure(small, ..size))))
#block(width: 80pt, height: 40pt, { set image(width: 100%, height: 100%); layout(size => result("image in a larger block, set rule", measure(small, ..size))) })
