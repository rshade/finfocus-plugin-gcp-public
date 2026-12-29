# CLAUDE.md

This file provides guidance to Claude Code when working with the finfocus-plugin-gcp-public repository.

## Project Overview

This is `finfocus-plugin-gcp-public`, a FinFocus plugin that estimates GCP resource costs using the Google Cloud Billing Catalog API public pricing data. The plugin implements the gRPC CostSourceService protocol and is invoked as a separate process by FinFocus core.

## Quick Reference

```bash
# Initial setup
make develop

# Daily development
make build          # Build the plugin
make test           # Run tests
make lint           # Run linter

# Single test
go test -v ./internal/plugin/... -run TestMyFunction

# Verification (all checks)
make verify
```

## Code Style

Go 1.27.1 with standard conventions. Key patterns:

- **Error Handling**: Return errors, don't panic (except programmer errors)
- **Logging**: Use zerolog for structured logging (stderr only, never stdout except PORT)
- **Interfaces**: Accept interfaces, return concrete types
- **Concurrency**: Use context for cancellation, handle goroutine cleanup
- **Testing**: Use testify require/assert, write integration tests

## Build Commands

```bash
make all               # Default target - builds the plugin
make help              # Show all targets
make ensure            # Install development dependencies
make develop           # Setup development environment
make build             # Build the plugin binary
make test              # Run all tests
make test-race         # Run tests with race detector
make test-integration  # Run integration tests
make lint              # Run golangci-lint
make fmt               # Format code (gofmt)
make vet               # Run go vet
make tidy              # Run go mod tidy
make verify            # Run all verifications (vet, lint, test)
make clean             # Remove build artifacts
```

## Architecture

### Plugin Protocol

- Implements **CostSourceService** from finfocus-spec v0.7.0 proto
- Uses pluginsdk from finfocus-spec SDK for lifecycle management
- Announces port to stdout on startup: `PORT=<port>`
- Serves gRPC on 127.0.0.1 loopback only
- Handles SIGTERM/SIGINT for graceful shutdown

### Key RPC Methods

- **Name()**: Returns "gcp-public"
- **Supports()**: Checks if resource type/provider is supported
- **GetProjectedCost()**: Returns cost estimate for a resource

### Pricing Client

The pricing client:

1. Fetches data from Google Cloud Billing Catalog API (public endpoint)
2. Caches pricing data in memory
3. Provides lookup methods for specific services
4. Is thread-safe for concurrent RPC calls

## Directory Structure

```text
cmd/
  finfocus-plugin-gcp-public/
    main.go                 # Entry point, logging setup, port handling

internal/
  plugin/
    plugin.go               # Plugin implementation, RPC methods
    plugin_test.go          # Plugin tests

  pricing/
    client.go               # Pricing client initialization
    client_test.go          # Pricing client tests
```

## Testing Patterns

### Plugin Tests

```go
func TestName(t *testing.T) {
    logger := zerolog.New(zerolog.NewConsoleWriter()).With().Timestamp().Logger()
    client := &pricing.Client{}
    plugin := NewGCPPublicPlugin("0.1.0-dev", client, logger)

    resp, err := plugin.Name(context.Background(), &pbc.Empty{})
    require.NoError(t, err)
    assert.Equal(t, "gcp-public", resp.Name)
}
```

### Running Tests

```bash
# All tests
go test -v ./...

# Specific test
go test -v ./internal/plugin/... -run TestName

# With race detector
go test -race ./...

# Integration tests
go test -v -tags=integration ./...
```

## Important Files and Contracts

- **go.mod**: Uses finfocus-spec v0.7.0, Go 1.27.1
- **Makefile**: Standard targets (build, test, lint, verify, clean)
- **.golangci.yml**: Strict linting configuration (copied from aws-public)
- **mise.toml**: Tool pinning (Go 1.27.1, golangci-lint 2.14.0)

## Error Handling

Use pluginsdk error codes from proto:

- `ERROR_CODE_UNSUPPORTED_REGION`: Resource region not supported
- `ERROR_CODE_INVALID_RESOURCE`: Missing required fields
- `ERROR_CODE_UNSPECIFIED`: Generic/unknown error

## Logging

- Use **zerolog** for all logging (never stdout except PORT)
- Log to **stderr** only
- Use structured fields for context: `.Str()`, `.Err()`, `.Int()`
- Log levels: DEBUG (development), INFO (default), WARN (problems), ERROR (failures)

Example:

```go
logger.Info().
    Str("resource_type", req.Resource.ResourceType).
    Str("region", req.Resource.Region).
    Msg("estimating compute instance cost")
```

## Pricing Data Sources

The plugin fetches pricing from:

- **Google Cloud Billing Catalog API**: Public endpoint, REST
- **API key required**: Uses public pricing data, but the Cloud Billing Catalog API rejects unauthenticated calls (HTTP 403 PERMISSION_DENIED, "Please use API Key"); see TASKS.md
- **Rate limits**: Reasonable, documented by Google

## Resource Type Support

Supported resource types (normalized forms):

- `gcp:compute/instance:Instance` or `compute/instance` → Compute Engine VM
- `gcp:storage/bucket:Bucket` or `storage/bucket` → Cloud Storage
- `gcp:sql/databaseInstance:DatabaseInstance` or `sql/databaseInstance` → Cloud SQL

## Common Pitfalls to Avoid

- ❌ Don't write to stdout except PORT announcement
- ❌ Don't use math/rand (use math/rand/v2)
- ❌ Don't log to log package (use zerolog)
- ❌ Don't panic in library code (return errors)
- ❌ Don't ignore error returns
- ❌ Don't commit code without running `make verify`

## Pre-Commit Checklist

Before committing:

1. Run `make verify` (vet, lint, test)
2. Run `go mod tidy`
3. Format code with `make fmt`
4. Verify no uncommitted changes to generated files

## Related Repositories

- **finfocus** (`$REPO_ROOT/../finfocus`): Core FinFocus CLI and host
- **finfocus-spec** (`$REPO_ROOT/../finfocus-spec`): Protocol buffer definitions and SDK
- **finfocus-plugin-aws-public** (`$REPO_ROOT/../finfocus-plugin-aws-public`): Reference implementation
- **finfocus-plugin-azure-public** (`$REPO_ROOT/../finfocus-plugin-azure-public`): Alternative reference

## Performance Targets

- Plugin startup: < 1 second
- PORT announcement: < 1 second
- GetProjectedCost RPC: < 100ms
- Concurrent requests: Full utilization across CPU cores

## When Stuck

If validation fails:

1. Read the error message carefully
2. Check the affected file and line
3. Look for similar patterns in aws-public or azure-public
4. Read the TASKS.md for implementation guidance
5. Document the blocker if you can't resolve after 3 attempts

## Next Steps

See `TASKS.md` for the complete implementation roadmap with dependency ordering.
