#!/usr/bin/env bash
# Visual check of backlog task 069: headings without numbers and headings that start
# a page, and the messages for wrong values and for a reference to such a heading.
# The projects are written to build/visual-069.
# Usage: scripts/visual-069.sh pages|errors|ref
set -euo pipefail
cd "$(dirname "$0")/.."
case "${1:-}" in
pages | errors | ref) ;;
*)
	echo "usage: $0 pages|errors|ref" >&2
	exit 2
	;;
esac
make -s build
dir=build/visual-069/$1
mkdir -p "$dir"
cat >"$dir/pgm.yml" <<YML
name: visual-069-$1
language: en
content: [main.md]
YML
cat >"$dir/layout.yml" <<'YML'
layout:
  page_start_levels: [1, 2]
  header: { center: "{chapter}" }
  footer: { center: "{page} / {pages}" }
numbering:
  heading: { enabled: false }
YML
cat >"$dir/main.md" <<'MD'
{toc}

# First chapter

Text of the first chapter. See {@app:data}.

## Section with a note[^n]

The note stands at the foot of this page.

[^n]: The note of the section heading.

### Small heading

This heading starts no page.

> ## Heading in a quote
>
> This heading starts no page either.

# Second chapter

Text of the second chapter.

{appendix}

# Data {#app:data}

Text of the appendix.

## Details

The appendix keeps its numbers.
MD
case "$1" in
errors)
	cat >"$dir/layout.yml" <<'YML'
layout:
  page_start_levels: [1, 7, 1, h2]
numbering:
  heading: { enabled: "false" }
YML
	;;
ref)
	cat >"$dir/main.md" <<'MD'
# First chapter {#sec:first}

See {@sec:first}.
MD
	;;
esac
code=0
bin/pgm build "$dir" || code=$?
echo "exit code: $code"
if [ "$code" -eq 0 ]; then
	echo "PDF: $dir/build/visual-069-$1.pdf"
fi
