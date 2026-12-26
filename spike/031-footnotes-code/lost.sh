#!/usr/bin/env bash
# Runs lost.typ for all n (lines before the marker) and k (lines of the note), for a block and for a
# bare paragraph. Prints the cases that fail to compile or lose the line "T".
set -u
cd "$(dirname "$0")"
one() {
  f=$(mktemp --suffix=.pdf)
  if out=$(typst --color never compile --ignore-system-fonts --input "bare=$1" --input "n=$2" --input "k=$3" $4 lost.typ "$f" 2>&1); then
    pdftotext -layout "$f" - | grep -qE '^\s*T' || echo "bare=$1 $4 n=$2 k=$3: line T is lost"
  else echo "bare=$1 $4 n=$2 k=$3: $(echo "$out" | head -1)"; fi
  rm -f "$f"
}
export -f one
for bare in no yes; do for n in $(seq 1 15); do for k in $(seq 1 24); do echo "$bare $n $k"; [ $bare = no ] && echo "$bare $n $k --no-pdf-tags"; done; done; done |
  xargs -P8 -L1 bash -c 'one "$1" "$2" "$3" "${4:-}"' _ | sort -V
