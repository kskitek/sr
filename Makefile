.PHONY: build test lint clean help

BINARY_NAME=sr

## help: prints this help message
help:
	@echo "Choose a command run make <command>"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' |  sed -e 's/^/ /'

## build: build the binary
build:
	go build -o $(BINARY_NAME)

# test: run the tests
test:
	@echo "these are not the droids you are looking fo"

## lint: Run linter
lint:
	golangci-lint run
