# finfocus-plugin-gcp-public Strategic Roadmap

## Vision

Give FinFocus honest Google Cloud estimates from public list prices, with an error instead of a
guess wherever the plugin has no price.

[CONTEXT.md](./CONTEXT.md) sets the boundaries. Each item links to a GitHub issue, which has the
detail. A behavior change goes through **OpenSpec** (`openspec/specs/`). [docs/releasing.md](./docs/releasing.md)
has the release rules.

Effort: `[S]` is 1 to 2 hours, `[M]` half a day to a day, and `[L]` several days.

## Where It Stands

No version is released. The plugin prices Compute Engine machine types that were checked against
Google's pages, answers for VPC firewall rules and Cloud Routers, which are free, and refuses
everything else. It has no price for Cloud Storage or Cloud SQL.

## Immediate Focus (v0.1.0)

**Goal:** the first real price, for Compute Engine, from lists that each user downloads with `gcloud`.

- [x] [#9](https://github.com/rshade/finfocus-plugin-gcp-public/issues/9) Price list download with a `gcloud` login [M]
- [x] [#10](https://github.com/rshade/finfocus-plugin-gcp-public/issues/10) Service index by name and resource type [S]
- [x] [#11](https://github.com/rshade/finfocus-plugin-gcp-public/issues/11) Compute Engine vCPU and memory rates [M]
- [x] [#12](https://github.com/rshade/finfocus-plugin-gcp-public/issues/12) Compute Engine estimates [M]
- [ ] [#13](https://github.com/rshade/finfocus-plugin-gcp-public/issues/13) Cost breakdown into compute and memory [S]

Dropped: [#8](https://github.com/rshade/finfocus-plugin-gcp-public/issues/8), an API key, because `gcloud` gives the login, and [#14](https://github.com/rshade/finfocus-plugin-gcp-public/issues/14), an in-memory
catalog cache, because the plugin reads the saved lists once at launch.

## Near-Term Vision (v0.1.0 release)

**Goal:** Cloud Storage and Cloud SQL, then a release that people can install.

- [ ] [#15](https://github.com/rshade/finfocus-plugin-gcp-public/issues/15) Cloud Storage capacity by storage class [M]
- [ ] [#16](https://github.com/rshade/finfocus-plugin-gcp-public/issues/16) Cloud SQL instances and storage [M]
- [ ] [#17](https://github.com/rshade/finfocus-plugin-gcp-public/issues/17) Region checks in `Supports` [S]
- [ ] [#18](https://github.com/rshade/finfocus-plugin-gcp-public/issues/18) Errors for catalog failures and bad input [S]
- [ ] [#19](https://github.com/rshade/finfocus-plugin-gcp-public/issues/19) Trace IDs in errors and logs [S]
- [ ] [#20](https://github.com/rshade/finfocus-plugin-gcp-public/issues/20) Tests through FinFocus core with a recorded plan [M]
- [ ] [#21](https://github.com/rshade/finfocus-plugin-gcp-public/issues/21) Benchmarks [S]
- [ ] [#22](https://github.com/rshade/finfocus-plugin-gcp-public/issues/22) Installation, price download, and pricing documentation [S]
- [ ] [#23](https://github.com/rshade/finfocus-plugin-gcp-public/issues/23) Publish v0.1.0 (needs the owner) [S]
- [ ] [#24](https://github.com/rshade/finfocus-plugin-gcp-public/issues/24) FinFocus registry entry and docs page, after the release [S]

## Future Vision (Long-Term)

- [ ] [#25](https://github.com/rshade/finfocus-plugin-gcp-public/issues/25) Committed use discount prices [M]
- [ ] [#26](https://github.com/rshade/finfocus-plugin-gcp-public/issues/26) Sustained use discounts [M]
- [ ] [#27](https://github.com/rshade/finfocus-plugin-gcp-public/issues/27) Custom machine types [S]
- [ ] [#28](https://github.com/rshade/finfocus-plugin-gcp-public/issues/28) GPUs and TPUs [L]
- [ ] [#29](https://github.com/rshade/finfocus-plugin-gcp-public/issues/29) Network egress [L]
- [ ] [#30](https://github.com/rshade/finfocus-plugin-gcp-public/issues/30) Terraform resource types [M]
- [ ] [#31](https://github.com/rshade/finfocus-plugin-gcp-public/issues/31) Running-cost estimate in `GetActualCost`, scaled from list price [M]
- [ ] [#32](https://github.com/rshade/finfocus-plugin-gcp-public/issues/32) FOCUS columns and lineage [S]
- [ ] [#33](https://github.com/rshade/finfocus-plugin-gcp-public/issues/33) Spike: is there a citable source for carbon estimates? (at most one day)

## Completed Milestones

### 2026-Q4

- [x] Plugin scaffold: protocol, free resource types, CI, release tooling, and OpenSpec. Finished 2026-12-29.

## Boundary Safeguards

- **No billed spend, contract prices, or billing-account access.** [#31](https://github.com/rshade/finfocus-plugin-gcp-public/issues/31) scales list prices and says so.
- **No budget alerts.** They need stored state and billed spend. FinFocus core owns budgets.
- **No shipped price catalog, no stored data beyond Google's lists, and no infrastructure changes.**
- An item that needs a new protocol field starts in `finfocus-spec`.
