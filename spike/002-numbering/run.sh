#!/usr/bin/env bash
# Spike 002: numbering, counters, references, outline (question S0.2).
#
# Reproduces every result recorded in
# docs/implementation/backlog/002-spike-numbering-and-refs.md (Results).
#
# Requirements: typst 0.15.1 on PATH (or TYPST=/path/to/typst),
# pdftotext (poppler-utils).
#
# Files:
#   pm-num.typ        stand-in for the numbering part of pgm.typ
#   t1-headings.typ   item 1 (+ item 5 for headings)
#   t2-elements.typ   items 2, 3, 4, 5
# Outputs (re-created on each run):
#   out/*.pdf         compiled documents
#   out/*.txt         pdftotext -layout output, blank lines removed and runs
#                     of spaces squeezed (the evidence)
#   out/checks.txt    PASS/FAIL per expected string
set -u
cd "$(dirname "$0")"

TYPST=${TYPST:-typst}
OUT=out
rm -rf "$OUT"
mkdir -p "$OUT"

"$TYPST" --version | tee "$OUT/version.txt"
"$TYPST" --version | grep -q '^typst 0\.15\.1 ' || echo "WARNING: expected typst 0.15.1" | tee -a "$OUT/version.txt"

# build <name> <file> [--input k=v ...]
build() {
  local name=$1 file=$2; shift 2
  if ! "$TYPST" --color never compile "$@" "$file" "$OUT/$name.pdf" 2>"$OUT/$name.stderr"; then
    echo "COMPILE FAILED: $name"; cat "$OUT/$name.stderr"; return 1
  fi
  pdftotext -layout "$OUT/$name.pdf" - | grep -v '^[[:space:]]*$' \
    | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]\{2,\}/  /g' -e 's/\( \.\)\{3,\} *[^ ]*$/ .../' \
    >"$OUT/$name.txt"
}

build t1-hier     t1-headings.typ --input variant=hier
build t1-roman    t1-headings.typ --input variant=roman
build t1-roman-n  t1-headings.typ --input variant=roman-n
build t2-h1       t2-elements.typ --input eq=h1
build t2-global   t2-elements.typ --input eq=global
build t2-h1-alpha t2-elements.typ --input eq=h1 --input appx=alpha
build t2-noreset  t2-elements.typ --input eq=h1 --input appx=alpha --input noreset=1

FAILS=0
# expect <name> <fixed string>  (whole line or substring of t<name>.txt)
expect() {
  if grep -qF -- "$2" "$OUT/$1.txt"; then echo "PASS $1: $2"
  else echo "FAIL $1: $2"; FAILS=$((FAILS + 1)); fi
}
# expect_seq <name> <regex for lines> <expected joined sequence>
# (for equation lines "x=1  (1.1)" the leading "=1  " is stripped)
expect_seq() {
  local got
  got=$(grep -oE -- "$2" "$OUT/$1.txt" | sed 's/^=[0-9]*  //' | tr '\n' ' ' | sed 's/ $//')
  if [ "$got" = "$3" ]; then echo "PASS $1: sequence [$3]"
  else echo "FAIL $1: sequence expected [$3] got [$got]"; FAILS=$((FAILS + 1)); fi
}

{
echo "== Item 1: heading formats (body) =="
expect t1-hier "1. Alpha"
expect t1-hier "1.1. Alpha one"
expect t1-hier "1.1.1. Alpha one one"
expect t1-hier "1.1.2. Alpha one two"
expect t1-hier "2.1.1. Beta one one"
expect t1-roman "I. Alpha"
expect t1-roman "II. Beta"
expect t1-roman-n "2. Alpha one two"

echo "== Item 5: outline entries show heading numbers =="
expect t1-hier "1.1.1. Alpha one one ..."
expect t1-hier "2.1. Beta one ..."
expect t1-roman "II. Beta ..."
expect t2-h1-alpha "A First appendix ..."
expect t2-h1-alpha "A.1. Appendix sub ..."

echo "== Item 5: references = displayed number of target =="
expect t1-hier "a11=Section 1.1.1."
expect t1-hier "b11=Section 2.1.1."
expect t1-roman "b=Section II."
expect t1-hier "BARE: 2.1.1. / 2.1.1."
expect t2-h1 "EQREFS: Equation (1.1) Equation (1.2) Equation (1.3) Equation (2.1)"
expect t2-h1 "Equation (1.1) Equation (1.2) Equation (2.1)"
expect t2-h1 "EQBARE: (1.3) (2.1)"
expect t2-h1-alpha "EQBARE: (1.3) (B.1)"
expect t2-h1-alpha "FIGREFS: Figure 1.1 Figure 1.2 Figure 2.1 Figure A.1 Figure B.1"
expect t2-h1-alpha "TABREFS: Table 1.1 Table 2.1 Table 2.2 Table A.1"
expect t2-h1 "SCHREFS: Scheme 1.1 Scheme 2.1"
echo "-- forward refs (before the appendix) and backward refs (after it)"
expect t2-h1-alpha "FWD: appendix-h1=Appendix A appendix-h2=Section A.1. appendix-"
expect t2-h1-alpha "eq=Equation (A.1) appendix-fig=Figure A.1"
expect t2-h1-alpha "BACK: h1=Section I. h1s=Section 1.1. h2=Section II. ap2=Appendix B"

echo "== Item 2: equations =="
expect_seq t2-h1     '=[0-9]+  \([0-9A-Z.]+\)$' "(1.1) (1.2) (1.3) (2.1) (1.1) (1.2) (2.1)"
expect_seq t2-h1-alpha '=[0-9]+  \([0-9A-Z.]+\)$' "(1.1) (1.2) (1.3) (2.1) (A.1) (A.2) (B.1)"
expect_seq t2-global '=[0-9]+  \([0-9]+\)$' "(1) (2) (3) (4) (5) (6) (7)"
expect t2-global "EQBARE: (3) (7)"
echo "-- control: without the emitted counter updates Typst does NOT reset"
echo "   equation/figure counters at level-1 headings or at the appendix start"
expect_seq t2-noreset '=[0-9]+  \([0-9A-Z.]+\)$' "(1.1) (1.2) (1.3) (2.4) (A.5) (A.6) (B.7)"
expect t2-noreset "FIGREFS: Figure 1.1 Figure 1.2 Figure 2.3 Figure A.4 Figure B.5"

echo "== Item 3: appendix numbering and dependent counters =="
expect_seq t2-h1 '^Appendix [0-9]+' "Appendix 1 Appendix 2 Appendix 3"
expect_seq t2-h1-alpha '^Appendix [A-Z]' "Appendix A Appendix B Appendix C"
expect t2-h1 "1 First appendix ..."
expect t2-h1 "3 Third appendix ..."

echo "== Item 4: figure/table/scheme captions with separator '. ' =="
expect_seq t2-h1-alpha '^Figure [0-9A-Z.]+\. [A-Za-z ]+$' \
  "Figure 1.1. Fig one one Figure 1.2. Fig one two Figure 2.1. Fig two one Figure A.1. Fig appx one Figure B.1. Fig appx two"
expect_seq t2-h1-alpha '^Table [0-9A-Z.]+\. [A-Za-z ]+$' \
  "Table 1.1. Tab one one Table 2.1. Tab two one Table 2.2. Tab two two Table A.1. Tab appx one"
expect_seq t2-h1 '^Scheme [0-9.]+\. [A-Za-z ]+$' "Scheme 1.1. Sch one one Scheme 2.1. Sch two one"
expect t2-h1-alpha "Figure A.1 Fig appx one ..."

echo "== Warnings: none expected =="
for f in "$OUT"/*.stderr; do
  if [ -s "$f" ]; then echo "FAIL $(basename "$f"): $(head -1 "$f")"; FAILS=$((FAILS + 1))
  else echo "PASS $(basename "$f") empty"; fi
done
echo "FAILS=$FAILS"
} | tee "$OUT/checks.txt"
[ "$FAILS" -eq 0 ]
