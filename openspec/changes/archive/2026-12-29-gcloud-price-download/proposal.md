# Proposal

## Why

The plugin has no paid prices, because Google's public price list needs a caller identity and the project had chosen an API key that nobody has created. A `gcloud` login already gives that identity, so each user can download the list directly from Google and the plugin never ships a copy of it.

## What Changes

- Add an `update-prices` command to the plugin binary. It uses the user's `gcloud` login to download the public price lists for Compute Engine, Cloud Storage, and Cloud SQL, and the Compute Engine machine types. It saves Google's entries unchanged in the user's cache folder.
- **BREAKING** The plugin reads the saved Compute Engine files once at launch. If one is missing or damaged, it logs how to download it and exits 1 without opening a port. Free resource types also need the files.
- Price `compute/instance` for the machine types whose price was checked against Google's pricing pages. Refuse the rest.
- Reverse two project limits: the plugin may use a `gcloud` login, and it may keep the price list on disk. The API key plan is dropped.

## Capabilities

### New Capabilities

- `price-download`: downloading Google's public price lists with a `gcloud` login and saving them locally.
- `compute-engine-pricing`: pricing a Compute Engine machine type from the saved lists.

### Modified Capabilities

- `resource-support`: a Compute Engine instance is supported when its machine type and region have a price, and the error codes change to match.
- `plugin-info`: startup now needs the price files.
- `manifest`: the resource types include `compute/instance`.
- `conformance`: the suite also runs with a priced Compute Engine instance.

## Impact

- Code: a new `internal/catalog` package, `internal/pricing`, `internal/plugin`, and `main.go`. No new Go dependency and no change in finfocus-spec.
- Users need `gcloud`, a login, and a project with the Compute Engine API enabled.
- Documents: `CONTEXT.md`, `CLAUDE.md`, `AGENTS.md`, `README.md`, `ROADMAP.md`, `docs/`, `openspec/config.yaml`, and `.claude/commands/pick-issue.md`.
- Issues: this replaces #8 and #14 and covers #9 to #13. They change only when this change is published.
- FinFocus core shows a failed launch in `finfocus plugin list` but not in the cost report ([FinFocus issue 2745](https://github.com/rshade/finfocus/issues/2745)).
