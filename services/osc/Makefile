all: help

.PHONY: help
help:
	@echo "help:"
	@echo "- make gen  : regenerate SDK"
	@echo "- make test : run all tests"

go.sum: go.mod
	go mod tidy

tmpl_srcs:=$(wildcard ../../templates/*.tmpl)
client.gen.go: $(tmpl_srcs) api.yaml cfg.yaml patch.yaml generate.go go.sum
	go generate ./...

.PHONY: gen
gen: client.gen.go
	go mod tidy
ifdef OAPI_VERSION
	sed -i 's/Version = "[^"]\+"/Version = "$(OAPI_VERSION)"/' version.go
endif

.PHONY: test
test:
	go test -v ./...
