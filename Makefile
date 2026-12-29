.PHONY: all help develop build test lint lint-md lint-prose lint-yaml vuln release-check test-integration clean verify

all: build

help:
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

ensure: ## Install development dependencies
	@echo "Installing development dependencies..."
	@go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest
	@echo "Dependencies installed successfully"

develop: ensure ## Setup development environment

build: ## Build the plugin binary
	@echo "Building finfocus-plugin-gcp-public..."
	@go build -o finfocus-plugin-gcp-public ./cmd/finfocus-plugin-gcp-public
	@echo "Binary built: finfocus-plugin-gcp-public"
	@ls -lh finfocus-plugin-gcp-public

test: ## Run all tests
	@echo "Running tests..."
	@go test -v ./...

test-race: ## Run tests with race detector
	@echo "Running tests with race detector..."
	@go test -v -race ./...

test-integration: ## Run integration tests
	@echo "Running integration tests..."
	@go test -v -tags=integration ./...

lint: ## Run linters (golangci-lint)
	@echo "Running linters..."
	@golangci-lint run ./...

fmt: ## Format code
	@echo "Formatting code..."
	@go fmt ./...
	@gofmt -s -w .

vet: ## Run go vet
	@echo "Running go vet..."
	@go vet ./...

tidy: ## Run go mod tidy
	@echo "Running go mod tidy..."
	@go mod tidy

lint-md: ## Lint markdown files
	@echo "Running markdown linting..."
	@markdownlint-cli2 "**/*.md" "#node_modules" "#.vale" || true

lint-prose: ## Lint prose (documentation)
	@echo "Running prose linting..."
	@vale ./TASKS.md ./CLAUDE.md ./README.md ./CHANGELOG.md || true

lint-yaml: ## Lint GitHub workflow files
	@echo "Running YAML linting..."
	@actionlint || true

vuln: ## Check for vulnerabilities in dependencies
	@echo "Checking for vulnerabilities..."
	@govulncheck ./...

release-check: ## Verify goreleaser configuration
	@echo "Checking goreleaser configuration..."
	@goreleaser check

verify: vet lint test vuln ## Run all Go verifications (vet, lint, test, vuln)

clean: ## Remove build artifacts
	@echo "Cleaning build artifacts..."
	@rm -f finfocus-plugin-gcp-public
	@go clean ./...
