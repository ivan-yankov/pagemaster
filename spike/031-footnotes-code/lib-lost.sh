#!/usr/bin/env bash
# Runs lib-lost.typ: n lines before the marker, a note of k lines; prints totals for each library.
set -u
cd "$(dirname "$0")"
one() {
  f=$(mktemp --suffix=.pdf)
  if out=$(typst --color never compile --ignore-system-fonts --input "lib=$1" --input "n=$2" --input "k=$3" lib-lost.typ "$f" 2>&1); then
    [ "$(pdftotext "$f" - | grep -c MARKER)" = 1 ] && echo "$1: ok" || echo "$1: line lost"
  else echo "$1: $(echo "$out" | grep ^error | head -1) [n=$2 k=$3]"; fi
  rm -f "$f"
}
export -f one
for l in lib/pgm.typ lib/pgm-fix.typ; do for n in $(seq 5 4 45); do for k in $(seq 40 1 130); do echo "$l $n $k"; done; done; done |
  xargs -P8 -L1 bash -c 'one "$@"' _ | sort -V | sed 's|(occurred at [^)]*)||' | awk '{ i = index($0, " ["); k = i ? substr($0, 1, i - 1) : $0; n[k]++; if (i) c[k] = c[k] substr($0, i) } END { for (k in n) print n[k], k, c[k] }' | sort -k2
