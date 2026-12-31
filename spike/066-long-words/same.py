#!/usr/bin/env python3
"""same.py <pgm> <work directory> <source>: documents without a word that is too wide, built by the real pgm before
and after the method. Every page must be the same picture and have the same words at the same places.
"tables": 60 random tables and 20 with a wide word that fits, "notes": 45 tables with notes in long cells near the end of a page, also with
a header that is repeated, "text": paragraphs, items, quotes and boxes with notes near the end of a page. "article" and "book" are the examples of <source>, the repository from
before the task."""
import os, random, shutil, subprocess, sys

pgm, work, source_dir = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
random.seed(66)
WORDS = "a of the in and series value measured result table instrument reading average deviation 12.5 (left) well-known a/b **bold** *slanted* `code` `two words` $x^2$".split(" ")
WORDS = [w for w in WORDS if w not in ("`two", "words`")] + ["`two words`"]
text = lambda n: " ".join(random.choice(WORDS) for _ in range(n))

def table(cols, rows, most, notes=()):
    lines = ["| " + " | ".join(text(random.randint(1, 3)) for _ in range(cols)) + " |",
             "|" + "|".join(random.choice([":--", "--:", ":-:", "---"]) for _ in range(cols)) + "|"]
    for _ in range(rows):
        lines.append("| " + " | ".join(text(random.randint(0, most)) for _ in range(cols)) + " |")
    return "\n".join(lines)

def wide_word():
    # The word fits, but only because the other columns are narrow: it is wider than an equal part of the table.
    lines = ["| a | " + text(1) + " | c | d |", "|" + "|".join(random.choice([":--", "--:", ":-:", "---"]) for _ in range(4)) + "|"]
    lines += [f"| {text(1)} | {'measurementresult' * 2}{text(1)} | {text(2)} | 1 |" for _ in range(2)]
    return "\n".join(lines)

def tables():
    return "\n\n".join(wide_word() for _ in range(20)) + "\n\n" + "\n\n".join(table(random.randint(1, 4), random.randint(1, 5), random.choice([1, 3, 12, 30])) + "\n\n: " + text(9) for _ in range(60))

def notes():
    out = []
    for i in range(45):
        filler = "\n\n".join(["Line."] * (24 + i % 15))
        head = f"[^h{i}]" if i % 3 == 0 else ""
        out.append(f"{filler}\n\n| a{head} | b |\n|---|---|\n| {text(60)}[^a{i}] {text(60)} | {text(25)}[^b{i}] {text(9)} |\n| {text(5)}[^c{i}] | b |\n\n"
                   f"[^a{i}]: {text(20)}\n\n[^b{i}]: {text(20)}\n\n[^c{i}]: {text(20)}\n\n" + (f"[^h{i}]: {text(4)}\n\n" if head else ""))
    return "\n\n{pagebreak}\n\n".join(out)

def prose():
    out = []
    for i in range(40):
        filler = "\n\n".join(["Line."] * (28 + i % 10))
        out.append(f"{filler}\n\n{text(50)}[^a{i}] {text(50)}\n\n- {text(30)}[^b{i}] {text(30)}\n\n> {text(40)}[^c{i}]\n\n::: {{.frame}}\n{text(40)}\n:::\n\n"
                   + "".join(f"[^{n}{i}]: {text(20)}\n\n" for n in "abc"))
    return "\n\n{pagebreak}\n\n".join(out)

for name, source in ("tables", tables()), ("notes", notes()), ("text", prose()), ("article", None), ("book", None):
    proj = os.path.join(work, "same-" + name)
    shutil.rmtree(proj, ignore_errors=True)
    if source is None:
        shutil.copytree(source_dir + "/examples/" + name, proj)
    else:
        os.makedirs(proj)
        open(proj + "/pgm.yml", "w").write("name: d\nlanguage: en\ncontent: [m.md]\n")
        open(proj + "/styles.yml", "w").write("styles:\n  frame: { based_on: body, kind: box, border: { width: 1pt }, padding: 10pt, valign: top }\n")
        open(proj + "/m.md", "w").write(source + "\n")
    result = []
    for library in "-", "lib/pgm-fix.typ":
        pdf = proj + "/out.pdf"
        subprocess.run(["./one.sh", pgm, proj, library, pdf], check=True)
        bbox = subprocess.run(["pdftotext", "-bbox", pdf, "-"], check=True, capture_output=True).stdout
        picture = subprocess.run(["pdftoppm", "-r", "100", pdf], check=True, capture_output=True).stdout
        result.append((bbox.count(b"<page"), bbox.count(b"<word"), bbox, picture))
    (n, w, b0, p0), (_, _, b1, p1) = result
    print(f"{name}: {n} pages, {w} words, words and places {'equal' if b0 == b1 else 'DIFFERENT'}, pictures {'equal' if p0 == p1 else 'DIFFERENT'}")
