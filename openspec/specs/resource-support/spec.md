# resource-support Specification

## Purpose

Say plainly which resources the plugin cannot price, and return an error for them instead of a zero.
FinFocus core reads a zero cost as a real price and stops looking for another plugin.

## Requirements

### Requirement: Unpriced resources are unsupported with a reason

`Supports` SHALL succeed with `supported=false` and a reason for every resource the plugin cannot
price. Compute Engine instances, Cloud Storage buckets, and Cloud SQL instances, by Pulumi token or
short form, SHALL name the service in the reason. Any other type SHALL be
named in the reason as an unsupported resource type.
A provider other than `gcp` SHALL say that the provider must be `gcp` and
name the provider it received.

#### Scenario: Known type without a price

- **WHEN** `Supports` receives `gcp:compute/instance:Instance` or `storage/bucket`
- **THEN** `supported` is false and the reason names the service whose price is not available yet

#### Scenario: Unknown type or other provider

- **WHEN** `Supports` receives `gcp:unknown/type:Unknown`, an empty type, or provider `aws`
- **THEN** `supported` is false and the reason says why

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
a Compute Engine instance without a SKU; `FailedPrecondition` for a Compute Engine instance with a
SKU; `Unimplemented` for a Cloud Storage bucket or a Cloud SQL instance.

#### Scenario: Compute Engine has no price

- **WHEN** `GetProjectedCost` receives `gcp:compute/instance:Instance` with a SKU
- **THEN** the status code is `FailedPrecondition` and there is no response

#### Scenario: Unknown GCP type

- **WHEN** `GetProjectedCost` receives `gcp:unknown/type:Unknown`
- **THEN** the status code is `InvalidArgument` and there is no response

Tested by: TestGetProjectedCost_UnpriceableRequest_ReturnsError
