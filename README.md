# finfocus-plugin-gcp-public

![FinFocus](assets/finfocus-logo-horizontal-light.svg#gh-light-mode-only)
![FinFocus](assets/finfocus-logo-horizontal-dark.svg#gh-dark-mode-only)

A [FinFocus](https://finfocus.dev/) plugin for Google Cloud cost estimates from public list prices.

**Status: early.** No version is released. The plugin answers only for two Google Cloud resource
types that carry no charge: VPC firewall rules and Cloud Routers. It has no price yet for Compute Engine, Cloud Storage, or Cloud SQL,
and says so instead of guessing.

## Supported Resources

These types cost 0, because Google says it does not charge for them:

| Resource | Pulumi token | Short form | Billed separately |
| --- | --- | --- | --- |
| VPC firewall rule | `gcp:compute/firewall:Firewall` | `compute/firewall` | Firewall Rules Logging, Cloud NGFW firewall policies |
| Cloud Router | `gcp:compute/router:Router` | `compute/router` | Control plane (BGP) traffic, Cloud NAT |

VPC networks and subnets are unsupported. Google's [VPC pricing page](https://cloud.google.com/vpc/pricing)
lists no charge for a network but never says it is free, and it charges for hybrid subnets (read
2026-12-28).

Every other type is unsupported today:

| Resource | Answer |
| --- | --- |
| Compute Engine, Cloud Storage, Cloud SQL | Unsupported, planned. See the [roadmap](./ROADMAP.md). |
| Anything else | Unsupported. |

An unsupported resource gets an error, never `$0`, so FinFocus can ask another plugin.

## What It Will and Won't Do

- Prices will come from the public
  [Cloud Billing Catalog API](https://cloud.google.com/billing/v1/how-tos/catalog-api). That client
  is not written yet. The catalog is public, but Google requires an API key to call it, so priced
  resources will need one. Free resources need none.
- The plugin never reads your billing account and never reports billed spend.
- It never creates, changes, or looks up a resource in your project.

[CONTEXT.md](./CONTEXT.md) has the full list of boundaries.

## Quick Start

You need [mise](https://mise.jdx.dev/), which installs Go and the other pinned tools.

```bash
make ensure
make build
./finfocus-plugin-gcp-public
```

The plugin prints one line to stdout, such as `PORT=50051`, and serves gRPC on 127.0.0.1. Logs go to
stderr. FinFocus core normally starts it for you: [docs/deployment.md](./docs/deployment.md) shows how
to install a local build.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `FINFOCUS_PLUGIN_PORT` | free port | Port for the gRPC server. The `--port` flag wins over it. |
| `FINFOCUS_LOG_LEVEL` | `info` | `trace`, `debug`, `info`, `warn`, or `error`. |
| `FINFOCUS_PLUGIN_WEB_ENABLED` | `false` | `true` also serves Connect and gRPC-Web. |

[docs/configuration.md](./docs/configuration.md) has the details, and [docs/api.md](./docs/api.md)
describes each method and error code.

## Development

```bash
make test          # Go tests
make lint          # every linter
make spec-check    # OpenSpec specs and the tests they name
make verify        # every local gate
make help          # all targets
```

```text
cmd/finfocus-plugin-gcp-public/   Entry point
internal/plugin/                  RPC methods, plugin info, version
internal/pricing/                 Free resource table and the pricing client stub
openspec/                         Current behavior (specs) and change proposals
docs/                             Configuration, deployment, API behavior
manifest.json, manifest.yaml      Plugin description, generated from the code
```

Behavior changes go through [OpenSpec](https://github.com/Fission-AI/OpenSpec).
[CLAUDE.md](./CLAUDE.md) explains the process and the release setup, and [ROADMAP.md](./ROADMAP.md) links
the open issues.

## License

[Apache License 2.0](./LICENSE)
