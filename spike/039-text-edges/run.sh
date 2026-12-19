#!/usr/bin/env bash
# Spike 039: ascender/descender text edges against block overlaps.
#
# Reproduces every result recorded in
# docs/implementation/backlog/039-spike-ascender-descender-text-edges.md
# (Results).
#
# Requirements: typst 0.15.1 on PATH (or TYPST=/path/to/typst), jq,
# python3 with numpy and Pillow (pixel ink analysis only).
# System fonts are always ignored (--ignore-system-fonts). Fonts: Libertinus
# Serif (serif) and DejaVu Sans Mono (monospace; also the font of raw/code
# blocks), both embedded in the Typst binary as in backlog 003, and Noto
# Serif (the default body font of doc 04). Noto Serif is not embedded: the
# script looks for NotoSerif-Regular.ttf already on the machine (NOTO_SERIF
# =/path/to/dir overrides; nothing is downloaded), links the NotoSerif-*.ttf
# files of that directory into a private directory and passes it with
# --font-path, only for the Noto Serif runs. If it is not found, the Noto
# Serif runs are skipped and out/noto-font.txt says SKIPPED.
#
# Files:
#   pm-edges.typ      helpers: marks, zeroed spacing (INV-STY-6) + edges
#                     switch (setup), part sequences, the block kinds
#   e1-pairs.typ      every ordered pair of block kinds at gap 0
#   ocases-def.typ    O1-O5 (+ X1-X7) rebuilt from spikes 002/003
#   e2-ocases.typ     measurement pages for ocases-def.typ
#   e3-pitch.typ      line pitch and font metrics, equivalent leading
#   contact-sheet.typ the one picture (before/after per O case)
# Method (ink, not by eye): each page is a sequence of parts; a metadata
# mark gives the top of each part (position from `typst eval --in ...
# query`). The page is rendered once per part at 600 ppi with every other
# part hidden (hide() keeps the layout), so the inked pixel rows of render i
# are the ink of part i alone. Part i overlaps its neighbour i+1 when its
# ink goes below the boundary (top of part i+1) by more than the tolerance,
# or the ink of i+1 starts above it (verdict OVERLAP). collide_px counts
# pixels inked in both renders (a glyph or border drawn over the other
# part's ink), outside the anti-aliased pixel row at the boundary.
# Tolerance: 0.13pt (one 600 ppi pixel is 0.12pt).
# Outputs (re-created on each run):
#   out/pairs-<font>-<edges>-<strokes>[-pad<n>].txt  one line per ordered
#                                  pair (A>B); pad<n>: code padding n pt
#   out/pairs.json                 overlap counts per variant (contact sheet)
#   out/noto-font.txt              which Noto Serif file was used (sha256)
#   out/ocases-<edges>.txt         one line per boundary of O1-O5, X1-X7
#   out/ocases.json                verdicts used by the contact sheet
#   out/pitch-<font>.values.txt / .checks.txt   e3 results
#   out/*.marks.json, out/*.parts.json          raw positions and heights
#   out/summary.txt                overlap counts per variant, consistency
#                                  checks, FAILS=<n> (instrumentation only)
#   out/contact-sheet.png          the only picture
#   out/*.stderr                   Typst diagnostics (expected empty)
# Renders and PDFs go to a temporary directory that is removed at the end.
set -u
cd "$(dirname "$0")"

TYPST=${TYPST:-typst}
OUT=out
PPI=600
rm -rf "$OUT"
mkdir -p "$OUT"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

"$TYPST" --version | tee "$OUT/version.txt"
"$TYPST" --version | grep -q '^typst 0\.15\.1 ' || echo "WARNING: expected typst 0.15.1" | tee -a "$OUT/version.txt"

T() { "$TYPST" --color never "$@"; }

# ---- Noto Serif (not embedded): find it, never download it -----------------
NOTO_DIR=${NOTO_SERIF:-}
if [ -z "$NOTO_DIR" ]; then
  for d in /usr/share/fonts /usr/local/share/fonts "$HOME/.local/share/fonts" "$HOME/.fonts" /snap/*/current/usr/share/fonts; do
    [ -d "$d" ] || continue
    f=$(find "$d" -name 'NotoSerif-Regular.ttf' 2>/dev/null | head -1)
    if [ -n "$f" ]; then NOTO_DIR=$(dirname "$f"); break; fi
  done
fi
FONTS="serif mono"
NOTO_ARGS=()
if [ -n "$NOTO_DIR" ] && [ -f "$NOTO_DIR/NotoSerif-Regular.ttf" ]; then
  mkdir -p "$WORK/noto"
  ln -s "$NOTO_DIR"/NotoSerif-*.ttf "$WORK/noto/"
  NOTO_ARGS=(--font-path "$WORK/noto")
  FONTS="serif noto mono"
  { echo "Noto Serif from $NOTO_DIR (only NotoSerif-*.ttf linked)"; sha256sum "$NOTO_DIR/NotoSerif-Regular.ttf"
    fc-scan --format "%{family} %{style} fontversion=%{fontversion}\n" "$NOTO_DIR/NotoSerif-Regular.ttf" 2>/dev/null; } >"$OUT/noto-font.txt"
else
  echo "SKIPPED: NotoSerif-Regular.ttf not found on this machine (not downloaded)" | tee "$OUT/noto-font.txt"
fi
fargs() { if [ "$1" = noto ]; then echo "${NOTO_ARGS[@]}"; fi; }

# positions <name> <file> [--input k=v ...]: marks and part heights as JSON
positions() {
  local name=$1 file=$2; shift 2
  T eval --ignore-system-fonts "$@" --in "$file" \
    'query(<pm-mark>).map(m => (id: m.value, page: m.location().position().page, y: m.location().position().y.pt()))' \
    >"$OUT/$name.marks.json" 2>>"$OUT/$name.stderr"
  T eval --ignore-system-fonts "$@" --in "$file" 'query(<pm-part>).map(m => m.value)' \
    >"$OUT/$name.parts.json" 2>>"$OUT/$name.stderr"
}

# renders <name> <file> <nparts> [--input ...]: one PNG set per part
renders() {
  local name=$1 file=$2 n=$3; shift 3
  for ((i = 0; i < n; i++)); do
    mkdir -p "$WORK/$name/$i"
    T compile --ignore-system-fonts "$@" --input only=$i --ppi $PPI "$file" "$WORK/$name/$i/{p}.png" 2>>"$OUT/$name.stderr" \
      || { echo "COMPILE FAILED: $name only=$i"; cat "$OUT/$name.stderr"; }
  done
}

# ---- e3: line pitch and metrics -------------------------------------------
for font in $FONTS; do
  : >"$OUT/pitch-$font.stderr"
  T eval --ignore-system-fonts $(fargs $font) --input font=$font --in e3-pitch.typ 'query(<pm-value>).map(c => c.value)' 2>>"$OUT/pitch-$font.stderr" \
    | jq -r '.[] | "\(.name) = \(.value)"' >"$OUT/pitch-$font.values.txt"
  T eval --ignore-system-fonts $(fargs $font) --input font=$font --in e3-pitch.typ 'query(<pm-check>).map(c => c.value)' 2>>"$OUT/pitch-$font.stderr" \
    | jq -r '.[] | "\(if .pass then "PASS" else "FAIL" end) \(.name): got \(.got) expect \(.expect)"' >"$OUT/pitch-$font.checks.txt"
done

# ---- e1: every ordered pair; fonts x (edges, strokes, code padding) --------
# settings: edges-strokes[-pad<n>]; the follow-up asks for new edges +
# strokes inside + code padding 2pt and 3pt.
: >"$WORK/variants"
for font in $FONTS; do
  for set in default-centred default-inside new-centred new-inside new-inside-pad2 new-inside-pad3; do
    IFS=- read -r edges strokes pad <<<"$set"
    name=pairs-$font-$set
    echo "$name" >>"$WORK/variants"
    : >"$OUT/$name.stderr"
    cp=0; [ -n "$pad" ] && cp=${pad#pad}
    in=($(fargs $font) --input font=$font --input edges=$edges --input strokes=$strokes --input codepad=${cp}pt)
    positions "$name" e1-pairs.typ "${in[@]}"
    renders "$name" e1-pairs.typ 2 "${in[@]}"
  done
done

# ---- e2: O1-O5, X1-X7, both edges -------------------------------------------
for edges in default new; do
  name=ocases-$edges
  : >"$OUT/$name.stderr"
  positions "$name" e2-ocases.typ --input edges=$edges
  renders "$name" e2-ocases.typ 3 --input edges=$edges
done

# ---- ink analysis -------------------------------------------------------------
python3 -I - "$OUT" "$WORK" "$PPI" <<'PY'
import json, os, sys
import numpy as np
from PIL import Image

out, work, ppi = sys.argv[1], sys.argv[2], int(sys.argv[3])
K = 72.0 / ppi          # pt per pixel
TOL = 0.13              # pt
fails = []              # instrumentation failures (not overlaps)

def ink_mask(path):
    a = np.asarray(Image.open(path).convert("RGB"), dtype=np.int16)
    return (a.min(axis=2) < 230)

def rows(mask):
    r = np.where(mask.any(axis=1))[0]
    return None if len(r) == 0 else (r[0] * K, (r[-1] + 1) * K)

def analyse(name):
    marks = json.load(open(f"{out}/{name}.marks.json"))
    parts = json.load(open(f"{out}/{name}.parts.json"))
    pos = {m["id"]: m for m in marks}
    pages = {}
    for p in parts:
        pages.setdefault(p["page"], []).append(p)
    res = {}
    for pid, ps in pages.items():
        ps.sort(key=lambda p: p["i"])
        page_no = pos[pid + "/0"]["page"]
        masks = [ink_mask(f"{work}/{name}/{p['i']}/{page_no}.png") for p in ps]
        if ps[0].get("rect"):
            # O5, X7: glyph (part 1) against the rect (part 0): top mark =
            # rect top, h = rect height, default stroke 1pt centred on the
            # outline: the glyph must stay inside the inner edge of the border.
            top = pos[pid + "/0"]["y"]; h = ps[0]["h"]
            inner_bot = top + h - 0.5; inner_top = top + 0.5
            g = rows(masks[1])
            both = int((masks[0] & masks[1]).sum())
            cross = max(g[1] - inner_bot, inner_top - g[0])
            res[pid] = [dict(pair="rect border|glyph f", boundary=round(inner_bot, 3),
                             a_ink_bottom=round(g[1], 3), b_ink_top=None,
                             cross_a=round(g[1] - inner_bot, 3), cross_b=round(inner_top - g[0], 3),
                             clearance=round(inner_bot - g[1], 3), collide_px=both,
                             gap=0.0, overlap=(cross > TOL or both > 0))]
            continue
        lines = []
        for i in range(len(ps) - 1):
            a, b = ps[i], ps[i + 1]
            ta = pos[f"{pid}/{i}"]["y"]; tb = pos[f"{pid}/{i+1}"]["y"]
            gap = tb - ta - a["h"] - b.get("space", 0)
            if abs(gap) > 0.01:
                fails.append(f"{name} {pid} boundary {i}: gap {gap:.3f}pt != 0")
            ia, ib = rows(masks[i]), rows(masks[i + 1])
            if ia is None or ib is None:
                fails.append(f"{name} {pid}: part without ink"); continue
            # collisions: pixels inked in both renders, outside the one
            # pixel row band at the boundary (anti-aliased shared row)
            both_m = masks[i] & masks[i + 1]
            r0, r1 = int((tb - TOL) / K), int((tb + TOL) / K) + 1
            both_m[r0:r1, :] = False
            both = int(both_m.sum())
            # A's box ends at tb - space (space = the weak v, 0 except X5/X6)
            ca, cb = ia[1] - tb, (tb - b.get("space", 0)) - ib[0]
            lines.append(dict(pair=f"{a['name']}|{b['name']}", boundary=round(tb, 3),
                              a_ink_bottom=round(ia[1], 3), b_ink_top=round(ib[0], 3),
                              cross_a=round(ca, 3), cross_b=round(cb, 3),
                              clearance=round(ib[0] - ia[1], 3), collide_px=both,
                              gap=round(gap, 3), overlap=(ca > TOL or cb > TOL)))
        res[pid] = lines
    return res

def fmt(pid, l):
    v = "OVERLAP" if l["overlap"] else "ok"
    return (f"{v:7s} {pid:20s} {l['pair']:22s} gap={l['gap']:+.3f} "
            f"A.ink_bottom-B.top={l['cross_a']:+.2f} A.bottom-B.ink_top={l['cross_b']:+.2f} "
            f"clearance(B.ink_top-A.ink_bottom)={l['clearance']:+.2f} collide_px={l['collide_px']}")

summary = []
counts = {}
for name in open(f"{work}/variants").read().split():
        r = analyse(name)
        with open(f"{out}/{name}.txt", "w") as f:
            f.write("# pt; > +0.13 in A.ink_bottom-B.top or A.bottom-B.ink_top = ink of that side crosses into the neighbour's box\n")
            for pid, ls in r.items():
                for l in ls: f.write(fmt(pid, l) + "\n")
        bad = [pid for pid, ls in r.items() if any(l["overlap"] for l in ls)]
        summary.append(f"{name}: {len(r)} pairs, {len(bad)} with overlap: {' '.join(bad)}")
        counts[name] = dict(n=len(r), overlap=len(bad), pairs=bad)
json.dump(counts, open(f"{out}/pairs.json", "w"), indent=1)
sheet = {}
for edges in ("default", "new"):
    name = f"ocases-{edges}"
    r = analyse(name)
    with open(f"{out}/{name}.txt", "w") as f:
        f.write("# pt; O5, X7: A = glyph f vs inner edge of the rect border (A.ink_bottom-B.top: glyph below the inner bottom edge; A.bottom-B.ink_top: above the inner top edge)\n")
        for pid, ls in r.items():
            for l in ls: f.write(fmt(pid, l) + "\n")
    bad = [pid for pid, ls in r.items() if any(l["overlap"] for l in ls)]
    summary.append(f"{name}: {len(r)} cases, {len(bad)} with overlap: {' '.join(bad)}")
    for pid, ls in r.items():
        worst = max(ls, key=lambda l: max(l["cross_a"], l["cross_b"] or -99))
        sheet.setdefault(pid, {})[edges] = dict(
            verdict="OVERLAP" if any(l["overlap"] for l in ls) else "no overlap",
            detail="; ".join(f"{l['pair']}: " + (f"clearance {l['clearance']:+.2f}pt" if abs(l['clearance']) > TOL
                                  else "touching (clearance 0 +-0.13pt)") for l in ls))
json.dump(sheet, open(f"{out}/ocases.json", "w"), indent=1)
with open(f"{out}/summary.txt", "w") as f:
    for s in summary: f.write(s + "\n")
    for s in fails: f.write("FAIL " + s + "\n")
PY

# ---- contact sheet (the one PNG) ---------------------------------------------
: >"$OUT/contact-sheet.stderr"
T compile --ignore-system-fonts --ppi 110 contact-sheet.typ "$OUT/contact-sheet.png" 2>>"$OUT/contact-sheet.stderr" \
  || { echo "COMPILE FAILED: contact-sheet"; cat "$OUT/contact-sheet.stderr"; }

# ---- consistency: same layout in every render, checks, diagnostics -------------
{
  cat "$OUT/summary.txt"
  for f in "$OUT"/pitch-*.checks.txt; do echo "== $(basename "$f")"; cat "$f"; done
  echo "== Diagnostics: none expected"
  for f in "$OUT"/*.stderr; do
    if [ -s "$f" ]; then echo "FAIL $(basename "$f"): $(head -1 "$f")"; else echo "PASS $(basename "$f") empty"; fi
  done
  n=$(ls "$OUT"/*.png | wc -l)
  if [ "$n" -eq 1 ]; then echo "PASS exactly one PNG in out/"; else echo "FAIL $n PNGs in out/"; fi
} >"$OUT/checks.txt"
FAILS=$(grep -c '^FAIL' "$OUT/checks.txt")
echo "FAILS=$FAILS" >>"$OUT/checks.txt"
tail -n +1 "$OUT/checks.txt" | grep -v '^PASS .*stderr empty'
[ "$FAILS" -eq 0 ]
