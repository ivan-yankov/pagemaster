.PHONY: build test vet golden-update release

VERSION ?= dev

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pgm ./cmd/pgm

test:
	go test ./...

vet:
	go vet ./...

# Only the packages whose tests define -update; the others fail on it.
golden-update:
	go test ./internal/cli ./internal/emit ./internal/fonts ./internal/md -update

# Archives and checksums in dist/, e.g. make release VERSION=0.1.0
release:
	scripts/release.sh "$(VERSION)"
