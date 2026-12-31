#!/usr/bin/env python3
"""columns.py <pgm> <work directory>: question 5. Where the columns of a table start before and after the
method (left edge of the short cells of the last row, from pdftotext -bbox)."""
import os, re, shutil, subprocess, sys
pgm, work = os.path.abspath(sys.argv[1]), sys.argv[2]
long = "MeasuredValueMillimetres | StandardDeviation | InstrumentIdentifier"
sentence = "a sentence of many short words that needs some lines in its cell and is much longer than one"
cases = {
    "case 2 of the task": f"| {long} | {long} |",
    "every word fits": "| Quantity | Value | Unit | Remark with some words | b | c |",
    "one long word, five letters": f"| a | {'measurementresults' * 3} | c | d | e | f |",
    "one very long word": f"| a | {'measurementresults' * 9} | c | d | e | f |",
    "a word of 5/12 and sentences": f"| {'measurementresults' * 2} | {sentence} | {sentence} | {sentence} | d | e |",
}
print("start of the columns in pt, before and after")
for name, header in cases.items():
    proj = work + "/columns"
    shutil.rmtree(proj, ignore_errors=True)
    os.makedirs(proj)
    open(proj + "/pgm.yml", "w").write("name: d\nlanguage: en\ncontent: [m.md]\n")
    open(proj + "/m.md", "w").write(header + "\n" + "|---" * 6 + "|\n| 1 | 2 | 3 | 4 | 5 | 6 |\n")
    rows = []
    for library in "-", "lib/pgm-fix.typ":
        subprocess.run(["./one.sh", pgm, proj, library, proj + "/out.pdf"], check=True)
        out = subprocess.run(["pdftotext", "-bbox", proj + "/out.pdf", "-"], check=True, capture_output=True, text=True).stdout
        found = re.findall(r'xMin="([\d.]+)" yMin="([\d.]+)" xMax="[\d.]+" yMax="[\d.]+">([1-6])<', out)
        rows.append([f"{x:.2f}" for x in sorted(float(x) for x, y, _ in found if float(y) < 700)])
    print(f"{name:30} {' '.join(rows[0])}\n{'':30} {' '.join(rows[1])}  {'same' if rows[0] == rows[1] else 'DIFFERENT'}")
