#!/usr/bin/env bash
# Builds the release archives and their checksums in dist/ (git-ignored).
# Usage: scripts/release.sh <version>, e.g. 0.1.0 or 0.1.0-rc.1, without "v".
# Needs Go, tar, and sha256sum or shasum.
set -euo pipefail
cd "$(dirname "$0")/.."

version=${1:-}
if ! [[ $version =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
	echo "usage: $0 <version>, e.g. 0.1.0 or 0.1.0-rc.1 (got \"$version\")" >&2
	exit 2
fi

dist=dist
rm -rf "$dist"
mkdir -p "$dist"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# build <os> <arch> creates the directory of one archive in $work.
build() {
	CGO_ENABLED=0 GOOS=$1 GOARCH=$2 go build -trimpath -ldflags "-s -w -X main.version=$version" \
		-o "$work/pgm_${version}_$1_$2/pgm" ./cmd/pgm
}

for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${platform%/*} arch=${platform#*/}
	build "$os" "$arch"
	name=pgm_${version}_${os}_$arch
	tar -czf "$dist/$name.tar.gz" -C "$work" "$name"
done

cd "$dist"
if command -v sha256sum >/dev/null; then
	sha256sum pgm_* >SHA256SUMS
else
	shasum -a 256 pgm_* >SHA256SUMS
fi
cat SHA256SUMS
