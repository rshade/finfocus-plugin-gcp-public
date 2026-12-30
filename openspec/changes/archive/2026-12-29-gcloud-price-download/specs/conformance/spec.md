# Spec Delta

## ADDED Requirements

### Requirement: SDK conformance passes with a priced instance

Served through the finfocus-spec SDK server, the plugin SHALL pass every check of the SDK conformance
suite at Basic, Standard, and Advanced level when the suite sends an `n2-standard-4` Compute Engine
instance in `us-central1`. The check uses recorded prices and no network.

#### Scenario: Every level passes

- **WHEN** the conformance suite runs at each level with the priced instance
- **THEN** no check fails

Tested by: TestSDKConformance_ComputeInstance_PassesEveryLevel
