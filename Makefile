.PHONY: build run test

build:
	gofmt -l -s -w .
	go build -o bin/dbadmin ./cmd/dbadmin

run:
	./bin/dbadmin -d postgres -D postgres://dbv:secret@localhost:5431/dummy_bank?sslmode=disable

test:
	go test -v -cover -short ./...
