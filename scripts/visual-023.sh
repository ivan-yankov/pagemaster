#!/usr/bin/env bash
# Visual check of backlog task 023: spacing and text styles. Builds copies of
# testdata/visual/023 in build/visual-023, so that Noto Serif can be linked in
# when it is not a system font. Override its place with PGM_TEST_NOTO_SERIF_DIR.
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
src=testdata/visual/023
out=build/visual-023
rm -rf "$out"
mkdir -p "$out"
cp -r "$src/default" "$src/styles" "$src/zero-gap" "$out/"
# The same document with the old line gap, to compare with the default.
cp -r "$src/default" "$out/line-gap-0.19"
sed -i.bak 's/visual-023-default/visual-023-line-gap-0.19/' "$out/line-gap-0.19/pgm.yml"
printf 'styles:\n  body: { line_gap: 0.19em }\n' >"$out/line-gap-0.19/styles.yml"
noto=""
for dir in "${PGM_TEST_NOTO_SERIF_DIR:-}" /usr/share/fonts/truetype/noto \
  /snap/kf6-core24/current/usr/share/fonts/truetype/noto; do
  if [ -n "$dir" ] && [ -f "$dir/NotoSerif-Regular.ttf" ]; then noto=$dir; break; fi
done
[ -n "$noto" ] || echo "Noto Serif not found: the PDFs use a fallback font" >&2
for name in default line-gap-0.19 styles zero-gap; do
  if [ -n "$noto" ]; then
    mkdir -p "$out/$name/fonts"
    for f in Regular Bold Italic BoldItalic; do ln -s "$noto/NotoSerif-$f.ttf" "$out/$name/fonts/"; done
  fi
  bin/pgm build "$out/$name"
  echo "PDF: $out/$name/build/visual-023-$name.pdf"
done
