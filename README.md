# finfocus-plugin-gcp-public

![FinFocus](assets/finfocus-logo-horizontal-light.svg#gh-light-mode-only)
![FinFocus](assets/finfocus-logo-horizontal-dark.svg#gh-dark-mode-only)

A [FinFocus](https://finfocus.dev/) plugin for Google Cloud cost estimates from public list prices.

**Status: early.** No version is released. The plugin prices Compute Engine instances and answers for two
types that carry no charge: VPC firewall rules and Cloud Routers. It has no price yet for Cloud Storage
or Cloud SQL, and says so instead of guessing.

## Supported Resources

### Compute Engine Instances

The estimate for `gcp:compute/instance:Instance` (short form `compute/instance`) is the on-demand list
price of the machine type for 730 hours a month. It leaves out disks, attached GPUs, licenses, network
traffic, and discounts, and it uses the on-demand price for Spot VMs too.

| Series | Priced |
| --- | --- |
| C2, C2D, C3, C3D, C4, C4A, C4D | Yes |
| E2, F1, G1, N1, N2, N2D, N4, N4A, N4D, T2A, T2D | Yes |
| H3, H4D, M1, M3, M4 | Yes, except `m4-hypermem` and `h4d-megamem` |
| Any type with a GPU, TPU, or bundled local SSD | No |
| Custom machine types, and every other series | No |

Each series was compared with [Google's pricing pages](https://cloud.google.com/products/compute/pricing)
in every region on 2026-12-29. All 11,182 prices, for 377 machine types, are within 0.05% of Google's,
except the `c3d-highcpu` types. Those are up to 0.4% lower, because Google's page rounds their memory up.

### Free Resources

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
| Cloud Storage, Cloud SQL | Unsupported, planned. See the [roadmap](./ROADMAP.md). |
| Anything else | Unsupported. |

An unsupported resource gets an error, never `$0`, so FinFocus can ask another plugin.

## What It Will and Won't Do

- Prices come from the public
  [Cloud Billing Catalog API](https://cloud.google.com/billing/v1/how-tos/catalog-api). You download
  them with your own `gcloud` login. The plugin ships no price list and needs no API key.
- The plugin never reads your billing account and never reports billed spend.
- It never creates, changes, or looks up a resource in your project.

[CONTEXT.md](./CONTEXT.md) has the full list of boundaries.

## Quick Start

You need [mise](https://mise.jdx.dev/), which installs Go and the other pinned tools, and
[gcloud](https://cloud.google.com/sdk/docs/install) with a Google Cloud project that has the Compute
Engine API enabled.

1. Build the plugin:

   ```bash
   make ensure
   make build
   ```

2. Sign in and choose the project. Skip this if `gcloud` already works for you:

   ```bash
   gcloud auth login
   gcloud config set project PROJECT_ID
   ```

3. Download the prices, which takes about half a minute and 65 MB of disk:

   ```bash
   ./finfocus-plugin-gcp-public update-prices
   ```

4. Install the build for FinFocus, as [docs/deployment.md](./docs/deployment.md) shows.

Run `update-prices` again when you want newer prices. The plugin warns in its log after 30 days. Without
a price list it doesn't start: `finfocus plugin list` shows the command to run, but the cost report does
not yet ([FinFocus issue 2745](https://github.com/rshade/finfocus/issues/2745)).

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
internal/catalog/                 Price download and the saved lists
internal/pricing/                 Machine type prices and the free resource table
openspec/                         Current behavior (specs) and change proposals
docs/                             Configuration, deployment, API behavior
manifest.json, manifest.yaml      Plugin description, generated from the code
```

Behavior changes go through [OpenSpec](https://github.com/Fission-AI/OpenSpec).
[CLAUDE.md](./CLAUDE.md) explains the process and the release setup, and [ROADMAP.md](./ROADMAP.md) links
the open issues.

## License

[Apache License 2.0](./LICENSE)
