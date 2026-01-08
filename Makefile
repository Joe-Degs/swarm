.PHONY: build test test-integration test-all clean install lint fmt help

BINARY := swarm
VERSION := 0.1.0
BUILD_DIR := ./build
GO_FILES := $(shell find . -name '*.go' -type f)

build: $(BUILD_DIR)/$(BINARY)

$(BUILD_DIR)/$(BINARY): $(GO_FILES)
	@mkdir -p $(BUILD_DIR)
	go build -ldflags "-X main.version=$(VERSION)" -o $(BUILD_DIR)/$(BINARY) ./cmd/swarm

install: build
	cp $(BUILD_DIR)/$(BINARY) ~/bin/$(BINARY)

test:
	go test -v ./...

test-short:
	go test -short ./...

test-integration:
	go test -v -tags=integration ./...

test-all: test test-integration

lint:
	golangci-lint run ./...

fmt:
	gofmt -s -w .
	goimports -w .

tidy:
	go mod tidy

clean:
	rm -rf $(BUILD_DIR)
	go clean

deps:
	go mod download

check: fmt lint test

help:
	@echo "Available targets:"
	@echo "  build            - Build the swarm binary"
	@echo "  install          - Build and copy to ~/bin"
	@echo "  test             - Run unit tests"
	@echo "  test-short       - Run tests with -short flag"
	@echo "  test-integration - Run integration tests (requires tmux)"
	@echo "  test-all         - Run unit and integration tests"
	@echo "  lint             - Run golangci-lint"
	@echo "  fmt              - Format code"
	@echo "  tidy             - Run go mod tidy"
	@echo "  clean            - Remove build artifacts"
	@echo "  deps             - Download dependencies"
	@echo "  check            - Run fmt, lint, and test"
