#!/usr/bin/env bash
# Manual check of backlog task 067: the installed fonts. Creates an article that uses only the
# fonts of the project (and those embedded in Typst), with text in every installed style, and
# builds it. The project and the PDF go to build/visual-067. Needs the pinned Typst.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-067
rm -rf "$out"

bin/pgm init article "$out" --name fonts-check
conf=$(sed 's/^fonts: .*/fonts: { paths: [fonts], ignore_system: true }/' "$out/pgm.yml")
printf '%s\n' "$conf" >"$out/pgm.yml"
grep -q 'ignore_system: true' "$out/pgm.yml"
cat >"$out/article.md" <<'MD'
# Installed fonts

Noto Serif: regular Жълтата дюля, **bold Жълтата дюля**, *italic Жълтата дюля*, ***bold italic Жълтата дюля***.

```
DejaVu Sans Mono: 0O 1lI {} [] Жълтата дюля
```
MD
bin/pgm build "$out"
bin/pgm fonts "$out"
echo "open $out/build/fonts-check.pdf"
