#!/usr/bin/env bash
# Spike 066: break only the words that are wider than the line. Needs Typst 0.15.1, Go, jq, python3 with
# pikepdf, pdftotext, pdftoppm. Writes out/. "time" takes some minutes, "tests" two.
#   run.sh [places|own|methods|columns|same|separators|time|tests]   one part, or all but tests
# Parts can run at the same time, but "time" gives wrong numbers next to other work.
# "Before" is the repository at the commit before the task, taken from the git history: its library, its
# examples, its tests, and the pgm built from it. lib/break.typ is the method. make-fix.py makes
# lib/pgm-fix.typ from the old library with it, and lib/pgm-more.typ, which also has it in the places that
# are not in scope. The projects are built by the old pgm in a temporary directory; one.sh then compiles
# them again with another library.
#
# This is the prototype of step 1, not the final code. assets/typst/pgm.typ differs from it: quotation
# marks, nested columns, references and citations, addresses with formulas, four unnamed functions of
# Typst instead of three, and citations are measured. Docs 03 and 08 describe the final code.
set -eu
cd "$(dirname "$0")"
mkdir -p out
part=${1:-all}
want() { [ "$part" = "$1" ] || { [ "$part" = all ] && [ "$1" != tests ]; }; }
values() { typst eval --in "$1" 'query(<result>).map(x => x.value).flatten().join("\n")' | jq -r .; }
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
before=bedbb98 # T065, the last commit before the task
src=$work/src
mkdir "$src"
git -C ../.. archive -o "$work/src.tar" "$before"
tar -xf "$work/src.tar" -C "$src"
python3 make-fix.py "$src/assets/typst/pgm.typ"
pgm=$work/pgm
(cd "$src" && go build -o "$pgm" ./cmd/pgm)

if want places; then
  python3 places.py "$pgm" "$work" > out/places.txt
  cp "$work/after.pdf" out/places.pdf
  python3 -W ignore tags.py "$work" 2>/dev/null > out/tags.txt
  for s in a-2b a-2u a-3b a-3u a-4; do
    (cd "$work/places" && typst compile --root . --pdf-standard $s build/main.typ "$work/x.pdf") && echo "$s: accepted by Typst"
  done > out/standards.txt
  python3 places.py "$pgm" "$work" lib/pgm-more.typ | grep -E "^(place|-|header)" > out/not-in-scope.txt
fi
if want own; then values own-breaks.typ > out/own-breaks.txt; fi
if want methods; then
  typst compile methods.typ "$work/methods.pdf"
  for i in 1 2 3 4 5; do echo "== $(echo plain always show layout pm-fit | cut -d' ' -f$i)"; pdftotext -f $i -l $i -layout "$work/methods.pdf" - | grep -v '^\f*$'; done > out/methods.txt
  values methods.typ > out/methods-notes.txt
  { echo "width of the line minus that of the word: lines with plain Typst > lines with pm-fit, * if pm-fit changed the text"; values edge.typ; } > out/edge.txt
fi
if want columns; then python3 columns.py "$pgm" "$work" > out/columns.txt; fi
if want same; then python3 same.py "$pgm" "$work" "$src" > out/same.txt; fi
if want separators; then
  typst eval --in separators.typ 'query(<result>).map(x => x.value)' | jq -c '.[]' > out/separators.txt
  typst compile separators.typ "$work/separators.pdf"
  pdftotext -raw "$work/separators.pdf" - | sed 's/\xe2\x80\x8b/<200B>/g; s/\xc2\xad/<AD>/g' >> out/separators.txt
fi
if want time; then python3 -W ignore time.py "$pgm" "$work" "$src" 2>/dev/null > out/time.txt; fi
if want tests; then
  cp lib/pgm-fix.typ "$src/assets/typst/pgm.typ"
  (cd "$src" && go test -count=1 ./... 2>&1 || true) > out/tests.txt
fi
