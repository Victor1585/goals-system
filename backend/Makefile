.PHONY: run test build lint

run:
	go run main.go

build:
	go build -o bin/server main.go

test:
	go test ./...

test-unit:
	go test ./tests/unit/...

test-integration:
	go test ./tests/integration/...

lint:
	go vet ./...
