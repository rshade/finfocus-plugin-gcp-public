# resource-support Specification

## Purpose

Say plainly which resources the plugin cannot price, and return an error for them instead of a zero.
FinFocus core reads a zero cost as a real price and stops looking for another plugin.

## Requirements

### Requirement: Unpriced resources are unsupported with a reason

`Supports` SHALL succeed with `supported=false` and a reason for every resource the plugin cannot
price. The reason SHALL name the service of a Cloud Storage bucket or Cloud SQL instance, say what is
missing or refused for a Compute Engine instance, name any other type as unsupported, and, for a
provider other than `gcp`, say that it must be `gcp` and name the provider received.

#### Scenario: Known type without a price

- **WHEN** `Supports` receives `gcp:storage/bucket:Bucket` or `sql/databaseInstance`
- **THEN** `supported` is false and the reason names the service whose price is not available yet

#### Scenario: Unknown type or other provider

- **WHEN** `Supports` receives `gcp:unknown/type:Unknown`, an empty type, or provider `aws`
- **THEN** `supported` is false and the reason says why

#### Scenario: Instance without a price

- **WHEN** `Supports` receives a Compute Engine instance with no machine type, no region, or a machine
  type the plugin does not price
- **THEN** `supported` is false and the reason names what is missing or refused

Tested by: TestSupports_UnsupportedResource_ReturnsFalseWithReason

### Requirement: Missing resource is an invalid argument

`Supports` SHALL return `InvalidArgument` when the request or its resource is missing.

#### Scenario: Empty request

- **WHEN** `Supports` receives a nil request or a request with no resource
- **THEN** the status code is `InvalidArgument`

Tested by: TestSupports_MissingResource_ReturnsInvalidArgument

### Requirement: An unpriced resource is an error, never a zero cost

`GetProjectedCost` SHALL return an error and no response for a resource it cannot price:
`InvalidArgument` for a missing request or resource, a provider other than `gcp`, an unknown type, or
a Compute Engine instance without a SKU or region; `NotFound` for a machine type that has no price in
the region; `Unimplemented` for a Cloud Storage bucket or a Cloud SQL instance.

#### Scenario: Compute Engine has no price

- **WHEN** `GetProjectedCost` receives a Compute Engine instance whose machine type is not priced
- **THEN** the status code is `NotFound` and there is no response

#### Scenario: Unknown GCP type

- **WHEN** `GetProjectedCost` receives `gcp:unknown/type:Unknown`
- **THEN** the status code is `InvalidArgument` and there is no response

Tested by: TestGetProjectedCost_UnpriceableRequest_ReturnsError

### Requirement: A priced instance is supported

`Supports` SHALL return `supported=true` for a Compute Engine instance, by Pulumi token or short form,
exactly when `GetProjectedCost` has a price for its machine type and region.

#### Scenario: Both calls agree

- **WHEN** both RPCs receive `n2-standard-4` in `us-central1` by either name
- **THEN** it is supported and has a price

Tested by: TestSupports_ComputeInstance_AgreesWithProjectedCost
