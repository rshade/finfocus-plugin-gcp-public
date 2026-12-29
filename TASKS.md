# Implementation Roadmap: finfocus-plugin-gcp-public

This document outlines the dependency-ordered tasks to implement a working finfocus-plugin-gcp-public v0.1.0.

## Release and tag rules (family standard, updated 2026-12-28)

Everything below was learned the hard way on opencost and azure-public. Follow it for the first release; do not
rediscover it.

### Release Please settings

Every release-please config needs these on the `.` package, and a test that fails when any is wrong:

1. `"include-component-in-tag": false`. Without it a config that sets `package-name` creates tags like
   `finfocus-plugin-<name>-v0.1.0`. `release.yml` runs on `release: created`, GoReleaser parses the tag as semver,
   fails, and the release has no binaries (opencost, 2026-10-06; azure-public sets the key).
2. `"initial-version": "0.1.0"`. Without it the first release PR can propose 1.0.0 (opencost issue 77).
3. `"bump-patch-for-minor-pre-major": true`, as in aws-public. With `false`, a `feat:` commit before 1.0 bumps the
   minor on every release (flexera, 2026-10-06).
4. Every other key matches aws-public's `release-please-config.json` exactly: `bump-minor-pre-major` true, the same
   `changelog-sections`, `release-type` go. Only `package-name`, `include-component-in-tag`, `initial-version` and
   `extra-files` (the version source and both manifests, as in azure-public) are added. Diff the file against
   aws-public before opening the PR.
5. `.release-please-manifest.json` keeps `"."` at `0.0.0` until the first release PR merges. A `0.1.0` before then
   records 0.1.0 as already shipped. After that, release PRs bump it every time, so a test must accept any valid
   `MAJOR.MINOR.PATCH` at or above 0.1.0 and never pin an exact version.
6. The generated `CHANGELOG.md` fails markdownlint (MD012, MD004). It is in the `ignores` list of
   `.markdownlint-cli2.jsonc`; keep it there.
7. Wrap commit bodies to 72 columns: commitlint `body-max-line-length` is 100 and CI checks every commit in the PR.

The version in use is `googleapis/release-please-action@v5.0.4`. Never go back to v4.

### GoReleaser settings

The release uploads archives and `checksums.txt` only, as aws-public and azure-public do:

- No `dockers`, `dockers_v2`, `homebrew_casks`, `brews` or `nfpms` section, and no deb or rpm. `release.yml` has
  no registry login, no `packages: write` and no tap token. opencost's config had all three and its package
  scripts never existed.
- No other workflow publishes a container image. vantage kept a tag-triggered `docker.yml` that built a missing
  Dockerfile, so every release run was red even though GoReleaser succeeded. Add a test that fails on
  `docker/build-push-action` in any workflow and on those GoReleaser sections.
- Use only template fields GoReleaser defines. opencost's `{{if .Dirty}}` failed both release runs with
  `map has no entry for key "Dirty"`; use `{{ .GitTreeState }}`.
- Use current keys: `goreleaser check` must exit 0, so no deprecated `archives.format`; use `formats`.
- No `release:` section, as in both siblings. GoReleaser then keeps the notes Release Please wrote; `mode: replace`
  would overwrite them.
- Names say `finfocus-plugin-<name>`, never `pulumicost`.

Proof before the first tag, on the pinned GoReleaser version, in the repo or a copy:

```bash
GORELEASER_CURRENT_TAG=v0.1.0 goreleaser release --snapshot --clean --skip=publish
goreleaser check
```

Both must succeed, and the build must write archives and `checksums.txt`. A config that was never built is not a
working config. Add a test that reads the config and the manifest and fails when a setting above is wrong. Break
check: reintroduce each defect in turn and the test fails.

### Workflow files and the release token (`RELEASE_PLEASE_TOKEN`)

The pattern is aws-public's, from release-please to GoReleaser. Copy the files, do not reinvent them:

- `release-please.yml`: copy aws-public's. `googleapis/release-please-action@v5.0.4` with
  `token: ${{ secrets.RELEASE_PLEASE_TOKEN }}`, triggers `push` to `main` and `workflow_dispatch`, permissions
  `contents`, `issues` and `pull-requests` write. azure-public and opencost append `|| secrets.GITHUB_TOKEN`; do
  not add it here, because it does not rescue an expired token (see below). A probe step (as in `finfocus-spec`) is optional hardening, not required.
- `release.yml` (single-binary plugins): azure-public's file. Triggers `release: types: [created]`
  and `workflow_dispatch` with a required `tag` input, `permissions: contents: write`, a step that rejects a tag
  that is not `vX.Y.Z`, `GORELEASER_CURRENT_TAG` set to that tag, checkout at the tag with `fetch-depth: 0`,
  Go from the `mise.toml` pin through `jdx/mise-action`, `goreleaser/goreleaser-action@v7` with
  `args: release --clean`, and `GITHUB_TOKEN` only.
  aws-public's `release.yml` is the multi-region variant and is not the template for a single-binary plugin.
- Do not install Go in `release.yml` with `actions/setup-go` and `go-version-file: go.mod`. `go.mod` says 1.27.1, so
  releases would be built with that version, whose standard library has known vulnerabilities fixed by 1.27.5. The
  govulncheck step in CI runs on the `mise.toml` pin, so it would not show the problem.
- Not allowed: a `push: tags` trigger (release-please creates the tag through the API, so it never fires),
  `--rm-dist` (removed in GoReleaser v2), `actions/checkout` older than v7, `goreleaser-action` older than v7,
  `release-please-action` v4, and `google-apis/release-please-action` (the org is `googleapis`).

Why the token matters: events created with `GITHUB_TOKEN` do not trigger other workflows, so a release PR opened that
way never runs `Test` or `Commitlint`, and a published release never fires `release.yml`. The secret is a
fine-grained token limited to this repo with Contents, Pull requests and Issues read and write, and Metadata read.
The agent never reads or sets it. The check is a state check, not a decision: before the first release PR the owner
confirms the secret exists (Settings, Secrets) and that a `workflow_dispatch` run of `Release Please` does not fail
with `Input required and not supplied: token` or `Bad credentials`. An expired token is a non-empty string, so
`||` does not rescue it (opencost: 16 of 16 runs failed). Document the token, its scopes, its expiry, and how to rotate
it in the repo's `CLAUDE.md` or `CONTRIBUTING.md`.

### Release steps

- Merge the release PR, then check: the tag is plain `vX.Y.Z`, the GoReleaser run is green, and
  `gh release view vX.Y.Z --json assets --jq '.assets | length'` is above 0. A merged release PR is not a release.
- Recovery if the tag or the run is wrong: never hand-create a tag. The owner deletes the bad release and tag,
  then re-runs `release.yml` with the existing tag (`workflow_dispatch`). To make Release Please create the release
  again, its docs describe re-triggering with the labels `autorelease: pending` and `release-please:force-run` on
  the merged release PR (documented for a PR stuck at `autorelease:closed`; not confirmed for `tagged`, so
  treat it as untested). A tag points at the release PR's merge commit, so fixes merged afterwards ship in the next release.
- Release tooling (GoReleaser, Release Please, the release workflow) is ask-first: change it only when the task or
  the invocation says so. The agent never deletes or moves a tag or release.

### Registry entry (after the release has assets)

Open a pull request to `rshade/finfocus`, modelled on #1697 (azure-public) and #1720 (opencost):

- `internal/registry/registry.json`: one entry. Provider, capabilities from the allowed list in
  `registry_json_test.go`, `asset_prefix` `finfocus-plugin-<name>` with `version_prefix: false` for plain tags,
  `min_spec_version` equal to the spec in the release's `go.mod`. Replace a stale entry for the same plugin: the
  registry has no alias field. Update tests that name the old entry.
- A docs page `docs/src/content/docs/plugins/<name>.md`, a row in the compatibility matrix, the FAQ plugin table, the
  docs table of contents, and the `finfocus-install` agent skill references. Only claim what the plugin README and
  manifest say; do not label a profile or feature experimental unless the owner chose that.
- Validate with a binary built from the branch and a fresh temporary `FINFOCUS_HOME`: `plugin list --available`
  shows the entry, `plugin install <name>` prints `Checksum verified (SHA256)`, `plugin list` shows the version.
  Also run `plugin inspect <name> <type>`: opencost failed with `capability discovery not implemented`, so record a
  failure as a plugin gap in the PR.

State of this repo on 2026-12-28: `release-please.yml` is aws-public's file on v5.0.4, `release.yml` is azure-public's
with the tag check, and the config has `include-component-in-tag` false, `initial-version` 0.1.0, and `extra-files`.
Tests in `internal/` check these settings. Not on GitHub yet: no repo, no `RELEASE_PLEASE_TOKEN` secret.

## Owner input: Google API key

The earlier plan said no key is needed. That is wrong. On 2026-10-06 an unauthenticated
`GET https://cloudbilling.googleapis.com/v1/services` returned HTTP 403 `PERMISSION_DENIED`:
`Method doesn't allow unregistered callers ... Please use API Key or other form of API consumer identity`. The same
request returned 403 `PERMISSION_DENIED` on 2026-12-28, and
[Google's guide](https://cloud.google.com/billing/v1/how-tos/catalog-api) says the API requires a key.

The owner creates a key restricted to the Cloud Billing API and supplies it for live checks. An agent writes the client
against recorded real responses from that key, never hand-written ones, and decides the environment variable name in
Phase 1.

## Skeleton Status (Complete)

Finished by 2026-12-28:

- [x] Go module on finfocus-spec v0.8.9 and gRPC v1.86.0; `go` directive 1.27.1, toolchain 1.27.5 in `mise.toml`
- [x] Plugin entry point and server, one name (`gcp-public`), explicit capabilities (projected costs only)
- [x] `Supports` answers false with a reason for Compute Engine, Cloud Storage, and Cloud SQL, which have no price yet
- [x] Free resources (`internal/pricing/zerocost.go`), matched by exact type: VPC firewall rules and Cloud
      Routers. VPC networks and subnets stay unsupported without an explicit Google statement that they are free
- [x] `manifest.json` and `manifest.yaml`, generated and compared byte for byte by a test
- [x] One version source (`internal/plugin/version.go`), bumped by Release Please with both manifests
- [x] SDK conformance test at Basic, Standard, and Advanced, with a free VPC firewall rule
- [x] OpenSpec change process, baseline specs, and `make spec-check`
- [x] CI jobs for tests, specs, lint, and build; release guard tests; blocking govulncheck
- [x] Makefile, `mise.toml`, linter configs, agent files, and project documents

Not started: every price. The pricing client has no data source, so all of Phase 1 and Phase 2 is open.

## Phase 1: Infrastructure & Core Pricing (Weeks 1-2)

Foundation for fetching and caching GCP Billing Catalog API data.

### P1.1: Google Cloud Billing Catalog API Client

**ID**: `p1.1-gcp-api-client`
**Description**: Implement HTTP client for Google Cloud Billing Catalog API with rate limiting and error handling.

**Files Touched**:

- `internal/pricing/catalog_client.go` (new)
- `internal/pricing/client.go` (extend)

**Implementation Details**:

- Use stdlib `net/http` for REST calls (Google Cloud Billing Catalog API is REST)
- List services from `https://cloudbilling.googleapis.com/v1/services`
  ([reference](https://cloud.google.com/billing/docs/reference/rest/v1/services/list)), then the SKUs of one service
  from `https://cloudbilling.googleapis.com/v1/services/{id}/skus`
  ([reference](https://cloud.google.com/billing/docs/reference/rest/v1/services.skus/list))
- Send an API key with every request; the catalog rejects a call without one. Choose the environment variable name in
  this task, document it, and never log the key
- Follow `nextPageToken` to the last page; a partial catalog is an error, not a short answer
- Parse JSON response with stdlib `encoding/json`
- Implement retry logic with exponential backoff (3 retries, max 5s total)
- Handle 429 (rate limit) and 503 (service unavailable) errors. A project gets 300 Cloud Billing API calls per minute
  ([quotas](https://cloud.google.com/billing/quotas), read 2026-12-28), and retries count
- Cache responses in-memory (no persistent storage yet)
- Log API calls with zerolog (DEBUG level)

**Acceptance Check**:

```bash
go test -v ./internal/pricing/... -run TestCatalogClient
# Should parse recorded real responses, page through them, and return an error on 403 and 429
```

**Dependencies**: The owner's API key (see "Owner input" above)

---

### P1.2: Service & SKU Mapping

**ID**: `p1.2-service-sku-mapping`
**Description**: Build in-memory index of GCP services and SKUs for resource type → SKU lookups.

**Files Touched**:

- `internal/pricing/service_index.go` (new)
- `internal/pricing/client.go` (extend with indexing)

**Implementation Details**:

- Parse Catalog API service list into struct:

```go
type ServiceEntry struct {
  Name        string // "services/6F81-5844-456A"
  ServiceID   string // "6F81-5844-456A"
  DisplayName string // "Compute Engine"
}
```

- Resolve a service ID by its display name at run time. Compute Engine is `6F81-5844-456A` in
  [Google's guide](https://cloud.google.com/billing/docs/how-to/get-pricing-information-api); use that ID in a test
  against the recorded response, not as a constant in the lookup
- Build maps for efficient lookups:
  - Display name → ServiceEntry
  - Resource type → Service (for example, `compute/instance` → Compute Engine service)
- Handle Pulumi-format resource types (for example, `gcp:compute/instance:Instance`)
- Thread-safe concurrent access with `sync.RWMutex`

**Acceptance Check**:

```bash
go test -v ./internal/pricing/... -run TestServiceIndex
# Should map compute/instance to Compute Engine service
# Should map gcp:storage/bucket:Bucket to Storage service
```

**Dependencies**: P1.1

---

### P1.3: Compute Engine SKU Catalog

**ID**: `p1.3-compute-engine-skus`
**Description**: Fetch and index the Compute Engine vCPU and memory rates from the Catalog API.

**Files Touched**:

- `internal/pricing/compute_engine.go` (new)
- `internal/pricing/catalog_client.go` (extend with CE-specific methods)
- `internal/pricing/client.go` (add initialization)

**Implementation Details**:

- Google bills [each vCPU and each GB of memory separately](https://cloud.google.com/compute/all-pricing), so the
  catalog has no price per machine type. A quote is `vCPUs × vCPU rate + memory × memory rate` for the machine's family
- Fetch the SKUs of the Compute Engine service and keep `category.usageType` `OnDemand` only (not `Preemptible` or
  `Commit*`)
- Build index: `map[region][family] → {vCPU hourly rate, memory hourly rate}`, using each SKU's `serviceRegions`
- Find out from the recorded response how a SKU names its family, and whether shared-core types and N1 follow the same
  pattern. Do not guess the match text
- Get a machine type's vCPU count and memory from a table with a Google source URL and date, not from its name
- Return an error for a family or region with no matching SKU

**Acceptance Check**:

```bash
go test -v ./internal/pricing/... -run TestComputeEngineSKU
# Should find the vCPU and memory rates for one family in us-central1 in the recorded response
# Expected values come from that recording, with its date, never from memory
```

**Dependencies**: P1.1, P1.2

---

## Phase 2: Resource Estimation (Weeks 3-4)

Implement cost estimation logic for supported resource types.

### P2.1: Compute Engine Estimation

**ID**: `p2.1-compute-engine-estimation`
**Description**: Implement GetProjectedCost() for Compute Engine instances.

**Files Touched**:

- `internal/plugin/plugin.go` (extend estimateComputeInstance)
- `internal/plugin/plugin_test.go` (extend TestGetProjectedCost)

**Implementation Details**:

- Query the pricing client for the family's vCPU and memory rates in the requested region
- Calculate `hourlyRate = vCPUs × vCPU rate + memory × memory rate`, then monthly cost `hourlyRate × 730 hours`
- Change `Supports` to true for Compute Engine only when the price exists
- Return GetProjectedCostResponse with:
  - `unit_price`: Hourly rate
  - `cost_per_month`: Monthly cost
  - `currency`: "USD"
  - `billing_detail`: "On-demand Linux, 730 hrs/month (compute only)"
  - `cost_breakdown`: Empty map for now (see P2.1a)
- Keep the errors: no SKU is `codes.InvalidArgument`, no price is `codes.FailedPrecondition` (no silent $0 responses)
- Support Pulumi-normalized resource types: both `gcp:compute/instance:Instance` and `compute/instance`

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestEstimateComputeInstance
# Should return correct monthly cost for n1-standard-1 in us-central1
# Should handle missing SKU without panicking
```

**Dependencies**: P1.3

---

### P2.1a: Compute Engine Cost Breakdown (v0.7.0 Feature)

**ID**: `p2.1a-compute-engine-cost-breakdown`
**Description**: Populate the `cost_breakdown` map in `GetProjectedCostResponse` to show component costs (finfocus-spec v0.7.0 addition).

**Files Touched**:

- `internal/plugin/plugin.go` (extend estimateComputeInstance with breakdown logic)
- `internal/pricing/compute_engine.go` (add breakdown calculation methods)
- `internal/plugin/plugin_test.go` (extend tests to verify breakdown accuracy)

**Implementation Details**:

- **Empty map semantics**: Start with empty map (default). Empty map means that no breakdown is available, NOT zero cost.
- **Cost basis**: All values are monthly costs on the same 730-hour/month basis as `cost_per_month`.
- **Key naming**: Use lowercase `snake_case` keys matching pattern `[a-z][a-z0-9_]*`, 1-64 bytes.
  - Recommended for Compute Engine: `compute` (vCPU costs), `memory` (RAM costs), optionally `root_volume` (root disk)
  - Follow finfocus-spec recommendations: `compute`, `storage`, `root_volume`, `network`, `license`, `request`, `data_transfer`
- **Breakdown calculation**:
  - Reuse the vCPU count, memory size, and rates from P1.3
  - Calculate: `compute = vcpu_count × vcpu_rate_monthly`, `memory = memory_gb × memory_rate_monthly`
  - Optionally add `root_volume` cost for persistent disk
- **Validation rules** (enforced by `pluginsdk.ValidateGetProjectedCostResponse`):
  - Max 32 entries in map
  - Values must be finite and non-negative (no NaN, Infinity, or negative numbers)
  - Sum of all values must equal `cost_per_month` within tolerance: `max(0.01, 0.001 × cost_per_month)`
    - This is a **hard error** if mismatch exceeds tolerance (not a warning)
  - Map MUST be empty when `dry_run_result` is set (mutually exclusive)
- **Implementation pattern**: Use `pluginsdk.WithProjectedCostBreakdown(breakdown)` to add to response.
- **Validation**: Always call `pluginsdk.ValidateGetProjectedCostResponse(resp)` before returning.

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestCostBreakdown
# Should populate breakdown map with compute and memory keys
# Sum of breakdown values should equal cost_per_month (pass ValidateGetProjectedCostResponse)
# Should not exceed 32 entries
# Should use lowercase snake_case key names
# Edge case: Test zero-cost instance (breakdown should also be empty or zero-sum)
```

**Dependencies**: P2.1

---

### P2.2: Cloud Storage Estimation

**ID**: `p2.2-cloud-storage-estimation`
**Description**: Implement GetProjectedCost() for Cloud Storage buckets (basic).

**Files Touched**:

- `internal/pricing/cloud_storage.go` (new)
- `internal/pricing/catalog_client.go` (extend with Storage SKU queries)
- `internal/plugin/plugin.go` (add the Cloud Storage estimate)
- `internal/plugin/plugin_test.go` (extend tests)

**Implementation Details**:

- Fetch storage class pricing from Catalog API (Standard, Nearline, Coldline, Archive)
- Parse pricing per GB-month for each class
- Default to Standard class if not specified
- Extract storage size from resource tags: `tags["storage_gb"]` or `tags["size"]`
- Calculate: `unitPrice × sizeGB`
- Return response with assumptions in `billing_detail`

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestEstimateStorage
# Should return correct monthly cost for 100GB Standard storage
# Should support storage class tags
```

**Dependencies**: P1.1, P1.2

---

### P2.3: Cloud SQL Estimation

**ID**: `p2.3-cloud-sql-estimation`
**Description**: Implement GetProjectedCost() for Cloud SQL instances (basic).

**Files Touched**:

- `internal/pricing/cloud_sql.go` (new)
- `internal/pricing/catalog_client.go` (extend with SQL SKU queries)
- `internal/plugin/plugin.go` (add the Cloud SQL estimate)
- `internal/plugin/plugin_test.go` (extend tests)

**Implementation Details**:

- Fetch the Cloud SQL SKUs from the Catalog API (MySQL, PostgreSQL, SQL Server)
- Find out from the recorded response whether an edition is priced per instance or per vCPU and memory
- Extract instance type from tags: `tags["instance_type"]` or `tags["class"]`
- Return an error if the instance type is not specified; do not assume one
- Support storage pricing separately (per GB-month)
- Calculate monthly: `instanceHourlyRate × 730 + storageGB × storageRate`

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestEstimateCloudSQL
# Should return correct monthly cost for db-f1-micro MySQL instance
# Should support storage size tags
```

**Dependencies**: P1.1, P1.2

---

## Phase 3: Advanced Features (Weeks 5-6)

Production-ready features: caching, region validation, metrics.

### P3.1: Pricing Cache with TTL

**ID**: `p3.1-pricing-cache-ttl`
**Description**: Cache Catalog API responses with configurable TTL to reduce API calls.

**Files Touched**:

- `internal/pricing/cache.go` (new)
- `internal/pricing/catalog_client.go` (integrate caching)

**Implementation Details**:

- In-memory cache with 24-hour default TTL
- Use `sync.Map` for thread-safe access
- Cache at three levels:
  1. Service metadata (24h TTL)
  2. SKU catalogs per service (24h TTL)
  3. Pricing queries (1h TTL)
- Emit INFO logs on cache hits (for debugging)
- Implement cache invalidation via environment variable (DEBUG mode)
- Store cache statistics (hits/misses) for monitoring

**Acceptance Check**:

```bash
go test -v ./internal/pricing/... -run TestPricingCache
# Second call should hit cache (verify log message)
# TTL should prevent stale data
```

**Dependencies**: P1.1, P1.3

---

### P3.2: Region Support Matrix

**ID**: `p3.2-region-support-matrix`
**Description**: Validate requested region against Catalog API and return clear errors.

**Files Touched**:

- `internal/plugin/plugin.go` (extend `Supports`)
- `internal/plugin/plugin_test.go` (add region validation tests)

**Implementation Details**:

- Query Catalog API for available regions per service
- Build matrix: `service → [supportedRegions]`
- Update Supports() to:
  - Return false if region not in matrix with reason
  - Return false if the provider is not `gcp`
  - Return true only if both provider and region are supported
- Cache region matrix (24h TTL)
- Log DEBUG message for each Supports() call

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestSupportsRegion
# Should return supported=true for valid region
# Should return supported=false for unsupported region with reason
```

**Dependencies**: P1.2

---

### P3.3: Graceful Error Responses

**ID**: `p3.3-error-responses`
**Description**: Return proper error codes and messages for all failure scenarios.

**Files Touched**:

- `internal/plugin/errors.go` (new)
- `internal/plugin/plugin.go` (update error handling)

**Implementation Details**:

- Define error helper functions:
  - `errorUnsupportedRegion(region string, supported []string) error`
  - `errorMissingSKU(sku string, region string) error`
  - `errorInvalidResource(missing []string) error`
  - `errorApiFailure(serviceName string, err error) error`
- Map to gRPC error codes:
  - `codes.InvalidArgument` for missing fields
  - `codes.FailedPrecondition` for unsupported region/SKU
  - `codes.Unavailable` for API failures
- Ensure all errors include context (region, SKU, etc.)

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestErrorResponses
# Should return correct error codes for each scenario
# Error messages should be human-readable and actionable
```

**Dependencies**: P2.1, P2.2, P2.3

---

## Phase 4: Testing & Integration (Weeks 7-8)

Comprehensive testing including integration with the FinFocus binary.

### P4.1: Integration Test Fixtures

**ID**: `p4.1-integration-fixtures`
**Description**: Create test Pulumi plan fixtures for integration testing.

**Files Touched**:

- `test/fixtures/` (new directory)
- `test/fixtures/gcp-simple-plan.json` (new)
- `test/fixtures/gcp-multi-resource-plan.json` (new)

**Implementation Details**:

- Create minimal Pulumi GCP plan JSON with:
  - Compute Engine instance (n1-standard-1 in us-central1)
  - Cloud Storage bucket (100GB Standard)
  - Cloud SQL instance (db-f1-micro)
- Validate plan syntax against Pulumi schema
- Document resource mappings: Pulumi type → plugin resource type
- Include comments explaining expected costs

**Acceptance Check**:

```bash
# Plans should be valid Pulumi plan JSON
jq '.' test/fixtures/gcp-simple-plan.json > /dev/null
# Should contain required fields for plugin processing
```

**Dependencies**: P2.1, P2.2, P2.3

---

### P4.2: Integration Tests with the FinFocus Binary

**ID**: `p4.2-integration-finfocus`
**Description**: Test plugin with the FinFocus core CLI using test fixtures.

**Files Touched**:

- `test/integration/gcp_plugin_test.go` (new)
- `test/integration/helpers.go` (new)

**Implementation Details**:

- Start plugin binary (subprocess with port capture)
- Connect via gRPC
- Call Name() and Supports() RPCs
- Call GetProjectedCost() for each resource in fixture
- Verify responses match expected costs (within 2% tolerance)
- Test gRPC connection lifecycle (startup, shutdown)
- Verify graceful shutdown on SIGTERM

**Acceptance Check**:

```bash
go test -v -tags=integration ./test/integration/...
# Should successfully estimate costs for all fixture resources
# Should handle plugin lifecycle correctly
```

**Dependencies**: P2.1, P2.2, P2.3, P4.1

---

### P4.3: Benchmark Tests

**ID**: `p4.3-benchmarks`
**Description**: Establish performance baselines for cost estimation.

**Files Touched**:

- `internal/plugin/plugin_bench_test.go` (new)
- `internal/pricing/client_bench_test.go` (new)

**Implementation Details**:

- Benchmark GetProjectedCost() for single resource (target: < 50ms p95)
- Benchmark concurrent requests (target: 100 req/s with < 100ms p99)
- Benchmark pricing lookup (target: < 1ms)
- Benchmark cache hits vs misses
- Store baseline results for regression detection

**Acceptance Check**:

```bash
go test -bench=. -benchmem ./internal/...
# Should meet all latency targets
# Memory allocations should be minimal (< 1KB per request)
```

**Dependencies**: P2.1, P2.2, P2.3, P3.1

---

## Phase 5: Registry & Release (Weeks 9-10)

Registry integration and automated releases.

### P5.1: Registry Entry

**ID**: `p5.1-registry-entry`
**Description**: Add the plugin to the FinFocus registry (`registry.json` in FinFocus core).

**Files Touched**:

- `../finfocus/internal/registry/registry.json` (extend, not in this repo)

**Implementation Details**:

- Add the entry described in "Registry entry" above, in the shape of the `azure-public` entry in that file. Set
  `supported_providers` to `["gcp"]`, `capabilities` to `["cost_projection"]`, and `asset_hints.asset_prefix` to
  `finfocus-plugin-gcp-public` with `version_prefix` false
- Wait for a release with assets that prices at least one paid resource type

- Coordinate with the FinFocus core team for registry PR

**Acceptance Check**:

- `finfocus plugin list --available` shows the entry
- `finfocus plugin install gcp-public` prints `Checksum verified (SHA256)`

**Dependencies**: P4.2 (integration tests passing)

---

### P5.2: Release Workflow

**ID**: `p5.2-release-workflow`
**Status**: The files exist and are tested locally. The first release has not run.
**Description**: Setup GitHub Actions for automated binary releases.

**Files Touched**:

- `.github/workflows/release.yml`
- `.goreleaser.yaml`
- `release-please-config.json`

**Implementation Details**:

- Use GoReleaser for cross-platform builds (macOS, Linux, Windows)
- Build binaries: finfocus-plugin-gcp-public (amd64, arm64)
- Create checksums.txt with SHA256
- Publish to GitHub Releases
- Use release-please for automated version bumping and changelog generation
- Validate binaries work before publishing

**Acceptance Check**:

```bash
goreleaser check
GORELEASER_CURRENT_TAG=v0.1.0 goreleaser release --snapshot --clean --skip=publish
```

Then the owner merges the Release Please pull request, and the checks in "Release steps" above pass. Release Please
creates the tag. Nobody creates or pushes one by hand.

**Dependencies**: P4.2

---

### P5.3: Installation Instructions

**ID**: `p5.3-install-docs`
**Description**: Document installation and usage in README.

**Files Touched**:

- `README.md` (extend)
- `docs/deployment.md` (extend)

**Implementation Details**:

- Add installation section to README:

```bash
finfocus plugin install gcp-public
```

- Document authentication: the Cloud Billing Catalog API needs an API key (see the owner input above)
- Document supported regions
- Document resource type format
- Add example usage with `finfocus cost projected`

**Acceptance Check**:

- README is clear and complete
- User can follow instructions to install and use plugin

**Dependencies**: P5.1, P5.2

---

## Phase 6: Documentation & Hardening (Weeks 11-12)

Final documentation and edge case handling with v0.7.0 features.

### P6.1: API Contract Documentation

**ID**: `p6.1-api-contract`
**Description**: Document plugin API contract and expectations.

**Files Touched**:

- `docs/api.md` (extend)
- `internal/plugin/plugin.go` (update godoc comments)

**Implementation Details**:

- Document GetProjectedCost input/output contract
- Document Supports() behavior for each provider/region
- Document error codes and meanings
- Document rate limiting behavior
- Document caching TTLs
- Include examples for each resource type

**Acceptance Check**:

- `docs/api.md` is comprehensive and accurate
- godoc comments are sufficient for `go doc` viewing

**Dependencies**: P2.1, P2.2, P2.3

---

### P6.2: Edge Case Handling

**ID**: `p6.2-edge-cases`
**Description**: Handle edge cases: nil inputs, empty tags, invalid regions.

**Files Touched**:

- `internal/plugin/plugin.go` (extend with validation)
- `internal/plugin/validation.go` (new)
- `internal/plugin/plugin_test.go` (extend tests)

**Implementation Details**:

- Nil request handling (return InvalidArgument error)
- Nil resource descriptor (return InvalidArgument error)
- Empty SKU (return clear error message)
- Missing tags (use reasonable defaults or return error)
- Invalid region format (return FailedPrecondition error)
- Concurrent access safety (no goroutine leaks, proper locking)
- Large cost values (no overflow, use float64 carefully)

**Acceptance Check**:

```bash
go test -v ./internal/plugin/... -run TestEdgeCases
# Should handle all edge cases gracefully
# No panics or segfaults
```

**Dependencies**: P2.1, P2.2, P2.3

---

### P6.3: Trace ID Propagation on Validation Failures (v0.7.0 Feature)

**ID**: `p6.3-trace-id-validation-logging`
**Description**: Use SDK trace ID helpers on validation failures and plugin errors (finfocus-spec v0.7.0 addition).

**Files Touched**:

- `internal/plugin/plugin.go` (use NewValidationError, TraceIDFromContext for plugin's own errors)
- `internal/plugin/plugin_test.go` (test that validation failures include host trace ID)

**Implementation Details**:

- **SDK does the validation logging**: The `pluginsdk.TracingUnaryServerInterceptorWithLogger()` (registered by `Serve()`)
  automatically:
  1. Extracts host trace ID from gRPC metadata (key: `x-finfocus-trace-id`)
  2. Validates it (32-char lowercase hex via `pricing.ValidateTraceID()`)
  3. Generates new one if missing/invalid via `GenerateTraceID()`
  4. Stores in context via `ContextWithTraceID()`
  5. Stamps onto returned `*ValidationError` via `stampValidationTrace()`
  6. Logs the error with trace ID via zerolog
- **Create validation errors**: Use `pluginsdk.NewValidationError(fieldName, constraint, actualValue, expectedValue)`
  to construct. Do NOT call `ValidationError()` function (does not exist). The interceptor automatically
  stamps `TraceID` field when returning the error.
- **On plugin's own errors** (not validation responses):
  - Extract host trace ID with `pluginsdk.TraceIDFromContext(ctx)` (returns empty if not in context)
  - Create child logger with trace ID using `pluginsdk.WithTrace(ctx, logger)`
  - Log plugin errors with structured trace ID: `withTraceLogger.Error().Msg("description")`
- **Never generate trace IDs in plugin**: Only the host generates them via `pluginsdk.GenerateTraceID()`.
  Plugin extracts the host's trace ID for logging only.
- **Validation error text**: When `ValidationError.Error()` is called, it automatically appends
  `trace_id=<id>` suffix if `TraceID` field is set (by interceptor).

**Acceptance Check**:

```bash
# Integration test: call plugin RPC with invalid input, provide trace_id in x-finfocus-trace-id metadata
# Should see host trace_id in ValidationError.Error() text: "field: constraint (...) trace_id=<32-hex>"
# Should see trace_id in plugin structured logs for that call (via WithTrace)
go test -v ./internal/plugin/... -run TestTraceIDValidationFailure
# Verify error response includes host trace ID (32-char lowercase hex), not generated UUID
```

**SDK Symbols Used**:

- `pluginsdk.NewValidationError(fieldName, constraint, actualValue, expectedValue string) *ValidationError`
- `pluginsdk.TraceIDFromContext(ctx context.Context) string`
- `pluginsdk.WithTrace(ctx context.Context, logger zerolog.Logger) zerolog.Logger`
- `pluginsdk.TracingUnaryServerInterceptorWithLogger()` (used by Serve, not called by plugin)

**Dependencies**: P2.1, P2.2, P2.3, P3.3

---

### P6.4: Logging Audit

**ID**: `p6.4-logging-audit`
**Description**: Review and standardize all log messages.

**Files Touched**:

- `internal/plugin/plugin.go` (review logging)
- `internal/pricing/client.go` (review logging)
- `cmd/finfocus-plugin-gcp-public/main.go` (review logging)

**Implementation Details**:

- Ensure all INFO logs are meaningful and actionable
- Ensure all ERROR logs include error details and recovery steps
- Ensure all DEBUG logs help troubleshoot issues
- No log spamming (debug only, structured fields)
- Consistent log field names across modules
- Test with `FINFOCUS_LOG_LEVEL=debug` to verify verbosity

**Acceptance Check**:

```bash
FINFOCUS_LOG_LEVEL=debug make build && ./finfocus-plugin-gcp-public
# Should log startup, pricing initialization, port announcement
# Should be readable and useful for debugging
```

**Dependencies**: P2.1, P2.2, P2.3, P6.3

---

## Open Questions

- **Environment variable for the Google API key**: not decided. P1.1 decides it.
- **OpenSpec 2.x**: 2.4.2 is out. The repository stays on 1.14.0, the version azure-public pins, so both plugins share
  one workflow. Moving is a separate decision for the family.

Closed: GO-2026-6443 (a server panic in gRPC v1.84.0) is fixed by gRPC v1.85.0 and later. This repository uses v1.86.0,
and govulncheck is a blocking CI step.

---

## v0.1.0 Completion Criteria

All phases must be complete for release:

- [x] Skeleton complete (infrastructure)
- [ ] Phase 1: Pricing data infrastructure (API client, indexing)
- [ ] Phase 2: Resource estimation (Compute, Storage, SQL, cost breakdown)
- [ ] Phase 3: Advanced features (caching, region validation, errors)
- [ ] Phase 4: Testing (fixtures, integration, benchmarks)
- [ ] Phase 5: Release (CI/CD, docs). The registry entry (P5.1) follows the release, because it needs the assets
- [ ] Phase 6: Documentation & hardening (contracts, edge cases, trace ID, logging)

## Success Metrics

1. **Functionality**: Plugin correctly estimates costs for GCP resources
2. **Performance**: < 100ms for GetProjectedCost RPC calls
3. **Reliability**: 100% uptime in integration tests
4. **Maintainability**: All linting passes, 80%+ test coverage
5. **Usability**: Clear documentation, easy installation

## Future Enhancements (Post-v0.1.0)

- [ ] FOCUS cost and usage columns
- [ ] Cost allocation lineage metadata
- [ ] Committed Use Discounts (CUDs)
- [ ] Sustained Use Discounts (SUDs)
- [ ] Custom machine type pricing
- [ ] GPU and TPU resource types
- [ ] Network egress costs
- [ ] Running-cost estimate from list price in `GetActualCost` (never billed spend; see CONTEXT.md)
- [ ] Carbon footprint estimation
- [ ] Multi-region deployments
- [ ] Terraform support
- [ ] Budget alert integration

## Notes for Implementers

- Each task should be merged independently to main
- Run `make verify` before every commit
- Do not edit CHANGELOG.md; Release Please writes it from the commit messages
- Coordinate with the FinFocus core team on registry changes
- Plan a behavior change with OpenSpec (see CLAUDE.md), and note a deviation from this plan in the change
