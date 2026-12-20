#!/usr/bin/env bash
# Spike 004: keep rules, columns, bibliography, PDF standards, running
# chapter title (questions S0.6, S0.7, S0.8, S0.10).
#
# Reproduces every result recorded in
# docs/implementation/backlog/004-spike-pagination-bibliography-pdfa.md (Results).
#
# Requirements (Linux): typst 0.15.1 on PATH (or TYPST=/path/to/typst), jq,
# pdftotext/pdfinfo/pdffonts (poppler-utils), python3 with pikepdf (S0.8
# structure inspection only). Only fonts embedded in the Typst binary are
# used (--ignore-system-fonts). No PDF/A or PDF/UA validator is used: none is
# installed on the spike machine (see Results, S0.8).
#
# Files:
#   probe.typ                     marks and checks (instrumentation only)
#   s06-keep.typ                  S0.6 keep_with_next / keep_together
#   s06-columns.typ               S0.6 two columns, figures, equations
#   err-figure-parent-noplacement.typ, err-place-parent-nofloat.typ
#                                 S0.6 negative cases
#   s07-bib.typ, refs.bib         S0.7 (--input style=..., lang=...)
#   sort-by-author.csl, sort-by-author-macro.csl
#                                 S0.7 hand-written CSL styles (path input)
#   err-cite-missing.typ          S0.7 negative case
#   s08-pdf.typ                   S0.8 (--input alt=0|1, title=0|1)
#   tools/inspect_pdf.py          S0.8 structural facts of a PDF
#   s10-chapter.typ               S0.10 (--input rule=..., src=..., nofn=...)
# Outputs (re-created on each run):
#   out/*.pdf, out/*.txt          documents, extracted text, logs
#   out/checks.txt                PASS/FAIL per check and FAILS=<n>
#   errors/*.txt                  compiler output of the negative cases
set -u
cd "$(dirname "$0")"

TYPST=${TYPST:-typst}
OUT=out
rm -rf "$OUT" errors
mkdir -p "$OUT" errors
FL=(--ignore-system-fonts)

"$TYPST" --version | tee "$OUT/version.txt"
"$TYPST" --version | grep -q '^typst 0\.15\.1 ' || echo "WARNING: expected typst 0.15.1" | tee -a "$OUT/version.txt"

CHECKS="$OUT/checks.txt"
: >"$CHECKS"
pass() { echo "PASS $*" >>"$CHECKS"; }
fail() { echo "FAIL $*" >>"$CHECKS"; }
expect_eq() { # name got expect
  if [ "$2" = "$3" ]; then pass "$1: $2"; else fail "$1: got '$2' expect '$3'"; fi
}

# typst-checks <file> [--input k=v ...]: PASS/FAIL lines from <pm-check> metadata
typst_checks() {
  local f=$1; shift
  "$TYPST" --color never eval "${FL[@]}" "$@" --in "$f" 'query(<pm-check>).map(c => c.value)' \
    | jq -r --arg f "$f" '.[] | "\(if .pass then "PASS" else "FAIL" end) \($f) \(.name): got \(.got) expect \(.expect)"' >>"$CHECKS"
}
typst_values() {
  local f=$1; shift
  "$TYPST" --color never eval "${FL[@]}" "$@" --in "$f" 'query(<pm-value>).map(c => c.value)' \
    | jq -r --arg f "$f" '.[] | "\($f) \(.name) = \(.value)"'
}
compile() { # <file> <out.pdf> [flags...]; stderr goes to <out>.stderr
  local f=$1 o=$2; shift 2
  "$TYPST" --color never compile "${FL[@]}" "$@" "$f" "$o" 2>"${o%.pdf}.stderr"
}
negative() { # <name> <file> <expected message part>
  "$TYPST" --color never compile "${FL[@]}" --diagnostic-format short "$2" "$OUT/$1.pdf" >"errors/$1.txt" 2>&1
  local rc=$?
  echo "[exit $rc]" >>"errors/$1.txt"
  if [ $rc -ne 0 ] && grep -q "$3" "errors/$1.txt"; then pass "$1 rejected: $(head -1 "errors/$1.txt")"
  else fail "$1: expected an error containing '$3'"; fi
}

echo; echo "=== S0.6 keep rules ==="
compile s06-keep.typ "$OUT/s06-keep.pdf" && pass "s06-keep compiles"
typst_checks s06-keep.typ
typst_values s06-keep.typ | tee "$OUT/s06-keep.values.txt"
"$TYPST" --color never compile "${FL[@]}" --ppi 60 --pages 19 s06-keep.typ "$OUT/s06-keep-oversize-{p}.png"

echo; echo "=== S0.6 columns ==="
compile s06-columns.typ "$OUT/s06-columns.pdf" && pass "s06-columns compiles"
"$TYPST" --color never compile "${FL[@]}" --ppi 80 s06-columns.typ "$OUT/s06-columns-{p}.png"
typst_checks s06-columns.typ
# x of the right edge of each equation number (column 1 right edge = 190pt,
# body right edge = 380pt)
pdftotext -bbox "$OUT/s06-columns.pdf" - 2>/dev/null \
  | grep -oE 'xMax="[0-9.]+"[^>]*>\([0-9]\)<' | sed -E 's/xMax="([0-9.]+)".*>(\([0-9]\))</\2 \1/' \
  | tee "$OUT/s06-columns.eqnum-x.txt"
expect_eq "E1 in-column equation (1): number right edge = column edge" "$(awk '$1=="(1)"{printf "%.0f", $2}' "$OUT/s06-columns.eqnum-x.txt")" 190
expect_eq "E2 parent-float equation (2): number right edge = page body edge" "$(awk '$1=="(2)"{printf "%.0f", $2}' "$OUT/s06-columns.eqnum-x.txt")" 380
expect_eq "E3 equation in columns() (3): number right edge = column edge" "$(awk '$1=="(3)"{printf "%.0f", $2}' "$OUT/s06-columns.eqnum-x.txt")" 190
negative err-figure-parent-noplacement err-figure-parent-noplacement.typ "parent-scoped placement is only available for floating figures"
negative err-place-parent-nofloat err-place-parent-nofloat.typ "parent-scoped positioning is currently only available for floating placement"

echo; echo "=== S0.7 bibliography ==="
# Author order in the bibliography: the surnames, in the order they appear
# after the bibliography title.
SURNAMES="Adams Müller Ангелова Иречек Йовков Петров Щерев Ъгълов Янков"
order() { # <text file>: first appearance of each surname after the title
  python3 -I -c '
import re, sys
text = open(sys.argv[1], encoding="utf-8").read()
m = re.search(r"^(Библиография|Bibliography|Bibliografie)$", text, re.M)
text = text[m.end():].upper()
names = sys.argv[2:]
pos = sorted((text.find(n.upper()), n) for n in names if text.find(n.upper()) >= 0)
print(" ".join(n for _, n in pos))
' "$1" $SURNAMES
}
BG="Ангелова Иречек Йовков Петров Щерев Ъгълов Янков Adams Müller"
CP="Adams Müller Ангелова Иречек Йовков Петров Щерев Ъгълов Янков"
CITE="Янков Adams Щерев Йовков Иречек Ангелова Müller Ъгълов Петров"
for v in "ieee bg $CITE" "apa bg $BG" "chicago-author-date bg $BG" "iso-690-author-date bg $BG" \
         "gost-r-705-2008-numeric bg $CITE" "apa en $CP" "apa de $CP" \
         "sort-by-author.csl bg $CP" "sort-by-author-macro.csl bg $BG"; do
  set -- $v; st=$1; lg=$2; shift 2; exp="$*"
  name="s07-${st%.csl}-$lg"
  compile s07-bib.typ "$OUT/$name.pdf" --input style="$st" --input lang="$lg" || { fail "$name compile"; continue; }
  pdftotext -layout "$OUT/$name.pdf" "$OUT/$name.txt" 2>/dev/null
  expect_eq "$name bibliography order" "$(order "$OUT/$name.txt")" "$exp"
done
expect_eq "unused .bib entry is not listed and gives no diagnostic" \
  "$(grep -c 'Неизползван' "$OUT/s07-apa-bg.txt"):$(cat "$OUT/s07-apa-bg.stderr" | wc -c)" "0:0"
negative err-cite-missing err-cite-missing.typ "citation key \`nosuchkey\` is not present in the bibliography"
# Built-in style list is in the 0.15.1 docs (bibliography.style); an unknown
# name makes the compiler print nothing useful about the list, so record it:
"$TYPST" --color never compile "${FL[@]}" --diagnostic-format short --input style=no-such-style s07-bib.typ "$OUT/x.pdf" >"errors/s07-unknown-style.txt" 2>&1
echo "[exit $?]" >>"errors/s07-unknown-style.txt"

echo; echo "=== S0.8 PDF standards ==="
"$TYPST" compile --help | sed -n '/--pdf-standard/,/--ppi/p' | tee "$OUT/s08-pdf-standard-help.txt"
: >"$OUT/s08-standards.txt"
for std in default 1.4 1.5 1.6 1.7 2.0 a-1b a-1a a-2b a-2u a-2a a-3b a-3u a-3a a-4 a-4f a-4e ua-1 a-2a,ua-1 ua-1,2.0; do
  for alt in 0 1; do
    if [ "$std" = default ]; then sf=(); else sf=(--pdf-standard "$std"); fi
    o="$OUT/s08-$std-alt$alt.pdf"
    "$TYPST" --color never compile "${FL[@]}" --diagnostic-format short "${sf[@]}" --input alt=$alt s08-pdf.typ "$o" >"$OUT/s08.log" 2>&1
    rc=$?
    echo "$std alt=$alt exit=$rc $(sort -u "$OUT/s08.log" | grep -E 'error|hint' | tr '\n' ' ')" >>"$OUT/s08-standards.txt"
  done
done
"$TYPST" --color never compile "${FL[@]}" --diagnostic-format short --pdf-standard ua-1 --input alt=1 --input title=0 s08-pdf.typ "$OUT/s08-ua-1-notitle.pdf" >"$OUT/s08.log" 2>&1
echo "ua-1 alt=1 title=0 exit=$? $(sort -u "$OUT/s08.log" | grep error | tr '\n' ' ')" >>"$OUT/s08-standards.txt"
"$TYPST" --color never compile "${FL[@]}" --no-pdf-tags s08-pdf.typ "$OUT/s08-notags.pdf"
cat "$OUT/s08-standards.txt"
grep -q '^a-2b alt=0 exit=0' "$OUT/s08-standards.txt" && pass "PDF/A-2b produced without alt text" || fail "PDF/A-2b"
grep -q '^a-2a alt=0 exit=1 .*missing alt text' "$OUT/s08-standards.txt" && pass "PDF/A-2a rejects missing alt text" || fail "PDF/A-2a alt check"
grep -q '^a-2a,ua-1 alt=1 exit=0' "$OUT/s08-standards.txt" && pass "PDF/A-2a + PDF/UA-1 produced with alt text" || fail "PDF/A-2a+UA-1"
grep -q '^ua-1 alt=1 title=0 exit=1 .*missing document title' "$OUT/s08-standards.txt" && pass "PDF/UA-1 requires document title" || fail "PDF/UA-1 title"
python3 -I tools/inspect_pdf.py "$OUT/s08-default-alt0.pdf" "$OUT/s08-notags.pdf" "$OUT/s08-a-2b-alt0.pdf" \
  "$OUT/s08-a-4-alt0.pdf" "$OUT/s08-a-2a,ua-1-alt1.pdf" "$OUT/s08-ua-1-alt1.pdf" 2>&1 | tee "$OUT/s08-inspect.txt"
pdffonts "$OUT/s08-a-2b-alt0.pdf" 2>/dev/null | tee "$OUT/s08-fonts.txt"
grep -q '^s08-default-alt0.pdf: .*Marked=True StructTreeRoot=yes' "$OUT/s08-inspect.txt" && pass "default output is tagged" || fail "default tagged"
grep -q '^s08-notags.pdf: .*StructTreeRoot=no' "$OUT/s08-inspect.txt" && pass "--no-pdf-tags removes tags" || fail "no tags"
grep -q '^s08-a-2b-alt0.pdf: .*pdfaid=2B .*OutputIntents=/GTS_PDFA1' "$OUT/s08-inspect.txt" && pass "PDF/A-2b identification + output intent" || fail "a-2b xmp"
grep -q '^s08-a-2a,ua-1-alt1.pdf: .*pdfaid=2A pdfuaid=1 Marked=True StructTreeRoot=yes Lang=bg' "$OUT/s08-inspect.txt" && pass "PDF/A-2a + UA-1 identification, tags, Lang" || fail "a-2a+ua-1 xmp"
for v in verapdf veraPDF; do command -v $v >/dev/null && echo "validator found: $v"; done | tee "$OUT/s08-validator.txt"
[ -s "$OUT/s08-validator.txt" ] || echo "no PDF/A or PDF/UA validator on PATH: conformance NOT validated" | tee "$OUT/s08-validator.txt"

echo; echo "=== S0.10 running chapter title ==="
headers() { # <pdf>: "HDR p<n>: <text>|" per page
  local n p; n=$(pdfinfo "$1" 2>/dev/null | awk '/^Pages/{print $2}')
  for p in $(seq 1 "$n"); do pdftotext -f "$p" -l "$p" "$1" - 2>/dev/null | grep -o 'HDR.*|'; done | tr '\n' ' '
}
EXP_FIRST="HDR p1: Първа глава| HDR p2: Първа глава| HDR p3: Втора глава| HDR p4: Втора глава| HDR p5: Трета глава| HDR p6: Четвърта глава| HDR p7: Шеста глава с бележка| HDR p8: Шеста глава с бележка| HDR p9: Седма глава| "
for v in "first-on-page heading 0" "first-on-page heading 1" "last-before heading 0" "first-on-page meta 0"; do
  set -- $v; name="s10-$1-$2-nofn$3"
  compile s10-chapter.typ "$OUT/$name.pdf" --input rule=$1 --input src=$2 --input nofn=$3 || { fail "$name compile"; continue; }
  h=$(headers "$OUT/$name.pdf"); fn=$(pdftotext -f 7 -l 7 "$OUT/$name.pdf" - 2>/dev/null | grep -o '^[0-9]Бележка в заглавието')
  echo "$name: $h  footnote: $fn" | tee -a "$OUT/s10-headers.txt"
  case $name in
    s10-first-on-page-meta-nofn0)
      expect_eq "$name headers" "$h" "$EXP_FIRST"
      expect_eq "$name footnote in heading keeps number 1" "$fn" "1Бележка в заглавието"
      typst_checks s10-chapter.typ --input src=meta ;;
    s10-first-on-page-heading-nofn0|s10-first-on-page-heading-nofn1)
      expect_eq "$name (heading.body) footnote number consumed by the header" "$fn" "2Бележка в заглавието" ;;
    s10-last-before-heading-nofn0)
      expect_eq "$name page 5 (chapter 3 starts at the top) shows the previous chapter" \
        "$(echo "$h" | grep -o 'HDR p5: [^|]*|')" "HDR p5: Втора глава|" ;;
  esac
done

echo
FAILS=$(grep -c '^FAIL' "$CHECKS")
echo "FAILS=$FAILS" >>"$CHECKS"
cat "$CHECKS"
[ "$FAILS" -eq 0 ]
