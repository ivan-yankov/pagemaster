// Question 2: where Typst itself breaks. For each text: the pieces it falls into on a line of no width.
#import "lib/break.typ": pm-own-breaks
#set text(font: "Noto Serif", hyphenate: false)
#let texts = (
  "https://example.org/abc-def_ghi/file.name.csv?x=1&y=22#top", "https://x.org/a8f3b2c19d7e4f60",
  "https://x.org/a8f3b2c19d7e4f6", "https://x.org/abcdefghijklmnopqrstuvwxyzabcdefgh", "www.example.org/abc-def_ghi",
  "example.org/abc-def_ghi/file.name.csv?x=1&y=22", "/home/user/data/file_name-01.tar.gz", "C:\\Users\\name\\file.txt",
  "file_name.csv", "snake_case_name", "well-known", "a–b", "a—b", "1/2", "10-20", "a/b", "a\u{ad}b", "a\u{a0}b", "a\u{2060}b", "a\u{200b}b",
  "key=value", "a+b", "a|b", "f(x)[y]{z}", "измерване/резултат", "измерване-резултат", "测量结果", "e\u{301}e\u{301}",
)
#context [#metadata(texts.map(t => {
  let chars = t.clusters()
  let at = (0, ..pm-own-breaks(chars), chars.len())
  t + "  ->  " + at.windows(2).map(((a, b)) => chars.slice(a, b).join()).join(" | ")
}))<result>]
