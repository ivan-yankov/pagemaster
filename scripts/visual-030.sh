#!/usr/bin/env bash
# Visual check of backlog task 030: bibliography and citations. Writes a Bulgarian
# project to build/visual-030 and builds it with both recommended styles, then checks a
# project with citations but no {bibliography} (an error).
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-030
rm -rf "$out"
mkdir -p "$out/numeric" "$out/author-date" "$out/error"
cat >"$out/refs.bib" <<'BIB'
@book{yankov, author = {Янков, Георги}, title = {Числени методи}, publisher = {Наука}, address = {София}, year = {2001}}
@book{adams, author = {Adams, John}, title = {Numerical Analysis}, publisher = {Press}, address = {London}, year = {1999}}
@article{petrov, author = {Петров, Иван and Ангелова, Мария}, title = {Върху едно свойство на симетричните матрици с малък ранг}, journal = {Известия}, volume = {12}, number = {3}, pages = {15--27}, year = {2012}}
@book{jovkov, author = {Йовков, Йордан}, title = {Записки}, publisher = {Наука}, address = {София}, year = {2015}}
@book{irecek, author = {Иречек, Константин}, title = {История}, publisher = {Наука}, address = {София}, year = {1876}}
BIB
for style in numeric author-date; do
  cat >"$out/$style/pgm.yml" <<YML
template: article
language: bg
title: Литература и цитати
author: A. Author
content: [main.md]
bibliography: ../refs.bib
bibliography_style: iso-690-$style
output: { file: visual-030-$style.pdf }
YML
  printf 'page: a5\n' >"$out/$style/layout.yml"
  cat >"$out/$style/main.md" <<'MD'
{toc}

# Увод според [@yankov]

Един източник [@petrov] и няколко заедно [@adams; @jovkov; @irecek].

# Основна част

Отново първият [@yankov].

{bibliography}
MD
done
sed 's/visual-030-numeric/visual-030-error/' "$out/numeric/pgm.yml" >"$out/error/pgm.yml"
printf 'Text [@yankov; @adams; @petrov; @jovkov; @irecek; @yankow].\n' >"$out/error/main.md"
for style in numeric author-date; do
  bin/pgm build "$out/$style"
  echo "PDF: $out/$style/build/visual-030-$style.pdf"
done
echo "--- a wrong key and no {bibliography} (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
