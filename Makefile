# Tools are pinned in mise.toml. Run `make ensure` once, then use an activated
# mise shell, or prefix a target: `mise exec -- make lint`.

BINARY_NAME := finfocus-plugin-gcp-public

# Generated, vendored and archived files that are not project prose. The same
# glob is in .github/workflows/lint-prose.yml; .markdownlint-cli2.jsonc lists
# the same paths for markdownlint, plus OpenSpec delta specs.
VALE_GLOB := !{.claude/skills/**,.claude/commands/opsx/**,.agents/skills/finfocus-*/**,.agents/skills/openspec-*/**,.gemini/**,.opencode/**,CHANGELOG.md,openspec/changes/archive/**,node_modules/**,.vale/**}

.PHONY: all help ensure develop build test test-race test-integration fmt vet tidy \
	lint lint-go lint-md lint-openspec lint-prose lint-prose-sync lint-yaml \
	spec-check vuln release-check verify clean

all: build ## Default target: build the plugin

help: ## Show this help message
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

ensure: ## Install the pinned tools and the Vale styles
	mise install
	mise exec -- vale sync

develop: ensure ## Set up the development environment

build: ## Build the plugin binary
	go build -o $(BINARY_NAME) ./cmd/$(BINARY_NAME)

test: ## Run all tests
	go test -v ./...

test-race: ## Run all tests with the race detector
	go test -v -race ./...

test-integration: ## Run all tests, including those tagged integration
	go test -v -tags=integration ./...

fmt: ## Format Go code
	gofmt -s -w .

vet: ## Run go vet
	go vet ./...

tidy: ## Run go mod tidy
	go mod tidy

lint: vet lint-go lint-md lint-openspec lint-prose lint-yaml ## Run every linter; any failure fails the target

lint-go: ## Lint Go code with golangci-lint
	golangci-lint run --timeout=10m ./...

lint-md: ## Lint Markdown files
	markdownlint-cli2 "**/*.md"

lint-openspec: ## Validate the OpenSpec specs and changes
	openspec validate --all --strict --no-interactive

lint-prose: ## Lint prose with Vale; only error-level findings fail
	vale --glob='$(VALE_GLOB)' .

lint-prose-sync: ## Download the Vale styles
	vale sync

lint-yaml: ## Lint GitHub workflow files
	actionlint

spec-check: lint-openspec ## Validate specs and run the tests each requirement names
	bash scripts/check-spec-tests.sh

vuln: ## Check dependencies and the standard library for known vulnerabilities
	govulncheck ./...

release-check: ## Verify the GoReleaser configuration
	goreleaser check

verify: lint test-race spec-check vuln build release-check ## Run every local gate

clean: ## Remove build artifacts
	rm -rf $(BINARY_NAME) dist
	go clean ./...
