# finfocus-plugin-gcp-public Project Context

This document sets the technical boundaries and the scope of `finfocus-plugin-gcp-public`.

## Core Architectural Identity

`finfocus-plugin-gcp-public` is a stateless gRPC cost source for the FinFocus ecosystem. It turns
the resource descriptors that FinFocus core sends into cost estimates for Google Cloud, using
public list prices only.

Today it quotes only VPC firewall rules and Cloud Routers, which Google does not charge for. The client for the Google
Cloud Billing Catalog API is not written yet, so Compute Engine, Cloud Storage, and Cloud SQL are
unsupported. [ROADMAP.md](./ROADMAP.md) has the order of work.

## Technical Boundaries ("Hard No's")

1. **Estimates only.** The plugin projects list-price cost. It never reports billed spend, and it
   never checks whether a resource exists in Google Cloud.
2. **No invented price.** Every price comes from the catalog and every free type from a Google
   page, with the URL and the date it was read. A resource the plugin cannot price is unsupported
   in `Supports` and an error in `GetProjectedCost`. It is never `$0`, because FinFocus core reads
   `$0` as a real price and stops looking for another plugin.
3. **No billing-account data.** The only price source is the public
   [Cloud Billing Catalog API](https://cloud.google.com/billing/v1/how-tos/catalog-api). The plugin
   MUST NOT read a billing account, a BigQuery billing export, or contract prices, and MUST NOT ask
   for a service account, a project role, or `gcloud` credentials.
4. **No persistent storage.** An in-memory cache is allowed. A database or a cache on disk is not.
5. **No infrastructure mutation.** The plugin never creates, changes, or deletes a resource.
6. **No embedded price catalog.** Prices are fetched when needed, not built into the binary. The
   list of free types (`internal/pricing/zerocost.go`) is a small lookup table, not a catalog.

## The API Key

The catalog is public data, but calls to it need an API key
([Google's instructions](https://cloud.google.com/billing/v1/how-tos/catalog-api)). An
unauthenticated request to `https://cloudbilling.googleapis.com/v1/services` returned HTTP 403
`PERMISSION_DENIED` on 2026-10-06 and again on 2026-12-28. The key identifies the caller; it gives
no access to a billing account.

The plugin does not read a key today, and the name of the environment variable is not decided. The
change that adds the catalog client decides it. Free resources need no key.

## Data Source of Truth

- **Prices**: the Cloud Billing Catalog API,
  [`v1/services`](https://cloud.google.com/billing/docs/reference/rest/v1/services/list) and then
  [`v1/services/{id}/skus`](https://cloud.google.com/billing/docs/reference/rest/v1/services.skus/list).
  Resolve a service ID by its display name at run time.
- **Compute Engine**: Google bills
  [each vCPU and each GB of memory separately](https://cloud.google.com/compute/all-pricing), so
  the catalog has no single price for a machine type.
- **Free resources**: a type joins the free list only with an explicit Google statement that it is
  free, its URL, and the date it was read, all recorded in `internal/pricing/zerocost.go`. Both
  statements below were read on 2026-12-28.
  - VPC firewall rules: [Virtual Private Cloud (VPC) firewall rules are free of
    charge](https://cloud.google.com/firewall/pricing). Firewall Rules Logging and Cloud NGFW firewall
    policies are billed separately.
  - Cloud Router: [Cloud Router is provided free of
    charge](https://cloud.google.com/vpc/network-pricing). Cloud NAT and BGP control plane traffic are
    billed separately.
- **Not on the free list**: `compute/network` and `compute/subnetwork`. Google's
  [VPC pricing page](https://cloud.google.com/vpc/pricing) lists no charge for a network but never says
  it is free, and it charges for hybrid subnets (read 2026-12-28).
- **Tests**: recorded real catalog responses with the key removed, never hand-written ones.

## Interaction Model

- **Protocol**: gRPC, `finfocus.v1.CostSourceService`.
- **Lifecycle**: FinFocus core starts the plugin as a subprocess and stops it with a signal.
- **Discovery**: the plugin listens on 127.0.0.1 and prints one line to stdout: `PORT=<n>`.
- **Telemetry**: structured JSON logs through `zerolog`, to stderr only.

## Change Process

- **OpenSpec**: a behavior change goes through an OpenSpec change (propose, apply, verify,
  archive). `openspec/specs/` holds current behavior only, and every requirement names the tests
  that prove it.
- **Direct fixes**: a contained fix that changes no requirement skips OpenSpec.
- **Protocol**: a new field, RPC, or documented rule goes to `finfocus-spec` first.
