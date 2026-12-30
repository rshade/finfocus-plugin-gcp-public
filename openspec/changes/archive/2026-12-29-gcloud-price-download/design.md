# Design

## Context

See proposal.md for the motivation. The limits that shape the design are a start to the `PORT=` line in under 1 second, no network in unit tests, and no $0 for a missing price. FinFocus core sends the machine type as `sku` and the region derived from the zone.

Prices come from `GET https://cloudbilling.googleapis.com/v1/services` and `/v1/services/{id}/skus`. Machine types come from `GET https://compute.googleapis.com/compute/v1/projects/{project}/zones` and then `/zones/{zone}/machineTypes`. All were called with a `gcloud` token on 2026-12-29.

## Goals / Non-Goals

**Goals:**

- Later features need new lookup code, not a new file format or another download.
- One read of the files at launch, then no locks and no disk access.

**Non-Goals:**

- Pricing Cloud Storage or Cloud SQL. Their lists are saved but not read.
- Custom machine types, GPUs, TPUs, local SSD, Spot prices, and discounts.
- Automatic updates.

## Decisions

**Save Google's entries unchanged.** Each file is `{"downloaded": "<time>", "items": [...]}`, where `items` joins the pages. A reduced file would be 46 KB instead of about 65 MB, but each new feature would change its format. Decoding all four files took 0.16 seconds in parallel, and the two Compute Engine files 0.15 seconds, on 2026-12-29.

**Use `net/http`, not Google's Go client.** The client decodes into its own types, so the saved file would not be Google's answer. It also adds about 30 modules.

**List machine types zone by zone.** The aggregated list covers all zones in 77 pages, but it silently left out about 500 of 38,633 entries, and different ones on each of four runs on 2026-12-29. The zone lists returned the same 38,633 entries twice. Eight parallel requests take about 21 seconds.

**Ask the `gcloud` command for the login.** `gcloud auth print-access-token` needs one login. Application Default Credentials would need a second one.

**Use the user's cache folder.** `os.UserCacheDir()` is right on each operating system, survives a plugin upgrade, and needs no new setting.

**Exit 1 at launch.** A plugin that stayed up would be easier to see in today's cost report, but it would hide that it cannot work. The report is a core bug, [FinFocus issue 2745](https://github.com/rshade/finfocus/issues/2745).

**List the checked series in code.** Google has no field that links a SKU to a machine type, only wording such as `N2 Instance Core running in Americas`. A pattern priced `m4-ultramem-224` 25% too low and gave `n1-megamem-96` N1 rates. A reviewed table refuses what nobody has checked. The table lists exact families, because a new family in a known series can have its own rate, as `h4d-megamem-192` does. On 2026-12-29, all 11,182 prices in every region were within 0.05% of Google's pages, except `c3d-highcpu`, which was up to 0.4% lower because the page rounds memory up.

**Return `NotFound` for an unpriced machine type.** The request is valid and the price list is loaded, so `FailedPrecondition` no longer fits.

## Risks / Trade-offs

- [Google changes its wording] → the rate goes missing and the type is refused, not mispriced.
- [A new variant shares a checked prefix] → known variants are excluded by name, and the review of a new series compares it with Google's page.
- [Prices go stale] → the estimate states the date, and the log warns after 30 days.
- [Google's [API terms](https://developers.google.com/terms), section 5.e, limit permanent copies and distribution] → the plugin ships no list. Each user downloads their own. Tests hold a few recorded entries.
- [A download takes about half a minute] → `update-prices` logs its progress.
