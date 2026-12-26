#!/usr/bin/env bash
# Spike 031: notes near the end of a page, on title pages, in columns and in copies, and the languages of
# raw(). Needs Typst 0.15.1, jq, python3, pdftotext. Writes out/. Each part takes under a minute.
#   run.sh [1|2|3|4|5]   one question, or all
# In the results of question 1, "early" and "late" are the filler heights (pt) for which the note is on the
# page before or after its marker, "alone" those for which the next block is on a later page, "moves" those
# for which the block goes to the next page. lib/pgm.typ is assets/typst/pgm.typ with the architect's
# pm-note; make-fix.py makes lib/pgm-fix.typ from it.
set -eu
cd "$(dirname "$0")"
mkdir -p out
part=${1:-all}
par() { xargs -P8 -L1 ./one.sh "$1" | sort -V | sed 's/count=.ok.  //'; }
want() { [ "$part" = all ] || [ "$part" = "$1" ]; }
python3 make-fix.py

if want 1; then
  { # plain Typst: how the block is drawn
    for s in bare-first bare-last bare-one par-first par-mid par-last par-one single-one keep keep-single keep-carrier keep-bottom row; do
      for k in 1 3 7; do echo "subject=$s note=$k"; done; done
    for n in par bare one keep; do echo "subject=head next=$n"; echo "subject=head-single next=$n"
      for r in 18 33 51; do echo "subject=head-reserve reserve=$r next=$n"; echo "subject=head2-reserve reserve=$r next=$n"; done; done
    echo "subject=head-next next=carry"; echo "subject=head-next next=carry-bare"
  } | par sweep.typ > out/1-plain.txt
  { # the library, as it is and with the changes
    for l in pgm pgm-fix; do
      for k in 1 4 8; do for s in p-one p-first p-last p-offset item head head-head figure box table; do echo "lib=lib/$l.typ subject=$s note=$k"; done; done
      for n in p3 item figure note-too; do echo "lib=lib/$l.typ from=540 subject=head next=$n"; done
      for s in p-first; do echo "lib=lib/$l.typ subject=$s costs=0"; done
      for c in page div div-last; do for s in p-one p-first p-last head figure; do echo "lib=lib/$l.typ columns=$c subject=$s"; done; done
    done
  } | par lib-sweep.typ > out/1-library.txt
  # a heading without a note, then a block with one
  for r in "lib=lib/pgm.typ" "lib=lib/pgm-fix.typ" "lib=lib/pgm-fix.typ repair=block" "lib=lib/pgm-fix.typ repair=reserve"; do
    for k in 1 4; do for n in note note4 note-line2 figure-note; do echo "$r from=540 subject=head-plain next=$n note=$k"; done; done
  done | par lib-sweep.typ > out/1-after-heading.txt
  # the same positions of blocks without notes, before and after the changes
  for l in pgm pgm-fix; do typst eval --ignore-system-fonts --input lib=lib/$l.typ --in same.typ 'query(<result>).first().value' | jq -r . > "out/1-same-$l.txt"; done
  if cmp out/1-same-pgm.txt out/1-same-pgm-fix.txt; then echo "$(wc -l < out/1-same-pgm.txt) positions, all equal"; else echo different; fi > out/1-same.txt
  rm out/1-same-pgm.txt out/1-same-pgm-fix.txt
  # long notes in the middle of a paragraph
  ./lost.sh > out/1-lost-plain.txt
  ./lib-lost.sh > out/1-lost-library.txt
fi
if want 2; then
  for v in top center bottom; do for w in full 1fr fr-spacing measured 'measured\ bare' 'measured\ in\ layout'; do for n in 1 2; do
    echo "way=$w valign=$v notes=$n"; done; done; done | par title.typ > out/2-plain.txt
  for v in top center bottom; do for o in "lib=lib/pgm.typ" "lib=lib/pgm-fix.typ" "lib=lib/pgm-fix.typ notes=2" "lib=lib/pgm-fix.typ wrapped=yes"; do
    echo "$o valign=$v"; done; done | par lib-title.typ > out/2-library.txt
fi
if want 3; then
  grep -oP '^  "\K[^"]+(?=": )' columns.typ | while read -r c; do ./one.sh columns.typ "case=$c"; done | sed 's/  notes=/\n   notes=/;s/: markers=/\n   markers=/' > out/3-columns.txt
fi
if want 4; then
  typst compile --ignore-system-fonts --input lib=lib/pgm.typ copies.typ out/4-copies.pdf
  for p in 1 2 3 4 5 6; do pdftotext -f $p -l $p -layout out/4-copies.pdf - | grep -E "PAR|HEAD|CAP|LAST|Heading|Second|First|Text|Table|Figure|End|After|^ *H" | sed "s/^/page $p: /; s/\( \.\)\{4,\}/ .../"; done > out/4-copies.txt
fi
if want 5; then
  python3 languages.py "$(readlink -f "$(command -v typst)")" > out/5-all.tsv
  awk -F'\t' '$2 == "shown" { print $1 }' out/5-all.tsv > out/languages.txt
  awk -F'\t' '$2 == "hidden" { print $1 }' out/5-all.tsv > out/languages-hidden.txt
  for f in out/languages.txt out/languages-hidden.txt names-rejected.txt names-case.txt; do
    typst eval --ignore-system-fonts --input "names=$f" --in languages.typ 'query(<result>).first().value' | jq -r . > out/5-verdict.tsv
    echo "$f: $(cut -f2 out/5-verdict.tsv | sort | uniq -c | tr -s ' \n' ' ')"
    grep -P '\tparts' out/5-verdict.tsv | cut -f1 | paste -sd, | sed 's/^/   known, nothing to colour in the probe: /;/: $/d'
  done > out/5-check.txt
  rm out/5-verdict.tsv
  typst compile --ignore-system-fonts languages-sample.typ out/languages-sample.png
fi
