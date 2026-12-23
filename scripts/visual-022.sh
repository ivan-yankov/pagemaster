#!/usr/bin/env bash
# Visual check of backlog task 022: one project that builds to a PDF and two
# that must fail with an error at the right line of main.md.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
dir=testdata/visual/022
bin/pgm build "$dir/ok"
echo "PDF:   $dir/ok/build/visual-022-ok.pdf"
echo "Typst: $dir/ok/build/body.typ"
for p in format error; do
  echo "--- $p (must fail with exit code 1)"
  code=0
  bin/pgm build "$dir/$p" || code=$?
  echo "exit code: $code"
  [ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
done
