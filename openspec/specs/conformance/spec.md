# conformance Specification

## Purpose

Prove that the plugin follows the finfocus-spec protocol when it is served through the SDK server.
The proof uses a free resource, so it covers the protocol and says nothing about prices.

## Requirements

### Requirement: SDK conformance passes with a free GCP resource

Served through the finfocus-spec SDK server, the plugin SHALL pass every check of the SDK
conformance suite at Basic, Standard, and Advanced level when the suite sends the first resource of
the free resource table with provider `gcp` and region `us-central1`, and expects the name
`gcp-public`. The check uses no network.

#### Scenario: Every level passes

- **WHEN** the conformance suite runs at Basic, Standard, and Advanced with the free sample resource
- **THEN** no check fails at any level
- **AND** each level reports at least one passed check

Tested by: TestSDKConformance_FreeResource_PassesEveryLevel
