#!/usr/bin/env python3
"""places.py <pgm> <work directory> [library]: builds one page per place with the real pgm, before and after the
method, and reports the edges of the text against those of the area, and whether the text is complete.
Edges in pt, from pdftotext -bbox. A word
that starts or ends outside the page is not in that output, so "lost" is the number of characters of the
source words that the text of the page (pdftotext -raw, without white space) does not have in one piece.
"extra" is the number of characters in it that no build before has: U+200B, U+00AD and U+FFFC."""
import html, os, re, shutil, subprocess, sys

pgm, work = os.path.abspath(sys.argv[1]), sys.argv[2]
library = sys.argv[3] if len(sys.argv) > 3 else "lib/pgm-fix.typ"
L, R, GAP, STEP = 70.866, 524.41, None, 13.2
ADDRESS = "https://example.org/" + "abcdefghijklmnopqrstuvwxyz" * 4
LONG = "measurementresults" * 6
CODE = "`" + "seriesresultsfile" * 5 + ".csv`"
FRAME = 11  # border and padding of the style frame

def two(left, right, n=2, gap=16.5):  # the columns of an area
    w = (right - left - (n - 1) * gap) / n
    return [(left + i * (w + gap), left + i * (w + gap) + w) for i in range(n)]

def cols(n, body):
    return f"::: {{.columns n={n}}}\n{body}\n:::"

T6 = "| " + " | ".join(["MeasuredValueMillimetres", "StandardDeviation", "InstrumentIdentifier"] * 2) + " |\n" + "|---" * 6 + "|\n| 1 | 2 | 3 | 4 | 5 | 6 |"
places = [ # name, source, areas
    ("1 paragraph", f"x {ADDRESS} end", [(L, R)]),
    ("2 table header", T6, [(L, R)]),
    ("3 figure caption", f"![x {ADDRESS}](a.svg)", [(L, R)]),
    ("3 table caption", f"| a | b |\n|---|---|\n| 1 | 2 |\n\n: x {ADDRESS}", [(L, R)]),
    ("4 footnote", f"Text[^a].\n\n[^a]: x {ADDRESS}", [(L, R)]),
    ("5 list item", f"- x {ADDRESS}", [(L, R)]),
    ("5 list item, first word", f"- {LONG}", [(L, R)]),
    ("5 nested list item", f"1. a\n   1. {LONG}", [(L, R)]),
    ("6 code in paragraph", f"x {CODE}", [(L, R)]),
    ("6 code in list item", f"- x {CODE}", [(L, R)]),
    ("6 code in figure caption", f"![x {CODE}](a.svg)", [(L, R)]),
    ("6 code in table caption", f"| a | b |\n|---|---|\n| 1 | 2 |\n\n: x {CODE}", [(L, R)]),
    ("6 code in footnote", f"Text[^b].\n\n[^b]: x {CODE}", [(L, R)]),
    ("6 code in cell", f"| a | b |\n|---|---|\n| {CODE} | {CODE} |", [(L, R)]),
    ("9 columns div, paragraph", cols(2, f"x {LONG}\n\n{{colbreak}}\n\nx {LONG}"), two(L, R)),
    ("9 columns div, list item", cols(2, f"- {LONG}\n\n{{colbreak}}\n\n- {LONG}"), two(L, R)),
    ("9 columns div, table", cols(2, f"| aa | {LONG} |\n|---|---|\n| 1 | 2 |\n\n: x {LONG}"), two(L, R)),
    ("9 columns div, figure", cols(2, f"![x {LONG}](a.svg)"), two(L, R)),
    ("9 columns div, 3 columns", cols(3, f"x {LONG}"), two(L, R, 3)),
    ("9 columns div, note", cols(2, "Text[^c].") + f"\n\n[^c]: x {ADDRESS}", [(L, R)]),
    ("9 columns div, box", cols(2, f"::: {{.frame}}\nx {LONG}\n:::"), [(a + FRAME, b - FRAME) for a, b in two(L, R)]),
    ("9 columns div, quote", cols(2, f"> x {LONG}"), [(a + STEP, b) for a, b in two(L, R)]),
    ("9 box", f"::: {{.frame}}\nx {LONG}\n:::", [(L + FRAME, R - FRAME)]),
    ("9 box, list item", f"::: {{.frame}}\n- {LONG}\n:::", [(L + FRAME, R - FRAME)]),
    ("9 box, table", f"::: {{.frame}}\n| a | {LONG} |\n|---|---|\n| 1 | 2 |\n\n: x {ADDRESS}\n:::", [(L + FRAME, R - FRAME)]),
    ("9 box, figure", f"::: {{.frame}}\n![x {ADDRESS}](a.svg)\n:::", [(L + FRAME, R - FRAME)]),
    ("9 box in box", f":::: {{.frame}}\n::: {{.frame}}\nx {LONG}\n:::\n::::", [(L + 2 * FRAME, R - 2 * FRAME)]),
    ("9 box, columns div", f":::: {{.frame}}\n{cols(2, 'x ' + LONG)}\n::::", two(L + FRAME, R - FRAME)),
    ("9 columns in columns", ":::" + cols(2, cols(2, 'x ' + LONG)) + ":", two(*two(L, R)[0], 2)),
    ("9 columns, box, columns", ":::::" + cols(2, f":::: {{.frame}}\n{cols(2, 'x ' + LONG)}\n::::") + "::", two(two(L, R)[0][0] + FRAME, two(L, R)[0][1] - FRAME)),
    ("9 box, columns, box", ":::::" + "::: {.frame}\n" + cols(2, f"::: {{.frame}}\nx {LONG}\n:::") + "\n::::::::", [(a + FRAME, b - FRAME) for a, b in two(L + FRAME, R - FRAME)]),
    ("9 quote", f"> x {ADDRESS}", [(L + STEP, R)]),
    ("9 quote in quote", f"> > x {ADDRESS}", [(L + 2 * STEP, R)]),
    ("9 quote, list item", f"> - {ADDRESS}", [(L + STEP, R)]),
    ("9 box in list item", f"- ::: {{.frame}}\n  x {LONG}\n  :::", [(L, R - FRAME)]),
    ("9 table in list item", f"- a\n\n  | a | {LONG} |\n  |---|---|\n  | 1 | 2 |\n\n  : x {ADDRESS}", [(L, R)]),
    ("9 second paragraph of item", f"- a\n  - b\n\n    x {ADDRESS}", [(L, R)]),
    ("9 paragraph under h2", f"## H\n\nx\n\nx {ADDRESS}", [(L, R)]),
    ("9 paragraph after heading", f"## H\n\nx {ADDRESS}", [(L, R)]),
    ("9 first-line indent", f"\t{LONG}", [(L, R)]),
    ("9 style kind box", f"::: {{.right}}\nx {LONG}\n:::", [(L, R)]),
    ("9 align right in item", f"## H\n\n::: {{.right}}\nx {LONG}\n:::", [(L, R)]),
    ("9 title page", f"::: {{.titlepage}}\nx {ADDRESS}\n\n- {LONG}\n:::", [(L, R)]),
    ("9 title page, note", f"::: {{.titlepage}}\nx {ADDRESS}[^d]\n:::\n\n[^d]: x {ADDRESS}", [(L, R)]),
    ("9 title page, columns div", f":::: {{.titlepage}}\n{cols(2, 'x ' + LONG)}\n::::", two(L, R)),
    ("9 page of 2 columns", f"{{layout two}}\n\nx {LONG}[^e]\n\n- {LONG}\n\n> x {LONG}\n\n: x {LONG}\n\n[^e]: x {LONG}".replace("\n\n: x", "\n\n| a | b |\n|---|---|\n| 1 | " + LONG + " |\n\n: x"), two(L, R)),
    ("9 2 columns, box and figure", f"{{layout two}}\n\n::: {{.frame}}\nx {LONG}\n:::\n\n![x {LONG}](a.svg)", two(L, R)),
    ("9 2 columns, columns div", f"{{layout two}}\n\n{cols(2, 'x ' + LONG)}", two(*two(L, R)[0])),
    ("9 other page size", f"{{layout small}}\n\nx {ADDRESS}[^f]\n\n[^f]: x {ADDRESS}", [(30, 290)]),
    ("8 Cyrillic", "{layout default}\n\nx " + "измервателнирезултати" * 6, [(L, R)]),
    ("8 combining marks", "x " + "е\u0301и\u0300o\u0308\u0323" * 40, [(L, R)]),
    ("8 emphasis inside", "x " + "measure**mentres**ults*file*[name]{.u}" .replace("[name]{.u}", "name") * 5, [(L, R)]),
    ("8 code and text", "x " + "file`name.csv`and" * 8, [(L, R)]),
    ("8 CJK", "x" + "测量结果" * 40, [(L, R)]),
    ("8 punctuation", "x " + "!" * 200 + " " + "(" * 200 + " " + "." * 220, [(L, R)]),
    ("8 no-break spaces", "x " + "ab&nbsp;" * 40, [(L, R)]),
    ("8 quotes", "x \"" + LONG + "\" and (\"" + LONG + "\")", [(L, R)]),
    ("8 note after word", f"x {LONG}[^g], y\n\n[^g]: z", [(L, R)]),
    ("8 code ends with a space", "x `` " + LONG + "  `` ` a  `", [(L, R)]),
    ("8 underlined index term", f"x __[ab {LONG}]{{.idx}}__ y", [(L, R)]),
    ("- heading", f"# x {ADDRESS}", [(L, R)]),
    ("- heading in code", f"# x {CODE}", [(L, R)]),
    ("- code block", f"```\nx {ADDRESS}\n```", [(L + 2.5, R - 2.5)]),
    ("- contents", "{toc}", [(L, R)]),
    ("- list of figures", "{lof}", [(L, R)]),
    ("- list of tables", "{lot}", [(L, R)]),
    ("- index", f"x [{LONG}]{{.idx}}\n\n{{pagebreak}}\n\n{{index}}", [(L, R)]),
    ("- bibliography", "x [@a]\n\n{pagebreak}\n\n{bibliography}", [(L, R)]),
]
proj = os.path.join(work, "places")
shutil.rmtree(proj, ignore_errors=True)
os.makedirs(proj)
open(proj + "/a.svg", "w").write('<svg xmlns="http://www.w3.org/2000/svg" width="40" height="20"><rect width="40" height="20"/></svg>')
open(proj + "/r.bib", "w").write("@misc{a, author={A. Author}, title={Title}, year={2020}, url={%s}}\n" % ADDRESS)
open(proj + "/pgm.yml", "w").write("name: d\nlanguage: en\ncontent: [m.md]\nbibliography: r.bib\nbibliography_style: ieee\n")
open(proj + "/layout.yml", "w").write("""layout:
  header: {left: "{chapter}", first_page: same}
  page_layouts:
    two: { columns: 2 }
    small: { page: { width: 320pt, height: 400pt }, margins: { left: 30pt, right: 30pt } }
""")
open(proj + "/styles.yml", "w").write("""styles:
  frame: { based_on: body, kind: box, border: { width: 1pt }, padding: 10pt, valign: top }
  right: { based_on: body, align: right }
""")
used, md = [], []
for name, source, areas in places:
    if not source.startswith("{layout"): md.append("{pagebreak}")
    md += [source]
    used += [(name, areas)] + ([(name + " (2)", areas)] if "{pagebreak}" in source else [])
# A mark in the last line of every page would change it, so the pages are counted; a place has one page.
open(proj + "/m.md", "w").write("\n\n".join(md[1:]) + "\n")

def pages(library, pdf):
    subprocess.run(["./one.sh", pgm, proj, library, pdf], check=True)
    out = subprocess.run(["pdftotext", "-bbox", pdf, "-"], check=True, capture_output=True, text=True).stdout
    raw = subprocess.run(["pdftotext", "-raw", pdf, "-"], check=True, capture_output=True, text=True).stdout.split("\f")
    result = []
    for page, text in zip(re.split(r"<page ", out)[1:], raw):
        height = float(re.search(r'height="([\d.]+)"', page)[1])
        words = [(float(a), float(b), float(c), float(d), html.unescape(t)) for a, b, c, d, t in
                 re.findall(r'<word xMin="(\S+)" yMin="(\S+)" xMax="(\S+)" yMax="(\S+)">(.*?)</word>', page, re.S)]
        result.append(([w for w in words if 55 < w[1] < height - 60], [w for w in words if w[1] <= 55], re.sub(r'\s', '', text)))
    return result

def edges(words, areas):
    """The distance that a word sticks out of the area where it starts, at most."""
    worst = 0
    for x0, _, x1, _, _ in words:
        left, right = max((a for a in areas if a[0] - 1 <= x0), default=areas[0])
        worst = max(worst, x1 - right, left - x0)
    return worst

before, after = pages("-", work + "/before.pdf"), pages(library, work + "/after.pdf")
print("pages before", len(before), "after", len(after), "places", len(used))
assert len(before) == len(after) == len(used)
sources = [src for _, src, _ in places for _ in range(1 + ("{pagebreak}" in src))]

def lost(source, text):
    plain = re.sub(r"[`*_]|&nbsp;", lambda m: "\u00a0" if m[0] == "&nbsp;" else "", source)
    long = [w for w in re.findall(r"[^\s|\[\]{}\"()]{16,}|[!(.]{16,}", plain)]
    return sum(len(w) for w in long if re.sub(r"\s", "", w) not in text)

def slack(words, areas):
    """The free space right of the widest line. A word that breaks fills its line up to one character."""
    return min(((areas_r - w[2]) for w in words for _, areas_r in [max((a for a in areas if a[0] - 1 <= w[0]), default=areas[0])]), default=0)

print(f"{'place':32} {'before: out':>11} {'lost':>5} {'after: out':>11} {'lost':>5} {'extra':>5} {'free':>5}")
for (name, areas), source, (b, _, tb), (a, _, ta) in zip(used, sources, before, after):
    same = "same positions" if b == a else ""
    if name[0] == "-": source = ""
    extra = len(re.findall("[\u200b\u00ad\ufffc\u2060]", ta))
    print(f"{name:32} {edges(b, areas):11.2f} {lost(source, tb):5} {edges(a, areas):11.2f} {lost(source, ta):5} {extra:5} {slack(a, areas):5.1f}  {same}")
heads = [i for i, (_, h, _) in enumerate(before) if h]
print("header with {chapter}: sticks out", round(max(edges(before[i][1], [(L, R)]) for i in heads), 2), "before and",
      round(max(edges(after[i][1], [(L, R)]) for i in heads), 2), "after")
