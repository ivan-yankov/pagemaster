#!/usr/bin/env bash
# PDF/A check of backlog task 038. Builds a document with keep_together blocks in grid
# cells (doc 08, How blocks are drawn) and both examples with every output.pdf_standard
# value, and checks each PDF with veraPDF. Projects and reports go to build/visual-038.
# Needs the pinned Typst, and veraPDF in PATH or Docker (image verapdf/cli).
set -euo pipefail
cd "$(dirname "$0")/.."
make -s build
out=build/visual-038
rm -rf "$out"
mkdir -p "$out/keep" "$out/pdf"

cat >"$out/keep/pgm.yml" <<'YML'
template: article
language: en
title: Kept blocks
author: A. Author
content: [main.md]
YML
cat >"$out/keep/styles.yml" <<'YML'
styles:
  body: { keep_together: true }
  note:
    kind: box
    based_on: body
    border: { width: 0.5pt }
    padding: 6pt
    valign: top
    keep_together: true
YML
cat >"$out/keep/main.md" <<'MD'
{toc}

# A kept box after a heading

::: {.note}
The box stands in a grid cell.

- a point
- another point
:::

# Kept text after a heading

This paragraph stands in a grid cell.

# Columns

::: {.columns n=2}
A kept paragraph in a column.

- a kept point

> A kept quote.

::: {.note}
A kept box in a column.
:::

```go
x := 1
```

| a | b |
|---|---|
| 1 | 2 |

: A kept table {#tbl:kept}
:::
MD

# build_all <standard> builds the three documents with it.
build_all() {
	local std=$1 doc dir
	mkdir -p "$out/$std"
	for doc in keep article book; do
		dir=$out/$std/$doc
		if [ "$doc" = keep ]; then cp -r "$out/keep" "$dir"; else cp -r "examples/$doc" "$dir"; fi
		rm -rf "$dir/build"
		printf 'output: { file: %s-%s.pdf, pdf_standard: %s }\n' "$doc" "$std" "$std" >>"$dir/pgm.yml"
		bin/pgm build "$dir"
		cp "$dir/build/$doc-$std.pdf" "$out/pdf/"
	done
}

# validate <flavour> <file>... checks files of pdf/ in one run of veraPDF.
validate() (
	flavour=$1
	shift
	cd "$out/pdf"
	if command -v verapdf >/dev/null; then
		verapdf -f "$flavour" --format text "$@"
	else
		docker run --rm -v "$PWD:/data:ro" -w /data verapdf/cli:latest -f "$flavour" --format text "$@"
	fi
)

# Each standard is independent of the others, so they run at the same time.
standards=(a-2b a-2u a-3b a-3u a-4)
pids=()
for std in null "${standards[@]}"; do
	build_all "$std" &
	pids+=($!)
done
for pid in "${pids[@]}"; do wait "$pid"; done

for std in "${standards[@]}"; do
	validate "${std#a-}" "keep-$std.pdf" "article-$std.pdf" "book-$std.pdf" >"$out/$std/report.txt" 2>&1 &
done
# The plain PDF must fail; otherwise the validator checks nothing.
validate 2b keep-null.pdf >"$out/null/report.txt" 2>&1 &
wait

failed=0
for std in "${standards[@]}"; do
	cat "$out/$std/report.txt"
	[ "$(grep -c '^PASS ' "$out/$std/report.txt")" -eq 3 ] || failed=1
done
echo "control, a plain PDF checked as PDF/A-2b (must be FAIL):"
cat "$out/null/report.txt"
grep -q '^FAIL ' "$out/null/report.txt" || failed=1
cells=$(grep -c 'cell: true' "$out/a-2b/keep/build/body.typ") || true
echo "calls with a grid cell in keep: $cells"
[ "$cells" -gt 0 ] || failed=1
[ "$failed" -eq 0 ] && echo "result: OK" || echo "result: FAILED"
exit "$failed"
