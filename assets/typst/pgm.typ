// The PageMaster library. pgm copies it to build/ next to the generated files;
// its only input is resolved.typ (doc 08).
#import "resolved.typ": resolved

// Applies the document-wide settings; used as `#show: pm-setup`. Page size and
// margins are not applied yet (backlog 027).
#let pm-setup(body) = {
  set text(hyphenate: resolved.text.hyphenation)
  set smartquote(enabled: resolved.text.smart_quotes)
  set text(lang: resolved.language) if resolved.language != none
  // Without any font Typst exits with 0 and writes a PDF without text. pgm
  // recognises this message (E-FONT-NONE, doc 08), so keep both in step.
  context assert(measure(text(size: 100pt, "x")).width > 0pt, message: "pgm: no usable font")
  body
}

// A paragraph of the named style. The properties of the style are not applied
// yet (backlog 023).
#let pm-p(style, body) = par(body)
