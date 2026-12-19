#!/usr/bin/env bash
# Spike 003: spacing sums, list and heading layout (questions S0.3-S0.5).
#
# Reproduces every result recorded in
# docs/implementation/backlog/003-spike-spacing-lists-headings.md (Results).
#
# Requirements: typst 0.15.1 on PATH (or TYPST=/path/to/typst), jq.
# Only the fonts embedded in the Typst binary are used
# (--ignore-system-fonts): Libertinus Serif (proportional) and
# DejaVu Sans Mono (monospace), so results do not depend on the machine.
#
# Files:
#   pm-probe.typ      measurement helpers (marks, line starts, checks)
#   pm-layout.typ     stand-in for the layout part of pgm.typ
#   s03-spacing.typ   S0.3   (--input mode=zero|zeroshow|native)
#   s04-lists.typ     S0.4   (--input font=serif|mono)
#   s05-headings.typ  S0.5   (--input font=serif|mono, minw=0pt|40pt)
# Outputs (re-created on each run):
#   out/<variant>.pdf, out/<variant>-<page>.png   rendered documents
#   out/<variant>.checks.txt   PASS/FAIL per check: got / expect (pt)
#   out/<variant>.values.txt   measured values (widths, pitches)
#   out/<variant>.marks.json   raw positions of all marks (page, x, y)
#   out/<variant>.stderr       Typst diagnostics (expected empty)
#   out/checks.txt             all checks, and FAILS=<n>
set -u
cd "$(dirname "$0")"

TYPST=${TYPST:-typst}
OUT=out
rm -rf "$OUT"
mkdir -p "$OUT"

"$TYPST" --version | tee "$OUT/version.txt"
"$TYPST" --version | grep -q '^typst 0\.15\.1 ' || echo "WARNING: expected typst 0.15.1" | tee -a "$OUT/version.txt"

# build <variant> <file> [--input k=v ...]
build() {
  local name=$1 file=$2; shift 2
  local flags=(--ignore-system-fonts "$@")
  if ! "$TYPST" --color never compile "${flags[@]}" "$file" "$OUT/$name.pdf" 2>"$OUT/$name.stderr"; then
    echo "COMPILE FAILED: $name"; cat "$OUT/$name.stderr"; return 1
  fi
  # PNGs only for the variants worth looking at (the s03 controls are PDF only)
  case $name in s03-native|s03-zeroshow) ;; *)
    "$TYPST" --color never compile "${flags[@]}" --ppi 100 "$file" "$OUT/$name-{p}.png" 2>>"$OUT/$name.stderr" ;;
  esac
  "$TYPST" --color never eval "${flags[@]}" --in "$file" 'query(<pm-check>).map(c => c.value)' \
    | jq -r '.[] | "\(if .pass then "PASS" else "FAIL" end) \(.name): got \(.got) expect \(.expect)\(if .note != "" then " (" + .note + ")" else "" end)"' \
    >"$OUT/$name.checks.txt"
  "$TYPST" --color never eval "${flags[@]}" --in "$file" 'query(<pm-value>).map(c => c.value)' \
    | jq -r '.[] | "\(.name) = \(.value)pt"' >"$OUT/$name.values.txt"
  "$TYPST" --color never eval "${flags[@]}" --in "$file" \
    'query(<pm-mark>).map(m => (id: m.value, page: m.location().position().page, x: m.location().position().x.pt(), y: m.location().position().y.pt()))' \
    | jq -c '.[]' >"$OUT/$name.marks.json"
}

build s03-zero      s03-spacing.typ  --input mode=zero
build s03-zeroshow  s03-spacing.typ  --input mode=zeroshow
build s03-native    s03-spacing.typ  --input mode=native
build s04-serif     s04-lists.typ    --input font=serif
build s04-mono      s04-lists.typ    --input font=mono
build s05-serif-min0  s05-headings.typ --input font=serif --input minw=0pt
build s05-serif-min40 s05-headings.typ --input font=serif --input minw=40pt
build s05-mono-min0   s05-headings.typ --input font=mono  --input minw=0pt
build s05-mono-min40  s05-headings.typ --input font=mono  --input minw=40pt

FAILS=0
{
for f in "$OUT"/*.checks.txt; do
  echo "== $(basename "$f" .checks.txt) =="
  cat "$f"
  n=$(grep -c '^FAIL' "$f")
  FAILS=$((FAILS + n))
  if [ ! -s "$f" ]; then echo "FAIL no checks produced"; FAILS=$((FAILS + 1)); fi
done
echo "== Diagnostics: none expected =="
for f in "$OUT"/*.stderr; do
  if [ -s "$f" ]; then echo "FAIL $(basename "$f"): $(head -1 "$f")"; FAILS=$((FAILS + 1))
  else echo "PASS $(basename "$f") empty"; fi
done
echo "FAILS=$FAILS"
} | tee "$OUT/checks.txt"
grep -q "^FAILS=0$" "$OUT/checks.txt"
