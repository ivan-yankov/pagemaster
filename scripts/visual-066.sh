#!/usr/bin/env bash
# Manual check of backlog task 066: words wider than the line. Builds one document with
# such words in every place in scope. The project and the PDF go to build/visual-066.
# Needs the pinned Typst.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-066
rm -rf "$out"
mkdir -p "$out"

cat >"$out/pgm.yml" <<'YML'
name: wide-words
language: en
content: [main.md]
YML
url=https://example.org/$(printf 'abcdefghij%.0s' {1..11})
file=$(printf 'measured_values_%.0s' {1..7})final.csv
cat >"$out/main.md" <<MD
# Words wider than the line

Paragraph: see $url and the text goes on after it.

Inline code: open \`$file\` and the text goes on after it.

- List item: see $url and the text goes on after it.

Footnote.[^1]

[^1]: See $url for more.

| MeasuredValueMillimetres | StandardDeviation | InstrumentIdentifier | CalibrationCertificate | LaboratoryTemperature | ResponsibleOrganisation |
|---|---|---|---|---|---|
| 1.25 | 0.01 | A-1 | C-7 | 20.1 | Laboratory |

: Table caption with $url {#tbl:wide}

Normal words are not broken: a word that does not fit on the rest of its line, such as
internationalisation or incomprehensibilities, moves to the next line as a whole word.
MD
bin/pgm build "$out"
echo "open $out/build/wide-words.pdf"
