<!--
Sync Impact Report:
Version: none → 1.0.0 (first version, adapted from finfocus-plugin-azure-public 1.1.1)
Changed for this plugin:
  - The price source is the Google Cloud Billing Catalog API, which needs an API key
  - Principle III (Honest Prices) is new as a principle of its own
  - Limits for the catalog client are left to the change that adds it
Follow-up TODOs: None
-->

# finfocus-plugin-gcp-public Constitution

## Core Principles

### I. Code Quality

- Go code MUST pass `golangci-lint` with the committed configuration. `.golangci.yml` MUST NOT be
  loosened to make a change pass.
- Code MUST be formatted with `gofmt` and follow standard Go idioms.
- Exported functions, types, and packages MUST have doc comments.
- Errors MUST be explicit: returned or logged, never dropped. Library code MUST NOT panic.
- Magic numbers MUST be named constants.
- Files SHOULD stay under 300 lines. Split a larger file into modules, or say why it stays whole.

**Rationale:** automated checks keep the standard the same for every contributor and agent.

### II. Testing (NON-NEGOTIABLE)

- Tests MUST be written before the implementation and MUST be seen to fail first.
- Table-driven tests MUST cover variations of one behavior. Test names follow
  `Test<Function>_<Scenario>_<ExpectedOutcome>`.
- Catalog fixtures MUST be recorded real responses with the API key removed. A hand-written
  response MUST NOT stand in for one.
- Unit tests MUST NOT use the network. Live calls go behind the `integration` build tag.
- The race detector (`make test-race`) MUST pass.
- A check MUST be able to fail. Break the code once to watch a new check fail, then restore it.
- A failing test MUST NOT be deleted, skipped, or weakened to get a passing run.

**Rationale:** a price that is wrong looks the same as one that is right. Only tests against real
data tell them apart.

### III. Honest Prices (NON-NEGOTIABLE)

- A price MUST come from the public Cloud Billing Catalog API.
- A free resource type MUST record the Google page that says so and the date it was read, and MUST
  match by its exact type token, never by substring.
- A resource the plugin cannot price MUST be unsupported in `Supports`, with a reason, and MUST be
  an error in `GetProjectedCost`. It MUST NOT be `$0`.
- An RPC the plugin does not serve MUST stay out of the advertised capabilities and MUST return
  `Unimplemented`.
- `billing_detail` MUST state the assumptions behind a price.

**Rationale:** FinFocus core reads `$0` as a real price and does not ask another plugin.

### IV. Consistent Behavior

- The plugin MUST write exactly one line to stdout, `PORT=<n>`. Logs are structured JSON through
  `zerolog` and MUST go to stderr.
- The plugin MUST listen on the loopback address only and MUST shut down on SIGTERM and SIGINT.
- gRPC status codes MUST be used consistently, and error messages MUST name the input at fault.
- The plugin MUST report one name, `gcp-public`, and one version, from
  `internal/plugin/version.go`.
- An API key MUST NOT appear in a log, an error message, or a fixture.

**Rationale:** core reads stdout for the port and shows error text to the user.

### V. Documentation

- README.md MUST list the resource types the plugin answers for, and MUST NOT list one it does not.
- CLAUDE.md MUST be updated when a command, a constraint, or a workflow changes.
- ROADMAP.md MUST match the current priorities.
- A fact about Google Cloud MUST carry a source URL.
- Release Please owns CHANGELOG.md. It MUST NOT be edited by hand.

**Rationale:** a wrong support list costs a user more time than a missing one.

### VI. Performance and Reliability

- Startup to the `PORT=` line: under 1 second.
- `GetProjectedCost`: under 100 ms when the price is in memory.
- Concurrent requests MUST be safe; shared state MUST be guarded and pass the race detector.
- The catalog client MUST set timeouts, MUST back off on HTTP 429 and 503, MUST follow every page,
  and MUST return an error rather than a partial price.
- Google's [quota page](https://cloud.google.com/billing/quotas) allows a project 300 Cloud Billing
  API calls per minute (read 2026-12-28). Retries count against it.

**Rationale:** the plugin runs inside a user's cost command, so a slow or silent failure is theirs.

## Architectural Constraints ("Hard No's")

These MUST NOT be violated. [CONTEXT.md](../../CONTEXT.md) explains each one.

1. **Estimates only.** No billed spend, and no check that a resource exists.
2. **No invented price.** An unpriced resource is an error.
3. **No billing-account data.** The public catalog is the only price source. No service account,
   project role, billing export, or contract price.
4. **No persistent storage.** An in-memory cache is allowed.
5. **No infrastructure mutation.**
6. **No embedded price catalog.**

## Development Workflow

### Change Process

- A change that adds, changes, or removes a requirement in `openspec/specs/` MUST go through an
  OpenSpec change. A contained fix that changes no requirement skips it.
- A protocol or SDK change belongs in `finfocus-spec` and ships there first.

### Quality Gates

Before a merge to main, `make verify` MUST pass. It runs the linters, the tests with the race
detector, the spec checks, the vulnerability scan, the build, and the GoReleaser check.

### Commits and Releases

- Commits MUST follow Conventional Commits and pass commitlint.
- Release Please creates the tag and the release. Nobody creates a tag by hand.
- Release rules are in [TASKS.md](../../TASKS.md#release-and-tag-rules-family-standard-updated-2026-12-28).

## Governance

- This constitution takes precedence over other practices in this repository.
- An amendment updates the Sync Impact Report at the top of this file and the version: MAJOR for a
  removed or redefined principle, MINOR for a new one, PATCH for wording.
- An amendment MUST also update `openspec/config.yaml` (`context`) and CLAUDE.md where they repeat
  the rule.
- A pull request that departs from a principle MUST say so and why, or it is rejected.

**Version**: 1.0.0 | **Ratified**: 2026-12-28 | **Last Amended**: 2026-12-28
