# zero-cost Specification

## Purpose

Quote 0 for Google Cloud resources that Google documents as free, and only for those, so a zero from
this plugin always means that the resource is free and never that its price is missing.

## Requirements

### Requirement: Free resources come from a documented table

The plugin SHALL keep one static table (`internal/pricing/zerocost.go`) of free resource types. Each
entry SHALL have a unique short form, the matching Pulumi token, the HTTPS address of the Google page
that says the type is free, the date that page was read, and what is billed separately.
The table SHALL hold these types:

- `compute/firewall` (`gcp:compute/firewall:Firewall`)
- `compute/router` (`gcp:compute/router:Router`)

#### Scenario: Every entry is documented

- **WHEN** the table is read
- **THEN** every entry has a `cloud.google.com` source, a valid `YYYY-MM-DD` date, and a non-empty
  note on what is billed separately
- **AND** no short form appears twice

Tested by: TestFreeResources_EveryEntry_IsDocumentedAndUnique, TestFreeResources_MatchReviewedSources, TestManifest_CommittedFiles_MatchPlugin

### Requirement: Free types match exactly

A resource type SHALL match a table entry only when the whole string equals its short form or its
Pulumi token. The comparison is case-sensitive, with no prefix, suffix, or substring matching.

#### Scenario: Near misses

- **WHEN** a type differs from an entry by an added suffix or prefix, by case, or by a missing last
  letter
- **THEN** it does not match

Tested by: TestLookupFree_MatchesExactTypesOnly

### Requirement: Free resources are supported at zero cost

For every table entry with provider `gcp`, `Supports` SHALL return `supported=true`, and
`GetProjectedCost` SHALL return `unit_price` 0, `cost_per_month` 0, currency `USD`, and pricing
category `STANDARD`. The `billing_detail` SHALL say there is no direct charge for the type and what is
billed separately. The response SHALL pass `pluginsdk.ValidateGetProjectedCostResponse`. No SKU is
needed.

#### Scenario: Short form and Pulumi token

- **WHEN** both RPCs receive an entry by its short form and by its Pulumi token
- **THEN** both forms are supported and quoted at 0 with the billing detail

Tested by: TestFreeResource_EveryEntry_IsSupportedAndExplicitlyFree

### Requirement: Another provider's resource is never free

A free type sent with a provider other than `gcp` SHALL be unsupported in `Supports` and SHALL return
`InvalidArgument` from `GetProjectedCost`.

#### Scenario: AWS provider

- **WHEN** a free type arrives with provider `aws`
- **THEN** `Supports` returns `supported=false` and `GetProjectedCost` returns `InvalidArgument`

Tested by: TestFreeResource_OtherProvider_IsRejected
