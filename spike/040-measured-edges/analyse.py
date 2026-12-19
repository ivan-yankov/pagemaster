# Spike 040: ink analysis of the renders made by run.sh (instrumentation,
# not part of pgm). Usage: analyse.py <out> <work> <ppi> <variants file>
#
# For every page (= one ordered pair A>B) the two renders (only=0, only=1)
# hold the ink of A and of B alone. With the boundary y = top mark of B:
#   cross_a   = lowest ink of A - boundary   (A's ink below B's top)
#   cross_b   = boundary - highest ink of B  (B's ink above A's bottom)
#   intrusion = max(0, cross_a, cross_b); > 0.25pt is an overlap.
# Checks written to <out>/analysis-checks.txt:
#   gap 0:    top(B) - top(A) = measure(A).height on every page
#   no wrap:  every block has the same height at the content width as at
#             30000pt (so every line of the probe is one line)
import json, os, sys
import numpy as np
from PIL import Image, ImageDraw

out, work, ppi, variants_file = sys.argv[1], sys.argv[2], int(sys.argv[3]), sys.argv[4]
K = 72.0 / ppi
LIMIT = 0.25
checks = []


def load(path):
    return np.asarray(Image.open(path).convert("RGB"), dtype=np.uint8)


def ink(a):
    return a.min(axis=2) < 230


def rows(mask):
    r = np.where(mask.any(axis=1))[0]
    return None if len(r) == 0 else (int(r[0]), int(r[-1]) + 1)


def analyse(name):
    marks = json.load(open(f"{out}/{name}.marks.json"))
    parts = json.load(open(f"{out}/{name}.parts.json"))
    pos = {m["id"]: m for m in marks}
    pages = {}
    for p in parts:
        pages.setdefault(p["page"], []).append(p)
    res = []
    gapfail, wrapfail, nblocks = [], [], 0
    for pid, ps in pages.items():
        ps.sort(key=lambda p: p["i"])
        for p in ps:
            nblocks += 1
            if abs(p["h"] - p["h-nowrap"]) > 0.001:
                wrapfail.append(f"{pid}/{p['name']} h={p['h']} h-nowrap={p['h-nowrap']}")
        a, b = ps[0], ps[1]
        page_no = pos[pid + "/0"]["page"]
        ta, tb = pos[pid + "/0"]["y"], pos[pid + "/1"]["y"]
        gap = tb - ta - a["h"]
        if abs(gap) > 0.01:
            gapfail.append(f"{pid} gap {gap:.3f}")
        ra = load(f"{work}/r/{name}/0/{page_no}.png")
        rb = load(f"{work}/r/{name}/1/{page_no}.png")
        ma, mb = ink(ra), ink(rb)
        ia, ib = rows(ma), rows(mb)
        ca = ia[1] * K - tb
        cb = tb - ib[0] * K
        intr = max(0.0, ca, cb)
        res.append(dict(page=page_no, pair=pid, boundary=round(tb, 3), cross_a=round(ca, 3), cross_b=round(cb, 3),
                        intrusion=round(intr, 3), overlap=intr > LIMIT, gap=round(gap, 3)))
    checks.append(("PASS" if not gapfail else "FAIL") + f" gap 0 {name}: {len(pages)} pages" + (": " + "; ".join(gapfail) if gapfail else ""))
    if name.startswith("control-"):
        # negative control: the content width is too small on purpose, so
        # the no-wrap check must find wrapped blocks
        checks.append(("PASS" if wrapfail else "FAIL") + f" control {name}: the no-wrap check detects wrapping in "
                      f"{len(wrapfail)} of {nblocks} blocks (e.g. {wrapfail[0] if wrapfail else '-'})")
    else:
        checks.append(("PASS" if not wrapfail else "FAIL") + f" no wrap {name}: {nblocks} blocks, height at content width = height at 30000pt"
                      + (": " + "; ".join(wrapfail) if wrapfail else ""))
    return res


def crop(name, r, size, path):
    """Composite of both renders around the worst point of the boundary."""
    ra = load(f"{work}/r/{name}/0/{r['page']}.png")
    rb = load(f"{work}/r/{name}/1/{r['page']}.png")
    comp = np.minimum(ra, rb)
    ma, mb = ink(ra), ink(rb)
    by = int(round(r["boundary"] / K))
    if r["cross_a"] >= r["cross_b"]:
        ys, xs = np.where(ma)
        k = np.argmax(ys)
    else:
        ys, xs = np.where(mb)
        k = np.argmin(ys)
    cx = int(xs[k])
    em = size / K
    y0, y1 = max(0, int(by - 1.6 * em)), min(comp.shape[0], int(by + 1.6 * em))
    x0 = max(0, int(cx - 7 * em)); x1 = min(comp.shape[1], x0 + int(14 * em))
    im = Image.fromarray(comp[y0:y1, x0:x1])
    d = ImageDraw.Draw(im)
    w = max(1, int(round(0.25 / K)))
    d.line([(0, by - y0), (im.width, by - y0)], fill=(220, 0, 0), width=w)
    im.save(path)


variants = [l.split() for l in open(variants_file) if l.strip()]
table = {}
os.makedirs(f"{work}/sheet", exist_ok=True)
residual = []
for name, file, key, size, edges, n, extra in variants:
    res = analyse(name)
    with open(f"{out}/{name}.txt", "w") as f:
        f.write("# pt; cross_a = ink of A below the top of B, cross_b = ink of B above the top of B;"
                " intrusion = max(0, cross_a, cross_b); OVERLAP when > 0.25pt\n")
        for r in res:
            f.write(f"{'OVERLAP' if r['overlap'] else 'ok':7s} {r['pair']:20s} gap={r['gap']:+.3f} "
                    f"cross_a={r['cross_a']:+.2f} cross_b={r['cross_b']:+.2f} intrusion={r['intrusion']:.2f}\n")
    worst = max(res, key=lambda r: (r["intrusion"], max(r["cross_a"], r["cross_b"])))
    if name.startswith("control-"):
        continue
    if name.startswith("residual-"):
        residual.append(dict(name=name, key=key, size=float(size), inputs=extra, max=worst["intrusion"],
                             pair=worst["pair"], side="A below" if worst["cross_a"] >= worst["cross_b"] else "B above",
                             overlaps=sum(r["overlap"] for r in res)))
        continue
    table.setdefault(key, {})[f"{size}-{edges}" if file == "e1-pairs.typ" else "outside-ink"] = dict(
        name=name, size=float(size), max=worst["intrusion"], pair=worst["pair"],
        side="A below" if worst["cross_a"] >= worst["cross_b"] else "B above",
        overlaps=sum(r["overlap"] for r in res), n=len(res), worst=worst)

# crops: per font the worst measured-edge pair over the four sizes
examples = []
for key, d in table.items():
    ms = [v for k, v in d.items() if k.endswith("-measured")]
    w = max(ms, key=lambda v: (v["max"], v["size"]))
    crop(w["name"], w["worst"], w["size"], f"{work}/sheet/crop-{key}.png")
    examples.append(dict(key=key, file=f"crop-{key}.png", size=w["size"], pair=w["pair"], max=w["max"], side=w["side"]))
    if "outside-ink" in d:
        o = d["outside-ink"]
        crop(o["name"], o["worst"], o["size"], f"{work}/sheet/crop-outside-{key}.png")

# reference: the worst pair with the doc 04 edges (ascender/descender), 11pt
refs = [(k, d["11-new"]) for k, d in table.items() if "11-new" in d]
reference = None
if refs:
    k, v = max(refs, key=lambda kv: kv[1]["max"])
    crop(v["name"], v["worst"], v["size"], f"{work}/sheet/crop-reference.png")
    reference = dict(key=k, file="crop-reference.png", size=v["size"], pair=v["pair"], max=v["max"], side=v["side"])

fams = {e["key"]: next(v["value"] for v in e["values"] if v["name"] == "family") for e in json.load(open(f"{out}/edges.json"))}
sizes = sorted({v["size"] for d in table.values() for k, v in d.items() if k.endswith("-measured")})
with open(f"{out}/intrusion-table.txt", "w") as f:
    f.write("# max intrusion (pt) over the 49 ordered pairs at gap 0, measured edges; '*' = overlap (> 0.25pt);\n"
            "# in brackets: number of overlapping pairs; last columns: doc 04 edges (ascender/descender) at 11pt, and\n"
            "# the e6 ink check with the worst characters outside the probe (11pt)\n")
    f.write(f"{'font':18s}" + "".join(f"{int(s):>12d}pt" for s in sizes) + f"{'asc/desc 11pt':>18s}{'outside 11pt':>16s}\n")
    for key, d in table.items():
        cells = []
        for s in sizes:
            v = d.get(f"{int(s)}-measured")
            cells.append(f"{v['max']:>10.2f}{'*' if v['max'] > LIMIT else ' '}({v['overlaps']:d})" if v else f"{'-':>14s}")
        v = d.get("11-new")
        o = d.get("outside-ink")
        f.write(f"{fams[key]:18s}" + "".join(f"{c:>14s}" for c in cells)
                + (f"{v['max']:>12.2f}{'*' if v['max'] > LIMIT else ' '}({v['overlaps']:d})" if v else f"{'-':>18s}")
                + (f"{o['max']:>12.2f}{'*' if o['max'] > LIMIT else ' '}" if o else f"{'-':>16s}") + "\n")
with open(f"{out}/residual.txt", "w") as f:
    f.write("# residual study: max intrusion (pt) over the 49 pairs with a deliberate defect (see run.sh)\n")
    for r in residual:
        f.write(f"{r['name']:40s} {r['inputs']:28s} max={r['max']:.2f}pt {'OVERLAP' if r['max'] > LIMIT else 'ok':7s} "
                f"overlapping pairs={r['overlaps']:2d} worst={r['pair']} ({r['side']})\n")
json.dump(dict(families=fams, sizes=sizes, table=table, examples=examples, reference=reference, limit=LIMIT, residual=residual),
          open(f"{out}/intrusion.json", "w"), indent=1, ensure_ascii=False)
with open(f"{out}/analysis-checks.txt", "w") as f:
    f.write("== ink analysis\n")
    for c in checks:
        f.write(c + "\n")
