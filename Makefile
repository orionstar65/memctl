.PHONY: build test lint install clean

BINARY_NAME := memctl
CMD := ./cmd/memctl

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -ldflags "-X main.version=$(VERSION) -X main.commit=$(COMMIT) -X main.buildDate=$(DATE)"

build:
	go build $(LDFLAGS) -o bin/$(BINARY_NAME) $(CMD)

test:
	go test ./...

lint:
	go vet ./...
	@test -z "$$(gofmt -l $$(find . -name '*.go' -not -path './.beads/*'))" || (echo "gofmt needed on:" && gofmt -l $$(find . -name '*.go' -not -path './.beads/*') && exit 1)

install:
	go install $(LDFLAGS) $(CMD)

clean:
	rm -rf bin/
