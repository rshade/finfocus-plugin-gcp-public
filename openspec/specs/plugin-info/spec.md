# plugin-info Specification

## Purpose

Report who the plugin is and what it serves, so FinFocus core routes to it by one name and calls only
the methods it implements.

## Requirements

### Requirement: One plugin identity

The plugin SHALL report the name `gcp-public` from both `Name` and `GetPluginInfo`. The plugin info
SHALL carry the version it is built with, the spec version `pluginsdk.SpecVersion`, and the single
provider `gcp`.

#### Scenario: Names agree

- **WHEN** `Name` and `GetPluginInfo` are called on the plugin served through the SDK server
- **THEN** both return the same name

#### Scenario: Info carries the build version

- **WHEN** the plugin info is built for version `1.2.3`
- **THEN** its version is `1.2.3`, its spec version is `pluginsdk.SpecVersion`, and its providers are
  exactly `["gcp"]`

Tested by: TestInfo_ReportsPluginIdentity, TestServedPluginInfo_AdvertisesProjectedCostsOnly

### Requirement: Capabilities list only served RPCs

`GetPluginInfo` SHALL list exactly one capability, `PLUGIN_CAPABILITY_PROJECTED_COSTS`. The list is
explicit, so the SDK does not infer actual costs or pricing specs from methods that only return
`Unimplemented`.

#### Scenario: Served capabilities

- **WHEN** `GetPluginInfo` is called through the SDK server
- **THEN** the capabilities are exactly `PLUGIN_CAPABILITY_PROJECTED_COSTS`

Tested by: TestServedPluginInfo_AdvertisesProjectedCostsOnly

### Requirement: Unserved RPCs report Unimplemented

`GetActualCost`, `GetPricingSpec`, and `EstimateCost` SHALL return gRPC `Unimplemented`.

#### Scenario: Each unserved RPC

- **WHEN** `GetActualCost`, `GetPricingSpec`, or `EstimateCost` is called
- **THEN** the status code is `Unimplemented`

Tested by: TestUnservedRPCs_ReturnUnimplemented
