#!/usr/bin/env bash
# Spike 040: constant measured text edges per font.
#
# Reproduces every result recorded in
# docs/implementation/backlog/040-spike-measured-font-text-edges.md (Results).
#
# Requirements: typst 0.15.1 on PATH (or TYPST=/path/to/typst), jq, curl,
# sha256sum, python3 with numpy, Pillow and fontTools (pixel ink analysis
# and glyph evidence only; the edges themselves are measured in Typst).
#
# Fonts. System fonts are always ignored (--ignore-system-fonts). Libertinus
# Serif and DejaVu Sans Mono are embedded in Typst 0.15.1. Every other font
# is one file, linked alone into a private directory and passed with its own
# --font-path, only for the runs of that font (so the fallback for glyphs a
# font lacks is always one of the embedded fonts, as for a user who has only
# that font in fonts/). Each file is checked against the sha256 below; a
# mismatch is a FAIL. Provenance: out/fonts.txt.
#   - Noto Serif, DejaVu Serif, FreeSerif, Inter: files already on this
#     machine (nothing downloaded); override the path with NOTO_SERIF=,
#     DEJAVU_SERIF=, FREESERIF=, INTER= (full file paths).
#   - Crimson Text, Cardo, Gelasio, Fira Sans: not on this machine; fetched
#     once from the google/fonts repository at the pinned commit below into
#     FONT_CACHE (default ~/.cache/pagemaster-spike040-fonts), outside the
#     repository, then checked by sha256.
#
# Files:
#   pm-edges.typ        helpers: probe, measure-edges, setup (zero spacing
#                       + edge modes), parts (marks + no-wrap check), kinds
#   e0-edges.typ        probe, measured edges per font, sign/frame checks
#   e1-pairs.typ        the 49-pair zero-gap matrix (harness of 039)
#   e4-lineheight.typ   line height with/without tall glyphs, line pitch
#   e5-outside.typ      characters outside the probe that overshoot
#   e6-outside-ink.typ  ink check of the worst of those characters
#   contact-sheet.typ   the one picture
# Method (ink, as in 039): each page is a sequence of parts; a metadata
# mark gives the top of each part. The page is rendered once per part at
# 600 ppi with the other part hidden (hide() keeps the layout). Intrusion
# of a boundary = how far the ink of A goes below the top of B, or the ink
# of B goes above it (pt, 0 if neither; one pixel is 0.12pt). Over 0.25pt
# is an overlap (backlog 040).
# Outputs (re-created on each run):
#   out/fonts.txt                  provenance and sha256 of every font file
#   out/edges.txt, out/edges.json  probe, measured edges per font, checks
#   out/lineheight-<font>.checks.txt / .values.txt   e4 (PASS/FAIL)
#   out/outside-<font>.txt         e5: overshooting characters (+ in font
#                                  or fallback, from the font file)
#   out/outside-<font>.extra.txt   the characters used by e6
#   out/pairs-<font>-<size>-<edges>.txt  one line per ordered pair
#   out/outside-ink-<font>.txt     e6 result
#   out/intrusion.json, out/intrusion-table.txt  max intrusion per font/size
#   out/evidence-*.txt             glyph evidence for the residual cases
#   out/*.marks.json, out/*.parts.json   raw positions and heights
#   out/checks.txt                 every check, FAILS=<n>
#   out/contact-sheet.png          the only picture
#   out/*.stderr                   Typst diagnostics (expected empty)
# Renders go to a temporary directory that is removed at the end.
set -u
cd "$(dirname "$0")"
HERE=$(pwd)

TYPST=${TYPST:-typst}
OUT=out
PPI=600
SIZES=${SIZES:-"9 11 14 24"}
KEYS=${KEYS:-"libertinus noto dejavumono dejavuserif inter fira crimson freeserif cardo gelasio"}
JOBS=${JOBS:-$(nproc)}
FONT_CACHE=${FONT_CACHE:-$HOME/.cache/pagemaster-spike040-fonts}
GF_COMMIT=ba5b6e57f9ba58c967fbe54dafb5eaa12fcc77c9
GF=https://raw.githubusercontent.com/google/fonts/$GF_COMMIT/ofl
rm -rf "$OUT"
mkdir -p "$OUT"
WORK=$(mktemp -d)
trap 'rm -rf "$WORK"' EXIT

"$TYPST" --version | tee "$OUT/version.txt"
"$TYPST" --version | grep -q '^typst 0\.15\.1 ' || echo "FAIL expected typst 0.15.1" | tee -a "$OUT/version.txt"

# ---- fonts --------------------------------------------------------------------
# key | family | sha256 | local file (or env override) | google/fonts path
FONTS_TABLE="\
noto|Noto Serif|9d7583b7dc9e812afd32a14280c5cac3160012efe50c8d08938f4fea266ff67f|${NOTO_SERIF:-}|
dejavuserif|DejaVu Serif|3731a19f2b50d86d81dd1a1effcd81492ed1fa44f6ea904792dd98fdae9b3dfe|${DEJAVU_SERIF:-/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf}|
freeserif|FreeSerif|94e0d02a27b8923b5695349dea45d4c4ba6367e9c3df29eff368f6a57896a065|${FREESERIF:-/usr/share/fonts/truetype/freefont/FreeSerif.ttf}|
inter|Inter|a7e791e8f5a0fb02b65663f7fca73e1d1ca9543f772ad480cbd76f4e3fe3f8cc|${INTER:-}|
crimson|Crimson Text|48e6c5d5ad1d01599d374ecb817e15890d1feb3b8a3a88e527d44c90389e1f06||crimsontext/CrimsonText-Regular.ttf
cardo|Cardo|bcb81f376f1c3892c7026dabf2beafbd1a7ee8ae95d132ee7d4ff7d7c3988261||cardo/Cardo-Regular.ttf
gelasio|Gelasio|4daecea457258c9ebeb8bc99ed3fd24353618bfad3ea4b93fa0b5d0468fc04e4||gelasio/Gelasio%5Bwght%5D.ttf
fira|Fira Sans|c29556a2719bf613ef3d5e070e40d903a8965d9c081beca1375dc1e6e0f93c23||firasans/FiraSans-Regular.ttf"

find_first() { for f in "$@"; do [ -f "$f" ] && { echo "$f"; return; }; done; }
{
  echo "# key | family | file | source | sha256 | fc-scan"
  echo "libertinus | Libertinus Serif | (embedded in typst 0.15.1) | typst binary | - | -"
  echo "dejavumono | DejaVu Sans Mono | (embedded in typst 0.15.1) | typst binary | - | -"
} >"$OUT/fonts.txt"
while IFS='|' read -r key fam sha local gfpath; do
  file=""; src=""
  if [ -n "$gfpath" ]; then
    name=$(basename "$gfpath" | sed 's/%5B/[/;s/%5D/]/')
    file="$FONT_CACHE/$name"
    if [ ! -f "$file" ]; then
      mkdir -p "$FONT_CACHE"
      curl -sSfL -o "$file" "$GF/$gfpath" || echo "FAIL download $GF/$gfpath" >>"$OUT/fonts.txt"
    fi
    src="google/fonts@$GF_COMMIT ofl/$gfpath (OFL-1.1)"
  else
    case $key in
      noto) file=$(find_first "$local" /snap/kf6-core24/current/usr/share/fonts/truetype/noto/NotoSerif-Regular.ttf /usr/share/fonts/truetype/noto/NotoSerif-Regular.ttf); src="local file (snap kf6-core24 when found there)";;
      inter) file=$(find_first "$local" /opt/idea/jbr/lib/fonts/Inter-Regular.otf /opt/pycharm/jbr/lib/fonts/Inter-Regular.otf); src="local file (copy bundled with the JetBrains runtime, Inter 3.019 static OTF)";;
      *) file=$(find_first "$local"); src="local file (Ubuntu package $(dpkg -S "$local" 2>/dev/null | cut -d: -f1))";;
    esac
  fi
  if [ -z "$file" ] || [ ! -f "$file" ]; then
    echo "FAIL $key: font file not found" >>"$OUT/fonts.txt"; continue
  fi
  got=$(sha256sum "$file" | cut -d' ' -f1)
  [ "$got" = "$sha" ] || echo "FAIL $key: sha256 $got != expected $sha" >>"$OUT/fonts.txt"
  mkdir -p "$WORK/fonts/$key"
  ln -s "$file" "$WORK/fonts/$key/"
  echo "$key | $fam | $file | $src | $got | $(fc-scan --format '%{family[0]} %{style[0]} fontversion=%{fontversion}; ' "$file" 2>/dev/null)" >>"$OUT/fonts.txt"
done <<<"$FONTS_TABLE"
echo "== typst fonts per key (what each run sees)" >>"$OUT/fonts.txt"
for key in $KEYS; do
  if [ -d "$WORK/fonts/$key" ]; then
    echo "$key: $("$TYPST" fonts --ignore-system-fonts --font-path "$WORK/fonts/$key" | tr '\n' ',')" >>"$OUT/fonts.txt"
  fi
done

export TYPST OUT PPI WORK HERE
fargs() { [ -d "$WORK/fonts/$1" ] && echo "--font-path $WORK/fonts/$1"; }
export -f fargs
T() { "$TYPST" --color never "$@"; }
export -f T

# ---- e0: probe and measured edges per font --------------------------------------
: >"$OUT/edges.stderr"
echo "[" >"$WORK/edges.json"
first=1
for key in $KEYS; do
  T eval --ignore-system-fonts $(fargs $key) --input font=$key --in e0-edges.typ \
    '(key: sys.inputs.font, values: query(<pm-value>).map(m => m.value), checks: query(<pm-check>).map(m => m.value))' \
    2>>"$OUT/edges.stderr" >"$WORK/edges-$key.json"
  [ $first = 1 ] || echo "," >>"$WORK/edges.json"; first=0
  cat "$WORK/edges-$key.json" >>"$WORK/edges.json"
done
echo "]" >>"$WORK/edges.json"
jq . "$WORK/edges.json" >"$OUT/edges.json"
jq -r '.[] | "== \(.key)", (.values[] | "\(.name) = \(.value)"), (.checks[] | "\(if .pass then "PASS" else "FAIL" end) \(.name): got \(.got) expect \(.expect)")' \
  "$OUT/edges.json" >"$OUT/edges.txt"

# ---- e4: line height and pitch ----------------------------------------------------
for key in $KEYS; do
  : >"$OUT/lineheight-$key.checks.txt"; : >"$OUT/lineheight-$key.values.txt"; : >"$OUT/lineheight-$key.stderr"
  for s in $SIZES; do
    T eval --ignore-system-fonts $(fargs $key) --input font=$key --input size=${s}pt --in e4-lineheight.typ \
      '(checks: query(<pm-check>).map(m => m.value), values: query(<pm-value>).map(m => m.value), data: query(<pm-data>).map(m => m.value))' \
      2>>"$OUT/lineheight-$key.stderr" >"$WORK/lh-$key-$s.json"
    jq -r '.checks[] | "\(if .pass then "PASS" else "FAIL" end) \(.name): got \(.got) expect \(.expect)"' "$WORK/lh-$key-$s.json" >>"$OUT/lineheight-$key.checks.txt"
    jq -r '.values[] | "\(.name) = \(.value)"' "$WORK/lh-$key-$s.json" >>"$OUT/lineheight-$key.values.txt"
  done
done
jq -s '[.[].data[].value]' "$WORK"/lh-*.json >"$OUT/lineheight.json"

# ---- e5: characters outside the probe -----------------------------------------------
for key in $KEYS; do
  T eval --ignore-system-fonts $(fargs $key) --input font=$key --in e5-outside.typ \
    '(n: query(<pm-value>).first().value.value, over: query(<pm-over>).map(m => m.value))' \
    2>"$OUT/outside-$key.stderr" >"$OUT/outside-$key.json"
  # the 3 worst at the top and the 3 worst at the bottom, for e6
  jq -r '[(.over | sort_by(-.["over-top"]) | .[0:3][] | .ch), (.over | sort_by(-.["over-bottom"]) | map(select(.["over-bottom"] > 0)) | .[0:3][] | .ch)] | unique | join(" ")' \
    "$OUT/outside-$key.json" >"$OUT/outside-$key.extra.txt"
done

# ---- e1 / e6: renders (parallel) ----------------------------------------------------
# one line per variant: name file font size edges nparts extra-inputs(k=v,k=v or -)
: >"$WORK/variants"
for key in $KEYS; do
  for s in $SIZES; do echo "pairs-$key-${s}pt-measured e1-pairs.typ $key $s measured 2 -" >>"$WORK/variants"; done
  # reference: the doc 04 edges today (ascender/descender), 11pt only
  echo "pairs-$key-11pt-new e1-pairs.typ $key 11 new 2 -" >>"$WORK/variants"
  echo "outside-ink-$key e6-outside-ink.typ $key 11 measured 2 -" >>"$WORK/variants"
done
# residual study (Crimson Text, FreeSerif): two ways to get the method
# wrong, each a deliberate defect switched on by an input (pm-edges.typ):
#   codebody: code blocks inherit the body font edges instead of their own
#             (DejaVu Sans Mono) edges; with code padding 0pt and 2pt
#   signwrong: bottom-edge set to +bottom instead of -bottom
for key in crimson freeserif; do
  case " $KEYS " in *" $key "*) ;; *) continue;; esac
  for s in 9 11 24; do
    echo "residual-$key-${s}pt-codebody-pad0 e1-pairs.typ $key $s measured 2 rawedges=body,codepad=0pt" >>"$WORK/variants"
    echo "residual-$key-${s}pt-codebody-pad2 e1-pairs.typ $key $s measured 2 rawedges=body" >>"$WORK/variants"
    echo "residual-$key-${s}pt-signwrong e1-pairs.typ $key $s measured 2 bottomsign=wrong" >>"$WORK/variants"
  done
done
# negative control for the no-wrap check: the 039 content width (84mm)
echo "control-libertinus-11pt-wrap84mm e1-pairs.typ libertinus 11 measured 2 cw=84mm" >>"$WORK/variants"
variant() {
  local name=$1 file=$2 key=$3 size=$4 edges=$5 n=$6 extra=$7
  local in=(--ignore-system-fonts $(fargs $key) --input font=$key --input size=${size}pt --input edges=$edges)
  if [ "$extra" != - ]; then
    local kv; for kv in ${extra//,/ }; do in+=(--input "$kv"); done
  fi
  : >"$OUT/$name.stderr"
  T eval "${in[@]}" --in "$file" \
    'query(<pm-mark>).map(m => (id: m.value, page: m.location().position().page, y: m.location().position().y.pt()))' \
    >"$OUT/$name.marks.json" 2>>"$OUT/$name.stderr"
  T eval "${in[@]}" --in "$file" 'query(<pm-part>).map(m => m.value)' >"$OUT/$name.parts.json" 2>>"$OUT/$name.stderr"
  for ((i = 0; i < n; i++)); do
    mkdir -p "$WORK/r/$name/$i"
    T compile "${in[@]}" --input only=$i --ppi $PPI "$file" "$WORK/r/$name/$i/{p}.png" 2>>"$OUT/$name.stderr" \
      || echo "COMPILE FAILED: $name only=$i" >>"$OUT/$name.stderr"
  done
}
export -f variant
xargs -P "$JOBS" -L 1 bash -c 'variant "$@"' _ <"$WORK/variants"

# ---- ink analysis, intrusion table, crops for the contact sheet ----------------------
python3 -I "$HERE/analyse.py" "$OUT" "$WORK" "$PPI" "$WORK/variants" 2>"$OUT/analyse.stderr"

# ---- glyph evidence for the residual cases (font files, fontTools) -------------------
python3 -I "$HERE/evidence.py" "$OUT" "$WORK/fonts" 2>"$OUT/evidence.stderr"

# ---- contact sheet (the one PNG) --------------------------------------------------------
cp contact-sheet.typ "$OUT/intrusion.json" "$OUT/edges.json" "$WORK/sheet/"
: >"$OUT/contact-sheet.stderr"
T compile --ignore-system-fonts --root "$WORK/sheet" --ppi 110 "$WORK/sheet/contact-sheet.typ" "$OUT/contact-sheet.png" 2>>"$OUT/contact-sheet.stderr" \
  || echo "COMPILE FAILED: contact-sheet" >>"$OUT/contact-sheet.stderr"

# ---- checks ---------------------------------------------------------------------------------
{
  grep '^FAIL' "$OUT/version.txt" "$OUT/fonts.txt"
  echo "== edges"; grep -E '^(PASS|FAIL)' "$OUT/edges.txt"
  for f in "$OUT"/lineheight-*.checks.txt; do echo "== $(basename "$f")"; cat "$f"; done
  cat "$OUT/analysis-checks.txt" || echo "FAIL no analysis-checks.txt"
  echo "== Diagnostics: none expected"
  for f in "$OUT"/*.stderr; do
    if [ -s "$f" ]; then echo "FAIL $(basename "$f"): $(head -1 "$f")"; else echo "PASS $(basename "$f") empty"; fi
  done
  n=$(ls "$OUT"/*.png | wc -l)
  if [ "$n" -eq 1 ] && [ -f "$OUT/contact-sheet.png" ]; then echo "PASS exactly one PNG in out/ (contact-sheet.png)"; else echo "FAIL $n PNGs in out/"; fi
} >"$OUT/checks.txt"
FAILS=$(grep -c '^FAIL' "$OUT/checks.txt")
echo "FAILS=$FAILS" >>"$OUT/checks.txt"
cat "$OUT/intrusion-table.txt"
grep -v '^PASS' "$OUT/checks.txt"
[ "$FAILS" -eq 0 ]
