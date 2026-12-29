# finfocus-plugin-gcp-public Strategic Roadmap

## Vision

Give FinFocus honest Google Cloud estimates from public list prices, with an error instead of a
guess wherever the plugin has no price.

This project follows the **OpenSpec** change process (`openspec/specs/`). See
[CONTEXT.md](./CONTEXT.md) for the boundaries and [TASKS.md](./TASKS.md) for the detailed tasks and
the release rules. Work moves to GitHub issues when the repository is published.

## Where It Stands

No version is released. The plugin serves the FinFocus protocol, answers for VPC firewall
rules and Cloud Routers, which are free, and refuses everything else. It has no price for Compute Engine, Cloud Storage, or Cloud
SQL.

## Immediate Focus (v0.1.0)

**Goal:** the first real prices.

- [ ] Get a Google API key restricted to the Cloud Billing API, and choose the environment variable
  that carries it [S]
- [ ] Cloud Billing Catalog API client: services, SKUs, paging, retry, and recorded responses
  (P1.1, P1.2) [M]
- [ ] Compute Engine: vCPU and memory rates by machine family and region (P1.3, P2.1) [L]
- [ ] Compute Engine cost breakdown into `compute` and `memory` (P2.1a) [S]
- [ ] In-memory price cache (P3.1) [S]
- [ ] First release, through Release Please [S]

## Near-Term Vision

- [ ] Cloud Storage capacity by storage class (P2.2) [M]
- [ ] Cloud SQL instances and storage (P2.3) [M]
- [ ] Region checks in `Supports` (P3.2) [S]
- [ ] Tests against FinFocus core with a recorded Pulumi plan (P4.1, P4.2) [M]
- [ ] FinFocus registry entry and docs page, after a release has assets (P5.1) [S]

## Future Vision

- [ ] Committed use and sustained use discounts
- [ ] Custom machine types, GPUs, and TPUs
- [ ] Network egress
- [ ] Terraform type resolution
- [ ] Running-cost estimate in `GetActualCost`, scaled from list price as in azure-public

## Boundary Safeguards

An item that needs billed spend, contract prices, or a billing-account role does not belong here;
see the Hard No's in [CONTEXT.md](./CONTEXT.md). An item that needs a new protocol field starts in
`finfocus-spec`.
