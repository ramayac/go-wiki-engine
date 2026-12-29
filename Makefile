BINARY    := wiki-engine
CMD_DIR   := ./cmd/wiki-engine
BIN_DIR   := bin
VERSION   ?= $(shell git describe --tags 2>/dev/null || echo dev)
COMMIT    := $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BUILD_DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS   := -s -w -X main.version=$(VERSION)-$(BUILD_DATE)

.DEFAULT_GOAL := help

.PHONY: help build install test lint vet clean sync-scaffold wiki-lint integration audit golangci-lint govulncheck vuln bench-test

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-18s %s\n", $$1, $$2}'

build: ## Build the binary to bin/
	@mkdir -p $(BIN_DIR)
	go build -ldflags '$(LDFLAGS)' -o $(BIN_DIR)/$(BINARY) $(CMD_DIR)
	@echo "built $(BIN_DIR)/$(BINARY)"

install: ## Install globally via go install
	go install -ldflags '$(LDFLAGS)' $(CMD_DIR)
	@echo "installed $(BINARY)"

test: ## Run all tests
	go test ./...

lint: vet wiki-lint ## Run go vet and wiki-engine lint

vet: ## Run go vet on all packages
	go vet ./...

wiki-lint: build ## Run wiki-engine lint on the repository wiki
	./bin/wiki-engine lint

golangci-lint: ## Run golangci-lint with the repo config (v2.16.0, via go run)
	go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0 run

govulncheck: ## Run govulncheck vulnerability scan (pinned v1.1.4)
	go run golang.org/x/vuln/cmd/govulncheck@v1.1.4 ./...

vuln: govulncheck ## Run vulnerability scan (alias for govulncheck)

clean: ## Remove build artifacts
	rm -rf $(BIN_DIR)

sync-scaffold: ## Copy scaffold/ into internal/scaffold/files/ for embedding (follows symlinks)
	rm -rf internal/scaffold/files
	cp -rL scaffold internal/scaffold/files
	find internal/scaffold/files -name __pycache__ -type d -prune -exec rm -rf {} +
	@echo "synced scaffold → internal/scaffold/files"

integration: build ## Run the end-to-end integration test suite
	bash test/integration_test.sh

audit: ## Run the repo-wide wiki reference audit (links, references, graph, instruction layers)
	go test -count=1 ./internal/audit

bench-test: ## Run the benchmark skill's Python tests (skipped without python3)
	@if command -v python3 >/dev/null 2>&1; then \
		PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s scaffold/.claude/skills/wiki-benchmark/headless; \
	else \
		echo "python3 not found; skipping bench-test"; \
	fi
