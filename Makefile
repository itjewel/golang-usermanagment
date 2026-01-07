.PHONY: build run seed test clean install dev

build:
	go build -o bin/user-management main.go

run:
	go run main.go rest

seed:
	go run main.go seed

test:
	go test ./...

clean:
	rm -rf bin/ users.db

install:
	go mod tidy
	go mod download

dev:
	go run main.go rest