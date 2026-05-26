BINARY ?= $(shell go env GOPATH)/bin/pomo
COMMIT := $(shell git rev-parse --short HEAD)
LDFLAGS := -s -w -X github.com/Bahaaio/pomo/build.Commit=$(COMMIT)

.PHONY: build test

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .
	@echo "Built $(BINARY) at commit $(COMMIT)"

test:
	go test ./...
