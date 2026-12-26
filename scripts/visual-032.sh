#!/usr/bin/env bash
# Visual check of backlog task 032: alphabetical index. Writes a project with two
# content files to build/visual-032 and builds it, then checks a project with an
# {index} without terms (a warning) and one with a wrong term (an error).
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-032
rm -rf "$out"
mkdir -p "$out/doc" "$out/empty" "$out/error"
cat >"$out/doc/pgm.yml" <<'YML'
template: article
language: bg
title: Азбучен указател
author: A. Author
content: [one.md, two.md]
output: { file: visual-032.pdf }
YML
cat >"$out/doc/layout.yml" <<'YML'
page: a5
YML
cat >"$out/doc/one.md" <<'MD'
{toc}

{pages format=roman start=1}

# Увод за [матрица]{.idx}

Тук са [вектор]{.idx}, [ѝ]{.idx}, [ивица]{.idx}, [йота]{.idx} и *[ядро]{.idx}*.

{pages format=arabic start=1}

# Основна част

Отново [матрица]{.idx}, после [Matrix]{.idx}, [алгебра]{.idx} и [3D модел]{.idx}.
MD
cat >"$out/doc/two.md" <<'MD'
{pagebreak}

# Втори файл

Пак [матрица]{.idx} и [вектор]{.idx}, също [Матрица]{.idx} с главна буква.

[много дълъг термин, който не се побира на един ред и затова продължава на следващия]{.idx}

{pagebreak}

{index}

::: {.columns n=2}
{index}
:::
MD
sed 's/visual-032/visual-032-empty/; s/\[one.md, two.md\]/[main.md]/' "$out/doc/pgm.yml" >"$out/empty/pgm.yml"
printf 'Text.\n\n{index}\n' >"$out/empty/main.md"
sed 's/visual-032/visual-032-error/; s/\[one.md, two.md\]/[main.md]/' "$out/doc/pgm.yml" >"$out/error/pgm.yml"
printf 'A [term]{.index} with a wrong class.\n' >"$out/error/main.md"
bin/pgm build "$out/doc"
echo "PDF: $out/doc/build/visual-032.pdf"
echo "--- {index} without terms (a warning, exit code 0)"
bin/pgm check "$out/empty"
echo "--- wrong term (must fail with exit code 1)"
code=0
bin/pgm check "$out/error" || code=$?
echo "exit code: $code"
[ "$code" -eq 1 ] || { echo "unexpected exit code" >&2; exit 1; }
