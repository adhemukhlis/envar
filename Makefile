.PHONY: dev start encrypt build format fix lint tidy upgrade 

dev:
	go run cmd/server/main.go

start:
	./bin/server

encrypt:
	./bin/server enc

build:
	go build -ldflags "-s -w" -o bin/server cmd/server/main.go
	go build -ldflags "-s -w" -o bin/envar-cli cmd/cli/main.go

format:
	golangci-lint fmt

fix:
	golangci-lint run --fix

lint:
	golangci-lint run

tidy:
	go mod tidy

upgrade:
	rm go.sum && go get -u ./... && go mod tidy