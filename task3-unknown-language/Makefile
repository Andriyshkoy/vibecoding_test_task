GO ?= go
SQLC ?= sqlc
GOLANGCI_LINT ?= golangci-lint

.PHONY: build test lint run fmt generate

build:
	$(GO) build ./...

test:
	$(GO) test ./...

lint:
	$(GOLANGCI_LINT) run

fmt:
	$(GO) fmt ./...

run:
	$(GO) run ./cmd/app

generate:
	$(SQLC) generate
