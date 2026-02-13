################################################################################
# Variables & Configuration
################################################################################
# cspell:ignore goreleaser

BINARY_NAME      := git-dash
MAIN_PATH        := ./cmd/git-dash/main.go

################################################################################
# PHONY Targets
################################################################################
.PHONY: help
help:
	@echo "Available actions:"
	@echo "  info             - Show build info"
	@echo "  test             - Run tests"
	@echo "  coverage         - Run tests with coverage (excludes mocks)"
	@echo "  lint             - Run linter"
	@echo "  download         - Run go mod download"
	@echo "  tidy             - Run go mod tidy"
	@echo "  generate         - Run code generation"
	@echo "  dev              - Run development server"

################################################################################
# Info
################################################################################

.PHONY: info
info:
	@echo "Binary name: $(BINARY_NAME)"
	@echo "Version: $(VERSION)"
	@echo "Go version: $$(go version)"

################################################################################
# Test Targets
################################################################################

.PHONY: test
test:
	go tool gotestsum

.PHONY: coverage
coverage:
	@echo "Running tests with coverage (excluding mock files)..."
	@go test -coverprofile=/tmp/coverage_raw.out ./... 2>&1 | grep -v "no test files"
	@grep -v "_mock.go" /tmp/coverage_raw.out > /tmp/coverage_filtered.out
	@echo ""
	@echo "Coverage Summary (excluding auto-generated mocks):"
	@go tool cover -func=/tmp/coverage_filtered.out | tail -1
	@echo ""
	@echo "Detailed coverage report saved to /tmp/coverage_filtered.out"
	@echo "View HTML report: go tool cover -html=/tmp/coverage_filtered.out"

################################################################################
# Lint & Tidy
################################################################################

.PHONY: lint
lint:
	golangci-lint run

.PHONY: download
download:
	go mod download -x

.PHONY: update
update:
	go get -u ./...

.PHONY: tidy
tidy:
	go mod tidy

################################################################################
# Code Generation
################################################################################

.PHONY: generate
	go generate ./...

################################################################################
# Development Helpers
################################################################################

.PHONY: dev
dev:
	go run $(MAIN_PATH)

################################################################################
# Default Goal
################################################################################
.DEFAULT_GOAL := help

