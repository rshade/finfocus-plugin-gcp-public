# Spec Delta

## ADDED Requirements

### Requirement: No price list, no start

At launch, before it opens a port, the plugin SHALL read the saved Compute Engine price list and machine types. When one is missing or damaged, it SHALL log one error that gives the exact command to download it, print nothing to stdout, and exit 1.

#### Scenario: Never downloaded

- **WHEN** the plugin starts with no saved price list
- **THEN** it exits 1, stdout is empty, and the error contains the plugin's path followed by `update-prices`

#### Scenario: Damaged file

- **WHEN** a saved file is not valid or holds no entries
- **THEN** it exits 1 with the same command in the error

Tested by: TestBinary_NoUsablePriceList_ExitsOneAndNamesTheFix, TestRead_UnusableFile_ReturnsError
