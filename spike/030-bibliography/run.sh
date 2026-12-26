#!/usr/bin/env bash
# Spike 030: citations and the bibliography (bib.typ): copies in the outline, adjacent calls,
# keys as labels, the spacing between entries, and a list that is drawn only when there are
# citations, with the number of layout passes (Typst stops after 5). Needs typst 0.15.1, jq and pdftotext. Writes out/results.txt.
set -eu
cd "$(dirname "$0")"
mkdir -p out
pdf=$(mktemp)
timings=$(mktemp)
trap 'rm -f "$pdf" "$timings"' EXIT
typst_run() { typst --color never "$1" --ignore-system-fonts --input "case=$name" --input "style=$style" "${@:2}"; }
grep -oP '^  "\K[^"]+(?=": )' bib.typ | while read -r name; do
  for style in iso-690-numeric iso-690-author-date; do
    case $name in
    outline* | *text) typst_run compile --format pdf bib.typ "$pdf"
      result=$(pdftotext -layout "$pdf" - | tr -d '\f' | grep . | tr -s ' .' | paste -sd'|') ;;
    *) result=$(typst_run eval --in bib.typ 'query(<result>).first().value' | jq -c .) ;;
    esac
    if [[ $name == carried* || $name == guarded* ]]; then
      typst_run compile --timings "$timings" --format pdf bib.typ "$pdf"
      result+=", layout passes: $(jq '[.[] | select(.ph == "B" and .name == "layout document")] | length' "$timings")"
    fi
    echo "$name, $style: $result"
  done
done >out/results.txt
