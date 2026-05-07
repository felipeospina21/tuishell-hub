.PHONY: build run test

build:
	go build -o tuishell-hub .

run:
	go run .

test:
	go test ./...
