# Spike 040: glyph evidence from the font files (fontTools; evidence only,
# the edges themselves are measured in Typst). Usage: evidence.py <out> <fonts dir>
#
# 1. out/outside-<key>.txt: the characters outside the probe that overshoot
#    the measured edges (from out/outside-<key>.json, measured in Typst),
#    each marked "in font" or "fallback" from the cmap of the font file
#    ("embedded" for the two fonts built into Typst, no file to read).
# 2. out/evidence-residual.txt: for Crimson Text and FreeSerif, the glyphs
#    and values that set the measured edges and the glyphs that make the
#    two defects of the residual study intrude, with the intrusion each
#    defect predicts next to the measured one (out/residual.txt).
import glob, json, os, sys
from fontTools.ttLib import TTFont
from fontTools.pens.boundsPen import BoundsPen

out, fontdir = sys.argv[1], sys.argv[2]


def fontfile(key):
    fs = glob.glob(f"{fontdir}/{key}/*")
    return os.path.realpath(fs[0]) if fs else None


def glyph_bounds(f, ch):
    cmap = f.getBestCmap()
    g = cmap.get(ord(ch))
    if g is None:
        return None
    gs = f.getGlyphSet()
    bp = BoundsPen(gs)
    gs[g].draw(bp)
    upm = f["head"].unitsPerEm
    b = bp.bounds
    return (g, b[1] / upm, b[3] / upm) if b else (g, 0.0, 0.0)


edges = {e["key"]: {v["name"]: v["value"] for v in e["values"]} for e in json.load(open(f"{out}/edges.json"))}

# ---- 1. outside the probe ---------------------------------------------------
for key in edges:
    d = json.load(open(f"{out}/outside-{key}.json"))
    ff = fontfile(key)
    cmap = TTFont(ff).getBestCmap() if ff else None
    over = sorted(d["over"], key=lambda o: -max(o["over-top"], o["over-bottom"]))
    with open(f"{out}/outside-{key}.txt", "w") as f:
        e = edges[key]
        f.write(f"# {e['family']}: measured top {e['top-edge (em)']}em, bottom {e['bottom-edge (em, depth below baseline)']}em\n")
        f.write(f"# characters tested (outside the probe skipped): {d['n']}; overshooting by > 0.0005em: {len(over)}\n")
        f.write("# char | code points | top em | bottom em | over top em | over bottom em | over at 11pt (pt) | glyph source\n")
        for o in over:
            if cmap is None:
                src = "embedded font (no file)"
            else:
                src = "in font" if all(ord(c) in cmap for c in o["ch"]) else "fallback (not in font file)"
            worst = max(o["over-top"], o["over-bottom"])
            f.write(f"{o['ch']} | {o['cps']} | {o['top']} | {o['bottom']} | {o['over-top']:+.4f} | {o['over-bottom']:+.4f} | "
                    f"{worst * 11:.2f} | {src}\n")

# ---- 2. residual study evidence ---------------------------------------------------
res = {r["name"]: r for r in json.load(open(f"{out}/intrusion.json")).get("residual", [])}
with open(f"{out}/evidence-residual.txt", "w") as f:
    for key in ("crimson", "freeserif"):
        if key not in edges:
            continue
        e = edges[key]
        ff = fontfile(key)
        font = TTFont(ff)
        top, bot = e["top-edge (em)"], e["bottom-edge (em, depth below baseline)"]
        ctop = e["code font (DejaVu Sans Mono) top/bottom (em)"][0]
        f.write(f"== {e['family']} ({ff}, unitsPerEm {font['head'].unitsPerEm})\n")
        f.write(f"measured (Typst, e0): top {top}em set by {e['probe char setting the top']}, "
                f"bottom {bot}em set by {e['probe char setting the bottom']}\n")
        f.write(f"code font DejaVu Sans Mono (Typst, e0): top {ctop}em set by {e['code font char setting the top']}\n")
        for ch in "ÉÅŻgjpqyф":
            b = glyph_bounds(font, ch)
            f.write(f"  font file glyph {ch} U+{ord(ch):04X}: " + (f"{b[0]} outline yMin {b[1]:.4f}em yMax {b[2]:.4f}em" if b
                                                                   else "not in the font file (drawn by the embedded fallback font, see e0 'in Libertinus Serif')") + "\n")
        for s in (9, 11, 24):
            p_code = (ctop - top) * 0.8 * s     # raw text is 0.8em; the em of the edges is the code size
            p_code2 = p_code - 2
            p_sign = bot * s
            r0 = res.get(f"residual-{key}-{s}pt-codebody-pad0")
            r2 = res.get(f"residual-{key}-{s}pt-codebody-pad2")
            rs = res.get(f"residual-{key}-{s}pt-signwrong")
            f.write(f"  {s}pt: codebody pad0 predicted (code top {ctop}em - body top {top}em) x 0.8 x {s}pt = {p_code:.2f}pt, "
                    f"measured {r0['max'] if r0 else '-'}pt ({r0['pair'] if r0 else '-'})\n")
            f.write(f"  {s}pt: codebody pad2 predicted {p_code:.2f} - 2 = {p_code2:.2f}pt, measured {r2['max'] if r2 else '-'}pt ({r2['pair'] if r2 else '-'})\n")
            f.write(f"  {s}pt: signwrong predicted bottom {bot}em x {s}pt = {p_sign:.2f}pt, measured {rs['max'] if rs else '-'}pt ({rs['pair'] if rs else '-'})\n")
