#!/usr/bin/env python3
"""time.py <pgm> <work directory> <source>: time of `typst compile` with the library before and after the method, best
of 5 runs. The library before and the examples are those of <source>, the repository from before the task."""
import os, random, shutil, subprocess, sys, time, warnings
warnings.filterwarnings("ignore")
import pikepdf

pgm, work, source_dir = os.path.abspath(sys.argv[1]), sys.argv[2], sys.argv[3]
random.seed(1)
def word(n): return "".join(random.choice("abcdefghijklmnopqrstuvwxyz") for _ in range(n))
def para(n): return " ".join(word(random.randint(1, 11)) for _ in range(n))
def tables(n, w): return "\n\n".join("| a | b | c | d |\n|---|---|---|---|\n" + "\n".join("| " + " | ".join(w() for _ in range(4)) + " |" for _ in range(20)) for _ in range(n))
docs = {
    "article": source_dir + "/examples/article", "book": source_dir + "/examples/book",
    "1500 paragraphs of 100 words": "\n\n".join(para(100) for _ in range(1500)),
    "100 tables of 80 cells": tables(100, lambda: para(4)),
    "400 paragraphs with a word of 120": "\n\n".join(para(20) + " " + word(120) + " " + para(20) for _ in range(400)),
    "20 tables, 80 cells with a word of 60": tables(20, lambda: word(60)),
    "one word of 5000 characters": word(5000),
    "one address of 1500 characters": "https://x.org/" + "/".join(word(9) for _ in range(120)) + word(300),
    "Chinese, 200 paragraphs of 400 characters": "\n\n".join("测量结果" * 100 for _ in range(200)),
    "Chinese, the same and a word too wide": "\n\n".join("测量结果" * 100 + word(100) for _ in range(200)),
}
print(f"{'document':44} {'before':>7} {'after':>7}   pages")
for name, source in docs.items():
    proj = os.path.join(work, "time")
    shutil.rmtree(proj, ignore_errors=True)
    if source.startswith(source_dir): shutil.copytree(source, proj)
    else:
        os.makedirs(proj)
        open(proj + "/pgm.yml", "w").write("name: d\nlanguage: en\ncontent: [m.md]\n")
        open(proj + "/m.md", "w").write(source + "\n")
    subprocess.run([pgm, "build"], cwd=proj, check=True, stdout=subprocess.DEVNULL)
    best = []
    for library in source_dir + "/assets/typst/pgm.typ", "lib/pgm-fix.typ":
        shutil.copy(library, proj + "/build/pgm.typ")
        times = []
        for _ in range(5):
            start = time.time()
            r = subprocess.run(["typst", "compile", "--root", ".", "--font-path", ".", "build/main.typ", "out.pdf"], cwd=proj, check=True, capture_output=True, text=True)
            times.append(time.time() - start)
            if times[-1] > 5: break
        if r.stderr: print("  message:", r.stderr[:200])
        best.append(min(times))
        pages = len(pikepdf.open(proj + "/out.pdf").pages)
    print(f"{name:44} {best[0]:6.2f}s {best[1]:6.2f}s   {pages}")
