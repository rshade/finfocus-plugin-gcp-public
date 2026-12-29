# finfocus-plugin-gcp-public

A FinFocus plugin that estimates GCP resource costs using the Google Cloud Billing Catalog API public pricing data.

## Overview

`finfocus-plugin-gcp-public` is a fallback cost estimation plugin that leverages Google Cloud's public pricing API to provide projected cost estimates for GCP resources without requiring access to Cloud Billing data or external FinOps platforms.

## Features

- **Public Pricing Data**: Uses Google Cloud Billing Catalog API (free, but it needs a Google API key: an unauthenticated request returns HTTP 403)
- **Multiple Services**: Supports Compute Engine, Cloud Storage, Cloud SQL (extensible)
- **Lightweight**: No external dependencies on proprietary APIs
- **gRPC Service**: Implements FinFocus CostSourceService protocol

## Supported Resources

- **Compute Engine**: Virtual machines (compute/instance)
- **Cloud Storage**: Object storage buckets (storage/bucket) - *planned*
- **Cloud SQL**: Managed relational databases (sql/databaseInstance) - *planned*

## Quick Start

### Build

```bash
make build
```

### Run

```bash
./finfocus-plugin-gcp-public
```

The plugin announces its port to stdout (e.g., `PORT=50051`) for the FinFocus host to connect via gRPC.

### Testing

```bash
make test
make lint
```

## Development

### Setup

```bash
make develop
```

### Project Structure

```text
cmd/
  finfocus-plugin-gcp-public/   # Entry point and CLI
internal/
  plugin/                       # Plugin implementation
  pricing/                      # Pricing client and lookups
```

## Architecture

The plugin follows the FinFocus plugin protocol:

1. **Initialization**: On startup, fetches GCP pricing data from the Billing Catalog API
2. **Discovery**: Responds to `Supports()` queries for supported resource types
3. **Cost Estimation**: Responds to `GetProjectedCost()` requests with hourly and monthly rates
4. **Graceful Shutdown**: Handles context cancellation via `SIGTERM`/`SIGINT`

## Configuration

### Environment Variables

- `FINFOCUS_PLUGIN_PORT` or `FINFOCUS_PLUGIN_PORT`: Port to listen on (default: ephemeral)
- `FINFOCUS_LOG_LEVEL`: Logging level (default: info)
- `FINFOCUS_PLUGIN_WEB_ENABLED`: Enable HTTP/Connect web serving (default: false)

## Roadmap

See `TASKS.md` for the implementation roadmap and dependency ordering.

## License

Apache License 2.0
