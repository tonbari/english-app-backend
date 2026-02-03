.PHONY: run build migrate

run:
	go run cmd/api/main.go

build:
	go build -o bin/api cmd/api/main.go

dev:
	air

test:
	go test ./...
