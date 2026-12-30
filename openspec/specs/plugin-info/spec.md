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

### Requirement: One logger

The plugin and the SDK server SHALL write their log lines through one logger, which carries the plugin
name and follows `FINFOCUS_LOG_LEVEL`. Stdout SHALL hold only the `PORT=<n>` line. The SDK warning
about a legacy variable, such as `LOG_LEVEL` or `PULUMICOST_*`, is outside this logger.

#### Scenario: The SDK answers a call

- **WHEN** the running binary receives a `BatchCost` call, which the SDK answers and logs
- **THEN** each line at level `info` has `plugin_name` set to `gcp-public`
- **AND** nothing is logged at level `error`

Tested by: TestBinary_SDKLogs_UseThePluginLogger, TestBinary_ServesPluginInfoAndShutsDownCleanly

### Requirement: No price list, no start

At launch, before it opens a port, the plugin SHALL read the saved Compute Engine price list and machine types. When one is missing or damaged, it SHALL log one error that gives the exact command to download it, print nothing to stdout, and exit 1.

#### Scenario: Never downloaded

- **WHEN** the plugin starts with no saved price list
- **THEN** it exits 1, stdout is empty, and the error contains the plugin's path followed by `update-prices`

#### Scenario: Damaged file

- **WHEN** a saved file is not valid or holds no entries
- **THEN** it exits 1 with the same command in the error

Tested by: TestBinary_NoUsablePriceList_ExitsOneAndNamesTheFix, TestRead_UnusableFile_ReturnsError
