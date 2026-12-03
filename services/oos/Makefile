all: help

.PHONY: help
help:
	@echo "help:"
	@echo "- make gen  : regenerate SDK"
	@echo "- make test : run all tests"

go.sum: go.mod
	go mod tidy

.PHONY: gen
gen:
	go mod tidy

.PHONY: test
test:
	go test -v ./...
