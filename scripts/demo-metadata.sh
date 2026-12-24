#!/usr/bin/env bash
# Visual check of backlog task 049: title, author and keywords from pgm.yml in
# the metadata of the PDF. Builds a copy of testdata/emit/metadata in
# build/demo-metadata.
set -euo pipefail
cd "$(dirname "$0")/.."
out=build/demo-metadata
rm -rf "$out"
mkdir -p "$out"
cp -r testdata/emit/metadata/. "$out/"
go run ./cmd/pgm build "$out"
echo "PDF: $out/build/metadata.pdf"
