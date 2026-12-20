.DEFAULT_GOAL := help

ARTIFACT_NAME := external-dns-provider-adguard
TESTPARALLELISM := 4
WORKING_DIR := $(shell pwd)

.PHONY: help lint fix test coverage check build clean

help: ## Show available targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-10s %s\n", $$1, $$2}'

lint: ## Run golangci-lint and go vet
	golangci-lint run -c .golangci.yml
	go vet ./...

fix: ## Format Go files with golangci-lint
	golangci-lint fmt -c .golangci.yml

test: ## Run unit tests with race detector and coverage
	go test -v -race -tags=all -parallel $(TESTPARALLELISM) -timeout 2h -covermode atomic -coverprofile=covprofile ./...

coverage: test ## Print total statement coverage
	go tool cover -func=covprofile

check: lint test ## Run linters and tests

build: ## Build the webhook binary
	go build -o $(WORKING_DIR)/bin/$(ARTIFACT_NAME) ./cmd/webhook
	chmod +x $(WORKING_DIR)/bin/$(ARTIFACT_NAME)

clean: ## Remove build artifacts
	rm -rf $(WORKING_DIR)/bin
