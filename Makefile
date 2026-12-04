.PHONY: build tidy lint test vuln

build:
	go build -o bin/asec ./cmd/asec

tidy:
	go mod tidy
	go fix ./...
	golangci-lint fmt

lint:
	golangci-lint run ./...

test:
	go test -race ./...

vuln:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...
