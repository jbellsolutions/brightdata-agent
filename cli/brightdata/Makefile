.PHONY: build test lint install clean

build:
	go build -o bin/brightdata-pp-cli ./cmd/brightdata-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/brightdata-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/brightdata-pp-mcp ./cmd/brightdata-pp-mcp

install-mcp:
	go install ./cmd/brightdata-pp-mcp

build-all: build build-mcp
