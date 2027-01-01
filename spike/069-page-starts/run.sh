#!/usr/bin/env bash
# Spike 069: a heading with a footnote directly after and directly before a page break, and the
# reserve below it (docs/design/08-typst-backend.md, How blocks are drawn). Needs Typst 0.15.1 and jq.
# Writes out/results.txt. The numbers are filler heights in pt: "moves", the block with the marker
# goes to the next page; "early" and "late", the note starts on the page before or after its marker;
# "split", the note goes on on the next page; "extra-page", there is a page with only the rest of a
# note between the block and the text after the break.
set -eu
cd "$(dirname "$0")"
mkdir -p out
for subject in "after" "before, reserve" "before, no reserve" "before, plain sticky block" "before, paragraph"; do
  for note in 1 4 8; do
    echo "$subject, note of $note lines: $(typst --color never eval --ignore-system-fonts --input "subject=$subject" \
      --input "note=$note" --in sweep.typ 'query(<result>).first().value' | jq -r 'to_entries | map("\(.key)=[\(.value)]") | join("  ")')"
  done
done | tee out/results.txt
