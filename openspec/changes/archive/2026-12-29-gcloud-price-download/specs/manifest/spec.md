# Spec Delta

## MODIFIED Requirements

### Requirement: Committed files match the generated manifest

`manifest.json` and `manifest.yaml` SHALL equal, byte for byte, `pluginsdk.MarshalManifestJSON` and
`pluginsdk.MarshalManifestYAML` of the expected manifest. That manifest SHALL take its name, version,
provider, and capabilities from the plugin info, its spec version from `pluginsdk.SpecVersion` without
the `v` prefix, and its resource types from the free resource table plus `compute/instance`.

#### Scenario: The plugin changes without regenerating

- **WHEN** a free resource type is added and the files are not regenerated
- **THEN** the test fails and prints the regenerate command

Tested by: TestManifest_CommittedFiles_MatchPlugin
