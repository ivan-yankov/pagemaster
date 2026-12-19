#!/usr/bin/env bash
# Spike 001: Typst environment, fonts, Bulgarian letter forms, diagnostics.
#
# Reproduces every result recorded in
# docs/implementation/backlog/001-spike-typst-environment.md (Results).
#
# Requirements (Linux): typst 0.15.1 on PATH (or TYPST=/path/to/typst),
# fc-list/fc-match (fontconfig), pdffonts/pdftotext (poppler-utils),
# python3 with fontTools (only for the GSUB/locl inspection step).
#
# Outputs:
#   out/                 generated PDFs, PNGs and logs (re-created on each run)
#   errors/*.human.txt   Typst error output, --diagnostic-format human
#   errors/*.short.txt   Typst error output, --diagnostic-format short
set -u
cd "$(dirname "$0")"

TYPST=${TYPST:-typst}
PINNED="0.15.1"
OUT=out
rm -rf "$OUT"
mkdir -p "$OUT" errors

# Run a command, echo it, its combined output and exit code (into a log file).
run() {
  local log=$1; shift
  {
    echo "\$ $*"
    "$@" 2>&1
    echo "[exit $?]"
    echo
  } >>"$log"
}

section() { echo; echo "=== $* ==="; }

# ---------------------------------------------------------------------------
section "1. Version"
# ---------------------------------------------------------------------------
"$TYPST" --version | tee "$OUT/version.txt"
if ! "$TYPST" --version | grep -q "^typst $PINNED "; then
  echo "WARNING: expected typst $PINNED" | tee -a "$OUT/version.txt"
fi
sha256sum "$(command -v "$TYPST")" | tee -a "$OUT/version.txt"
"$TYPST" compile --help >"$OUT/compile-help.txt"
"$TYPST" fonts --help >"$OUT/fonts-help.txt"
grep -E -- '--(root|font-path|ignore-system-fonts|ignore-embedded-fonts|pdf-standard|diagnostic-format)( |$)' \
  "$OUT/compile-help.txt" | tee "$OUT/flags.txt"

# ---------------------------------------------------------------------------
section "2. Font discovery: --font-path, --ignore-system-fonts"
# ---------------------------------------------------------------------------
# Two project-like font directories, each with one font file copied from the
# system. With --ignore-system-fonts these fonts are reachable only through
# --font-path.
mkdir -p "$OUT/fonts-a" "$OUT/fonts-b"
cp "$(fc-match -f '%{file}' 'DejaVu Serif:style=Book')" "$OUT/fonts-a/"
cp "$(fc-match -f '%{file}' 'Ubuntu:style=Regular')" "$OUT/fonts-b/" 2>/dev/null \
  || echo "note: Ubuntu font not installed; fonts-b stays empty"

L="$OUT/fonts.log"
: >"$L"
"$TYPST" fonts | wc -l | sed 's/^/families found with system+embedded fonts: /' >>"$L"
run "$L" "$TYPST" fonts --ignore-system-fonts
run "$L" "$TYPST" fonts --ignore-system-fonts --ignore-embedded-fonts
run "$L" "$TYPST" fonts --ignore-system-fonts --ignore-embedded-fonts --font-path "$OUT/fonts-a" --font-path "$OUT/fonts-b"
run "$L" "$TYPST" fonts --ignore-system-fonts --ignore-embedded-fonts --font-path "$OUT/fonts-a:$OUT/fonts-b"
run "$L" env TYPST_FONT_PATHS="$OUT/fonts-b" "$TYPST" fonts --ignore-system-fonts --ignore-embedded-fonts --variants
cat "$L"

L="$OUT/font-path-compile.log"
: >"$L"
for case in system a a-noemb none; do
  case $case in
    system) args=() ;;
    a)      args=(--ignore-system-fonts --font-path "$OUT/fonts-a") ;;
    a-noemb) args=(--ignore-system-fonts --ignore-embedded-fonts --font-path "$OUT/fonts-a") ;;
    none)   args=(--ignore-system-fonts --ignore-embedded-fonts) ;;
  esac
  run "$L" "$TYPST" compile --diagnostic-format short "${args[@]}" font-path.typ "$OUT/fp-$case.pdf"
  run "$L" pdffonts "$OUT/fp-$case.pdf"
  run "$L" pdftotext -layout "$OUT/fp-$case.pdf" -
done
cat "$L"

# ---------------------------------------------------------------------------
section "3. Bulgarian text with lang: bg"
# ---------------------------------------------------------------------------
L="$OUT/bg.log"
: >"$L"
# Main sample: Libertinus Serif (Typst's default text font, embedded in the
# binary, so the result is identical on every machine with typst 0.15.1).
run "$L" "$TYPST" compile --ignore-system-fonts --input "font=Libertinus Serif" --input lang=bg bg-letters.typ "$OUT/bg-letters.pdf"
run "$L" "$TYPST" compile --ignore-system-fonts --input "font=Libertinus Serif" --input lang=bg --format png bg-letters.typ "$OUT/bg-letters.png"
run "$L" pdffonts "$OUT/bg-letters.pdf"
run "$L" pdftotext -layout "$OUT/bg-letters.pdf" -
# PDF standard flag check.
run "$L" "$TYPST" compile --pdf-standard a-2b bg-letters.typ "$OUT/bg-letters-a2b.pdf"
# Visual comparison lang ru vs lang bg, many fonts, one PNG.
run "$L" "$TYPST" compile --format png --ppi 110 bg-compare.typ "$OUT/bg-compare.png"
run "$L" "$TYPST" compile bg-compare.typ "$OUT/bg-compare.pdf"
run "$L" pdffonts "$OUT/bg-compare.pdf"
cat "$L"

# Byte comparison: does lang "bg" change any glyph? (bare=1 drops the caption)
C="$OUT/locl-compare.txt"
echo "font | png(lang=bg) == png(lang=ru)?" >"$C"
for f in "New Computer Modern" "Libertinus Serif" "Ubuntu" "FreeSerif" \
         "DejaVu Serif" "DejaVu Sans" "Liberation Serif" "Noto Sans Mono" "C059"; do
  for l in bg ru; do
    "$TYPST" compile --input "font=$f" --input lang=$l --input bare=1 \
      --format png bg-letters.typ "$OUT/cmp-$l.png" 2>/dev/null
  done
  if cmp -s "$OUT/cmp-bg.png" "$OUT/cmp-ru.png"; then r="same (no visible locl effect)"; else r="DIFFERENT (lang bg changes glyphs)"; fi
  echo "$f | $r" >>"$C"
done
rm -f "$OUT"/cmp-*.png
cat "$C"

# GSUB inspection of installed Cyrillic fonts: is there a cyrl/BGR language
# system with a locl feature?
if python3 -c 'import fontTools' 2>/dev/null; then
  fc-list :lang=bg file | sed 's/: *$//' | grep -E '\.(ttf|otf|ttc)$' | grep -v CJK | sort -u \
    | xargs python3 -I tools/locl_check.py >"$OUT/locl-gsub.txt"
  grep -E 'BGR=True' "$OUT/locl-gsub.txt" || echo "no installed font has a cyrl/BGR language system"
else
  echo "fontTools not available; skipping GSUB inspection"
fi

# ---------------------------------------------------------------------------
section "4. Diagnostics"
# ---------------------------------------------------------------------------
# --root is errors/src, so paths in messages are relative to the cwd
# (spike/001-environment) and include/read outside errors/src is rejected.
for f in errors/src/err-*.typ; do
  b=$(basename "$f" .typ)
  for fmt in human short; do
    {
      echo "\$ typst compile --root errors/src --diagnostic-format $fmt $f out/$b.pdf"
      "$TYPST" compile --root errors/src --diagnostic-format "$fmt" "$f" "$OUT/$b.pdf" 2>&1
      echo "[exit $?]"
    } >"errors/$b.$fmt.txt"
  done
done
# Errors and warnings that are not tied to a source span, and CLI misuse.
for fmt in human short; do
  {
    echo "\$ typst compile --diagnostic-format $fmt --pdf-standard ua-1 bg-letters.typ out/ua.pdf"
    "$TYPST" compile --diagnostic-format "$fmt" --pdf-standard ua-1 bg-letters.typ "$OUT/ua.pdf" 2>&1
    echo "[exit $?]"
  } >"errors/err-no-span.$fmt.txt"
  {
    echo "\$ typst compile --diagnostic-format $fmt font-path.typ out/warn.pdf"
    "$TYPST" compile --diagnostic-format "$fmt" font-path.typ "$OUT/warn.pdf" 2>&1
    echo "[exit $?]"
  } >"errors/warn-unknown-font.$fmt.txt"
done
{
  echo "\$ typst compile --root errors/src bg-letters.typ out/x.pdf"
  "$TYPST" compile --root errors/src bg-letters.typ "$OUT/x.pdf" 2>&1
  echo "[exit $?]"
  echo "\$ typst compile --pdf-standard x bg-letters.typ out/x.pdf"
  "$TYPST" compile --pdf-standard x bg-letters.typ "$OUT/x.pdf" 2>&1
  echo "[exit $?]"
} >errors/err-cli.txt

# Column convention: 0-based count of Unicode scalar values from line start.
C="$OUT/columns.txt"
: >"$C"
mkdir -p "$OUT/col"
printf '#foo\n'                    >"$OUT/col/c1-start.typ"
printf 'abc #foo\n'                >"$OUT/col/c2-ascii.typ"
printf 'жжж #foo\n'                >"$OUT/col/c3-cyrillic.typ"
printf '\tx #foo\n'                >"$OUT/col/c4-tab.typ"
printf 'e\xcc\x88e\xcc\x88 #foo\n' >"$OUT/col/c5-combining.typ"
printf '\xf0\x9f\x91\xa8\xe2\x80\x8d\xf0\x9f\x91\xa9 #foo\n' >"$OUT/col/c6-zwj-emoji.typ"
for f in "$OUT"/col/*.typ; do
  "$TYPST" compile --diagnostic-format short "$f" "$OUT/col/x.pdf" >>"$C" 2>&1
done
cat "$C"

# Colour: global flag before the subcommand. "never" must give plain text
# even when stderr is a terminal.
if "$TYPST" --color never compile errors/src/err-syntax.typ "$OUT/x.pdf" 2>&1 | grep -q $'\e'; then
  echo "--color never: output contains ANSI escapes"
else
  echo "--color never: plain text (no ANSI escapes)"
fi
"$TYPST" --color always compile errors/src/err-syntax.typ "$OUT/x.pdf" 2>&1 | cat -v | head -2

# Scrub machine-specific absolute paths from the saved captures, so that they
# can be committed and used as golden test inputs. Real Typst output prints
# absolute paths (e.g. "file not found (searched at /abs/path)"); a parser
# must accept any path there.
section "5. Scrub absolute paths"
for f in errors/*.txt "$OUT"/*.txt "$OUT"/*.log; do
  [ -f "$f" ] || continue
  sed -i -e "s#$PWD#<spike-dir>#g" -e "s#$HOME#~#g" "$f"
done
grep -l "$HOME" errors/*.txt "$OUT"/*.txt "$OUT"/*.log && echo "WARNING: absolute paths remain" || echo "no absolute paths remain"

section "done"
ls errors/*.txt
