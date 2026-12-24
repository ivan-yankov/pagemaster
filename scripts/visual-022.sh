#!/usr/bin/env bash
# Visual check of backlog task 022: two projects that build to a PDF (plain
# text, and inline emphasis of task 052) and one that must fail with an error at
# the right line of main.md.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/022
for p in ok format; do
  bin/pgm build "$dir/$p"
  echo "PDF:   $dir/$p/build/visual-022-$p.pdf"
  echo "Typst: $dir/$p/build/body.typ"
done
echo "--- error (must fail with exit code 1)"
code=0
bin/pgm build "$dir/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
