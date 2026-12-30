# API Behavior

The plugin serves `finfocus.v1.CostSourceService` over gRPC. The message fields are defined in
[finfocus-spec](https://github.com/rshade/finfocus-spec); this page says what this plugin does with
them.

## Methods

| Method | Behavior |
| --- | --- |
| `Name` | Returns `gcp-public`. |
| `GetPluginInfo` | Returns the name, the version, the `finfocus-spec` version, the provider `gcp`, and one capability: projected costs. |
| `Supports` | Says whether the plugin can price a resource, with a reason when it cannot. |
| `GetProjectedCost` | Returns a cost for a priced Compute Engine instance or a free resource type, and an error for anything else. |
| `GetActualCost`, `GetPricingSpec`, `EstimateCost` | Not served. They return `UNIMPLEMENTED` and are not in the capabilities. |
| Any other method | Not implemented here. The SDK answers with its default, such as an empty list or a per-item error in `BatchCost`. |

## Resource Types

A type matches only when the whole string equals the Pulumi token or the short form. Matching is
case-sensitive.

A Compute Engine instance is `gcp:compute/instance:Instance` or `compute/instance`. The plugin reads its
machine type from `sku` and its region from `region`. `unit_price` is the hourly on-demand price,
`cost_per_month` is 730 hours, and `billing_detail` gives the rates, the download date, and what is left
out. `Supports` answers true exactly when there is a price. The [README](../README.md#compute-engine-instances)
lists the priced series.

These types are free, each with a Google page as its source in `internal/pricing/zerocost.go`:

| Resource | Pulumi token | Short form | Billed separately |
| --- | --- | --- | --- |
| VPC firewall rule | `gcp:compute/firewall:Firewall` | `compute/firewall` | Firewall Rules Logging, Cloud NGFW firewall policies |
| Cloud Router | `gcp:compute/router:Router` | `compute/router` | Control plane (BGP) traffic, Cloud NAT |

VPC networks and subnets are unsupported. Google's [VPC pricing page](https://cloud.google.com/vpc/pricing)
lists no charge for a network but never says it is free, and it charges for hybrid subnets (read
2026-12-28).

`GetProjectedCost` answers a free type with `cost_per_month` 0, `unit_price` 0, currency `USD`, and a
`billing_detail` that names the Google page, the date it was read, and what is billed separately.

These types are known but have no price yet, so `Supports` answers false:

| Service | Pulumi token | Short form |
| --- | --- | --- |
| Cloud Storage | `gcp:storage/bucket:Bucket` | `storage/bucket` |
| Cloud SQL | `gcp:sql/databaseInstance:DatabaseInstance` | `sql/databaseInstance` |

## Status Codes

`GetProjectedCost` returns these codes. A zero cost always means the resource is free, never that the
price is missing.

| Case | Code |
| --- | --- |
| No request or no resource | `INVALID_ARGUMENT` |
| Provider is not `gcp` | `INVALID_ARGUMENT` |
| Unknown resource type | `INVALID_ARGUMENT` |
| Compute Engine without a SKU (machine type) or region | `INVALID_ARGUMENT` |
| Compute Engine machine type without a price in the region | `NOT_FOUND` |
| Cloud Storage, Cloud SQL | `UNIMPLEMENTED` |

`Supports` returns `INVALID_ARGUMENT` when the resource is missing. In every other case it succeeds,
and a resource it cannot price comes back as `supported: false` with a reason.
