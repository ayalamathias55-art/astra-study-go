.PHONY: fmt vet test lint vuln build run

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test -race -cover ./...

lint:
	golangci-lint run ./...

vuln:
	govulncheck ./...

build:
	CGO_ENABLED=0 go build -o bin/app ./cmd/app

run:
	go run ./cmd/app
