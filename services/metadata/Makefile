all: help

.PHONY: help
help:
	@echo "help:"
	@echo "- make test : run all tests"

go.sum: go.mod
	go mod tidy

.PHONY: test
test:
	go test -v ./...
