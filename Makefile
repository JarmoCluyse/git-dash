#--------- Variables -----------------
BINARY_NAME=git-dash
#-------------------------------------

## dev: start project
.PHONY: dev 
dev: 
	go run ./cmd/main.go

## test: Run tests
.PHONY: test 
test:
	go tool gotestsum ./...

## tidy: Download dependencies
.PHONY: tidy 
tidy:
	go mod tidy

## fmt: Format Go code
.PHONY: fmt 
fmt:
	go fmt ./...

## vet: Run go vet
.PHONY: vet 
vet:
	go vet ./...

## check: Run all checks (fmt, vet, test)
.PHONY: check 
check: fmt vet test

## help: Show this help message
.PHONY: help 
help:
	@echo "Available targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'

.DEFAULT_GOAL := help
