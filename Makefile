.PHONY: all build test vet run clean fmt check templates

GO ?= go
BIN := loveforge

all: vet test build

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/loveforge

run: build
	./$(BIN)

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	$(GO) fmt ./...

check: vet test
	$(GO) build ./...

templates:
	python3 assetsgen/generate.py

clean:
	rm -f $(BIN) $(BIN).exe
	rm -rf dist
