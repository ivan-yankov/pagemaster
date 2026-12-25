// Page breaks and `set page` in one flow. Each case gives the width of every page and the
// pages of its marks (m: metadata, before or after a break).
#let m = [#metadata("m")<m>]
#let wide = (width: 300pt, height: 100pt)
#let pb = pagebreak()
#let cb = colbreak()
#let cases = (
  "break, set": { [a]; pb; set page(..wide); [b] },
  "set, break after text": { [a]; set page(..wide); pb; [b] },
  "break, set, break": { [a]; pb; set page(..wide); pb; [b] },
  "break, set, mark, break": { [a]; pb; set page(..wide); m; pb; [b] },
  "break, set, hidden box, break": { [a]; pb; set page(..wide); box(); pb; [b] },
  "break, set at the end": { [a]; pb; set page(..wide) },
  "break, set, mark at the end": { [a]; pb; set page(..wide); m },
  "set at the start": { set page(..wide); [b] },
  "set, break at the start": { set page(..wide); pb; [b] },
  "break, set at the start": { pb; set page(..wide); [b] },
  "break, mark, set": { [a]; pb; m; set page(..wide); [b] },
  "mark, set at the start": { m; set page(..wide); [b] },
  "break, set, set": { [a]; pb; set page(..wide); set page(width: 200pt); [b] },
  "break, set, set, set back": { [a]; pb; set page(..wide); set page(width: 200pt); [b]; pb; set page(columns: 2); [c] },
  "break, set to the same": { [a]; pb; set page(columns: 1); [b] },
  "break, break, set": { [a]; pb; pb; set page(..wide); [b] },
  "break, mark, set, break": { [a]; pb; m; set page(..wide); pb; [b] },
  "columns: colbreak, break": { set page(columns: 2); [a]; cb; pb; [b] },
  "columns: colbreak in the last column, break": { set page(columns: 2); [a]; cb; [b]; cb; pb; [c] },
)
#set page(width: 200pt, height: 100pt, margin: 20pt, header: context [#metadata(page.width)<w>])
#cases.at(sys.inputs.case)
#context [#metadata((
  widths: query(<w>).map(w => str(w.value.pt())).join(" "), marks: query(<m>).map(w => w.location().page()),
))<result>]
