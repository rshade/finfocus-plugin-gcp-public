# Tasks

## 1. Saved lists

- [x] 1.1 Record fixtures from real answers with the project ID removed. Verify: `! grep -rnE 'projects/[a-z]+-[0-9]+' internal/catalog/testdata`
- [x] 1.2 Write the failing tests for reading a saved list, then the code. Verify: `go test ./internal/catalog -run TestRead`

## 2. Download

- [x] 2.1 Write the failing tests for requests, retries, paging, and hiding the token, then the client. Verify: `go test ./internal/catalog -run 'TestGet|TestUpdate'`
- [x] 2.2 Write the failing tests for the `gcloud` login, then the code. Verify: `go test ./internal/catalog -run TestLogin`

## 3. Compute Engine prices

- [x] 3.1 Write the failing tests for prices and refusals, then the rate table and lookup. Verify: `go test ./internal/pricing`
- [x] 3.2 Write the failing tests for `Supports`, `GetProjectedCost`, and conformance, then the RPC changes, and regenerate the manifests. Verify: `go test ./internal/plugin`

## 4. Command and launch

- [x] 4.1 Write the failing binary tests, then `update-prices` and the launch check in `main.go`. Verify: `go test ./cmd/...`

## 5. Rules and documents

- [x] 5.1 Update the limits in `CONTEXT.md`, `openspec/config.yaml`, `CLAUDE.md`, `AGENTS.md`, and `.claude/commands/pick-issue.md`. Verify: `! grep -rn 'needs an API key' CONTEXT.md CLAUDE.md AGENTS.md openspec/config.yaml .claude/commands`
- [x] 5.2 Update `README.md`, `ROADMAP.md`, and `docs/` with the setup, the files, and the priced types. Verify: `make lint-md lint-prose`

## 6. Whole system

- [x] 6.1 Run `update-prices` against Google, compare every priced type with Google's pages, and run a plan through FinFocus core. Verify: the core report shows $141.79 for `n2-standard-4` in `us-central1`
- [x] 6.2 Run every gate. Verify: `make verify`
