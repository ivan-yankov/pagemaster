.PHONY: build test vet golden-update

VERSION ?= dev

build:
	go build -ldflags "-X main.version=$(VERSION)" -o bin/pgm ./cmd/pgm

test:
	go test ./...

vet:
	go vet ./...

golden-update:
	go test ./... -update
