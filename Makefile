# typecat Makefile
# Works with GNU make on Linux, macOS and Windows (Git Bash, MSYS2 or cmd).

BINARY_NAME := typecat
BUILD_DIR   := bin

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
LDFLAGS := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

ifeq ($(OS),Windows_NT)
	BINARY := $(BUILD_DIR)/$(BINARY_NAME).exe
	RMDIR  = if exist $(1) rmdir /s /q $(1)
else
	BINARY := $(BUILD_DIR)/$(BINARY_NAME)
	RMDIR  = rm -rf $(1)
endif

.DEFAULT_GOAL := build
.PHONY: all build run install test cover lint fmt vet tidy check release-snapshot clean help

all: check build ## Run all checks, then build

build: ## Build the binary into ./bin
	go build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

run: build ## Build and run; pass the file with FILE=path/to/file
	$(BINARY) $(FILE)

install: ## Install the binary to $GOPATH/bin
	go install -trimpath -ldflags "$(LDFLAGS)" .

test: ## Run the tests with the race detector
	go test -race ./...

cover: ## Run the tests and write a coverage report to coverage.out
	go test -race -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint: ## Run golangci-lint (https://golangci-lint.run)
	golangci-lint run

fmt: ## Format the code
	gofmt -s -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Tidy go.mod and go.sum
	go mod tidy

check: vet lint test ## Run vet, lint and tests (what CI runs)

release-snapshot: ## Build a local release with GoReleaser, without publishing
	goreleaser release --snapshot --clean

clean: ## Remove build output
	$(call RMDIR,$(BUILD_DIR))
	$(call RMDIR,dist)

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*## ' Makefile | awk 'BEGIN {FS = ":.*## "}; {printf "  %-18s %s\n", $$1, $$2}'
