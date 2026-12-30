# manifest Specification

## Purpose

Keep the committed `manifest.json` and `manifest.yaml` generated from the plugin's code, so the name,
version, resource types, capabilities, and methods they list match what the plugin serves.

## Requirements

### Requirement: Committed files match the generated manifest

`manifest.json` and `manifest.yaml` SHALL equal, byte for byte, `pluginsdk.MarshalManifestJSON` and
`pluginsdk.MarshalManifestYAML` of the expected manifest. That manifest SHALL take its name, version,
provider, and capabilities from the plugin info, its spec version from `pluginsdk.SpecVersion` without
the `v` prefix, and its resource types from the free resource table plus `compute/instance`.

#### Scenario: The plugin changes without regenerating

- **WHEN** a free resource type is added and the files are not regenerated
- **THEN** the test fails and prints the regenerate command

Tested by: TestManifest_CommittedFiles_MatchPlugin

### Requirement: Manifest JSON passes registry validation

The committed `manifest.json` SHALL pass `registry.ValidatePluginManifest` as written.

#### Scenario: Validate the committed file

- **WHEN** `registry.ValidatePluginManifest` reads `manifest.json`
- **THEN** it returns no error

Tested by: TestManifest_CommittedJSON_PassesRegistryValidation

### Requirement: Methods match the served RPCs

The manifest SHALL list exactly the methods the plugin serves: `Name`, `Supports`,
`GetProjectedCost`, and `GetPluginInfo`. A method that the plugin type does not implement, or that
returns `Unimplemented`, SHALL NOT be listed, even when the SDK server answers it with a fallback.

#### Scenario: An unserved RPC is not listed

- **WHEN** an RPC in `registry.AllServiceMethods()` returns `Unimplemented` from the plugin
- **THEN** it is absent from the manifest methods

Tested by: TestManifest_Methods_MatchServedRPCs
