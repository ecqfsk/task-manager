.PHONY: help build run test clean

help:
	@echo "Task Manager API - Commands"
	@echo ""
	@echo "make build       - Build the project"
	@echo "make run         - Run the API"
	@echo "make test        - Run tests"
	@echo "make clean       - Clean build artifacts"
	@echo "make deps        - Download dependencies"

build:
	go build -o task-manager .

run:
	go run main.go

test:
	go test -v ./...

clean:
	rm -f task-manager
	go clean

deps:
	go mod download
	go mod tidy
