all: help

.PHONY: help
help:
	@echo "help:"
	@echo "- make gen  : regenerate SDK"
	@echo "- make test : run all tests"

go.sum: go.mod
	go mod tidy

.PHONY: codegen
codegen:
	go install github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen

.PHONY: gen
gen: codegen
	make -C services/osc gen
	make -C services/oks gen
	make -C services/oos gen

.PHONY: test
test: gen
	make -C services/osc test
	make -C services/oks test
	make -C services/oos test
	make -C services/metadata test
