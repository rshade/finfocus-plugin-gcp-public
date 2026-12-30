# compute-engine-pricing Specification

## Purpose

Price a Compute Engine machine type from Google's saved list prices, and refuse every machine type whose price has not been checked against Google's own pricing pages.

## Requirements

### Requirement: A machine type is priced from its vCPU and memory rates

The hourly price SHALL be the on-demand vCPU rate times the billed vCPUs plus the on-demand memory rate times the memory in GiB, for the region requested. A rate quoted per GB SHALL be converted to GiB. `f1-micro` and `g1-small` SHALL use their single hourly rate. The sample prices match [Google's pricing page](https://cloud.google.com/products/compute/pricing/general-purpose), read 2026-12-29.

#### Scenario: Prices agree with Google

- **WHEN** `n2-standard-4`, `n1-standard-1`, `e2-micro`, and `e2-medium` are priced in `us-central1`
- **THEN** the hourly prices are $0.194236, $0.04749975, $0.008376428, and $0.03350571

Tested by: TestComputePrice_KnownMachineTypes_MatchGooglePage

### Requirement: Only checked machine types are priced

A machine type SHALL be priced only when its family, such as `n2-standard`, was checked against Google's pricing pages. The plugin SHALL refuse a type with a GPU, TPU, or bundled local SSD, an unchecked series, family, or variant, a type not offered in the region, a type whose entry has no vCPU count or memory size, and a type whose rate is missing, zero, tiered, or listed twice with different prices.

#### Scenario: A name that looks like another series

- **WHEN** `n1-megamem-96` is priced
- **THEN** it is refused, and is not priced at the N1 rate

#### Scenario: A new family in a checked series

- **WHEN** `h4d-megamem-192` is priced
- **THEN** it is refused, and is not priced at the H4D rate

#### Scenario: Two prices for one rate

- **WHEN** the list holds two different on-demand prices for a rate in the region
- **THEN** the machine type is refused there, and still priced in other regions

Tested by: TestComputePrice_UncheckedOrAmbiguous_IsRefused, TestComputePrice_UnusableRate_IsRefused, TestComputePrice_OtherUsageTypes_AreIgnored, TestCheckedSeriesOf_OnlyComparedNames_AreAccepted, TestComputePrice_MissingMachineSize_IsRefused, TestComputePrice_SeveralPriceVersions_IsRefused, TestIndexRates_ConflictInOneRegion_KeepsTheOthers

### Requirement: The estimate states its assumptions

`GetProjectedCost` for a priced instance SHALL return the hourly price, that price times 730 hours, and currency `USD`. The `billing_detail` SHALL say that it is an on-demand list price, give the rates and quantities and the download date, and say that disks, attached GPUs, licenses, network traffic, and discounts are not included.

#### Scenario: A priced instance

- **WHEN** `GetProjectedCost` receives `n2-standard-4` in `us-central1`
- **THEN** the cost is $141.79 a month, rounded, and the detail names the rates, the date, and what is left out

Tested by: TestGetProjectedCost_ComputeInstance_ReturnsPriceAndAssumptions

### Requirement: Old prices are reported

At launch, the plugin SHALL log a warning with the update command when the price list is more than 30 days old, and SHALL still use it.

#### Scenario: A price list from last quarter

- **WHEN** the saved list is 31 days old
- **THEN** the plugin prices with it and logs one warning

Tested by: TestLoad_OldPriceList_Warns
