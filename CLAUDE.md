# CLAUDE.md

Guidance for Claude Code, and for any coding agent, in `finfocus-plugin-gcp-public`.

## Project Overview

A FinFocus plugin that estimates Google Cloud costs from public list prices. FinFocus core starts it
as a child process and calls `finfocus.v1.CostSourceService` over gRPC. Its one name is `gcp-public`.

**State:** the plugin prices the Compute Engine machine types whose price was checked against Google's
pages (`internal/pricing/machines.go`) and quotes two free types: VPC firewall rules and Cloud Routers
(`internal/pricing/zerocost.go`). Cloud Storage and Cloud SQL answer unsupported. [ROADMAP.md](./ROADMAP.md) has the
priorities and links the GitHub issues, and [CONTEXT.md](./CONTEXT.md) the boundaries.

## Commands

Tools are pinned in `mise.toml`. Run `make ensure` once. Outside an activated mise shell, prefix a
target: `mise exec -- make lint`.

```bash
make build             # Build ./finfocus-plugin-gcp-public
make test              # Go tests; make test-race adds the race detector
make lint              # vet, golangci-lint, markdownlint, OpenSpec, Vale, actionlint
make spec-check        # Validate the specs and run every test they name
make vuln              # govulncheck
make release-check     # goreleaser check
make verify            # Every local gate; run it before a commit
make test-integration  # Adds tests tagged integration

go test -v ./internal/plugin/... -run TestName   # One test
```

Every step of `make lint` can fail the target. Vale fails it on error-level findings only and prints
the rest as warnings.

## Code Style

- Go 1.27.1 is the language version in `go.mod`. `mise.toml` pins the newer 1.27.5 toolchain, so
  govulncheck reports no fixed standard-library issue.
- Return errors; do not panic. Do not ignore an error.
- Log with `zerolog` to stderr, with structured fields. Print nothing to stdout: the SDK writes the
  one `PORT=<n>` line there.
- Use `math/rand/v2`, not `math/rand`.
- Tests use testify, are table-driven for variations, and never use the network.

## Layout

```text
cmd/finfocus-plugin-gcp-public/main.go   Entry point: flags, logger, server, update-prices
internal/plugin/info.go                  Name, provider, capabilities
internal/plugin/plugin.go                RPC methods
internal/plugin/version.go               The only version source
internal/pricing/zerocost.go             Free resource types, each with its Google source
internal/pricing/client.go               Loads the saved lists, prices a machine type
internal/pricing/machines.go             Machine types and the checked series table
internal/pricing/rates.go                vCPU and memory rates from the SKUs
internal/catalog/                        gcloud login, download, and saved lists
internal/*_test.go                       Release and registry guard tests
```

## Behavior Rules

- `Supports` answers false with a reason for a type that has no price. `GetProjectedCost` returns an
  error for it. Never return `$0` for a missing price: core reads `$0` as a real price.
- Resource types match by exact Pulumi token or short form, never by substring.
- A type joins the free table only with an explicit Google statement that it is free. Record the URL,
  the date read, and what is billed separately. A page that lists no price is not enough, so
  `compute/network` and `compute/subnetwork` stay unsupported (see [CONTEXT.md](./CONTEXT.md)).
- Error codes are gRPC status codes. A missing resource, a provider other than `gcp`, an unknown type,
  and Compute Engine without a SKU or region are `InvalidArgument`. A machine type without a price is
  `NotFound`. Cloud Storage and Cloud SQL are `Unimplemented`. Core's
  `GetProjectedCost_InvalidResource` check accepts only `NotFound` or `InvalidArgument` for an unknown
  type, so do not change that one to `Unimplemented`.
- Capabilities are listed explicitly in `Info`. Without the list, the SDK infers actual costs and
  pricing specs from methods that only return `Unimplemented`, and conformance fails.

## Pricing Data

- `update-prices` downloads the lists with the user's `gcloud` login: SKUs from
  `https://cloudbilling.googleapis.com/v1/services/{id}/skus`, with the service ID found by display
  name, and machine types from the Compute Engine API. The server never uses the network.
- The files in the user's cache folder (`os.UserCacheDir()`) hold Google's entries unchanged. Do not
  reduce them: a new feature should need only new lookup code.
- List machine types zone by zone. On 2026-12-29 the aggregated list, and `gcloud compute
  machine-types list`, left out about 500 of 38,633 entries without a warning.
- Google bills
  [each vCPU and each GB of memory separately](https://cloud.google.com/compute/all-pricing). Only the
  wording of a SKU, such as `N2 Instance Core running in Americas`, links it to a machine series.
- Guessing from that wording gives wrong prices. `m4-ultramem-224` has its own rate, and
  so has `h4d-megamem-192`. `n1-megamem-96` is an old name of a memory-optimized type. So `checkedSeries`
  lists exact families, not name prefixes. Before you add one, compare all its types with
  [Google's pages](https://cloud.google.com/products/compute/pricing), in every region: some types are
  not sold in `us-central1`, and the page source holds the prices of all regions. A match with another tool is not
  enough: `gcosts` gives `m4n-ultramem-224` the ordinary M4N rate.
- `c3d-highcpu` estimates are 0.4% below Google's page, which rounds the memory up.
- Test against recorded real responses with the project ID removed, never hand-written ones. Tests set
  `XDG_CACHE_HOME`, so the binary tests need Linux.

## OpenSpec

OpenSpec is the change process. The CLI is pinned in `mise.toml` as `npm:@fission-ai/openspec`; run it
as `mise exec -- openspec ...`.

- `openspec/specs/<capability>/spec.md` is current behavior only. Each requirement ends with one
  `Tested by: TestA, TestB` line, or `Tested by: none (reason)`. `scripts/check-spec-tests.sh` fails
  when the line is missing or a named test is missing, skipped, or failing.
- A behavior change goes through propose, apply, verify, and archive (the `openspec-*`
  skills, or `/openspec` with a plain request). Archive lands in the same commit as the code. A contained fix that changes no
  requirement skips OpenSpec. `/pick-issue` routes between the two.
- `openspec/config.yaml` holds the project's rules, and they win when documents disagree. `context`
  reaches every step as required input, and `rules` one artifact. OpenSpec labels `operations` guidance
  advisory, so a rule that must hold belongs in `context`. Read the file before a direct fix too. There is no separate constitution.
- Quote every rule. An unquoted one with a colon parses as a mapping, and OpenSpec drops that whole
  list with only a warning. Preview a prompt with `openspec instructions <artifact> --change <name>`.
- `openspec init --scope project` wrote the skills to `.agents/skills/openspec*`, with links from
  `.claude/skills/`. Refresh them with `openspec update`, not by hand. The 12 workflows come from the
  user-level OpenSpec profile (`custom`, all workflows); a `core` profile would remove some.
- The version is 2.x here, while azure-public still pins 1.14.0. OpenSpec 2.x has no `/opsx:*` commands.

The `finfocus-plugin-dev` and `finfocus-plugin-upgrade` skills in `.agents/skills/` and
`.claude/skills/` are copies from `rshade/finfocus`. `skills-lock.json` records their source. Do not
edit the copies.

## Conformance

`TestSDKConformance_FreeResource_PassesEveryLevel` runs the SDK suite at all three levels with the
first entry of the free resource table. Core has its own suite, which runs the binary:

```bash
make build
finfocus plugin conformance --provider gcp --resource-type compute/firewall \
  ./finfocus-plugin-gcp-public
finfocus plugin conformance --provider gcp --resource-type compute/instance \
  --sku n2-standard-4 --region us-central1 ./finfocus-plugin-gcp-public
```

Know its limits:

- The plugin needs a price list to start, so run `./finfocus-plugin-gcp-public update-prices` once first.
- Passing proves the protocol, not pricing. No price is checked.
- Always pass `--provider` and `--resource-type`. The built-in probe is an AWS instance, so without
  them core also skips `GetProjectedCost_ValidResource` and `Batch_Handling`.
- Three checks always skip here: `GetProjectedCost_PermissionDenied`, `_InternalError`, and
  `_Unavailable`. They run only with core's built-in AWS probe.
- `finfocus plugin certify` cannot pass here. It counts a skip as a failure and has no `--provider`
  flag.

## Manifests

`manifest.json` and `manifest.yaml` are generated from `Info`, the free resource table, and
`compute/instance`. Regenerate them after a change to any of these, or after a `finfocus-spec` upgrade:

```bash
go test ./internal/plugin -run TestManifest_CommittedFiles -update-manifest
```

`TestManifest_CommittedFiles_MatchPlugin` compares them byte for byte.

## Releases

Read [docs/releasing.md](./docs/releasing.md) before you touch release tooling. It is
ask-first.

- `internal/plugin/version.go` is the only version source. Release Please bumps it and both manifests
  through `extra-files` in `release-please-config.json`; keep the `x-release-please-version` comment.
  `main.go` takes its version from there, and GoReleaser overrides it with `-X main.version`.
- Release Please owns `CHANGELOG.md`, `.release-please-manifest.json`, the tag, and the release. Do
  not edit or create them by hand. The manifest stays at `0.0.0` until the first release PR merges.
- Tags are plain `vX.Y.Z`. `release.yml` rejects anything else.
- `release.yml` installs Go from the `mise.toml` pin, not from `go.mod`, whose 1.27.1 has known
  standard-library vulnerabilities that govulncheck in CI would not see.
- `.goreleaser.yaml` has no `release:` section, so GoReleaser keeps the notes Release Please wrote.
- A squash merge makes the pull request description the commit body, and Release Please parses it. Keep
  shell blocks out of it.

### Release Token

`release-please.yml` uses the repository secret `RELEASE_PLEASE_TOKEN`. Events made with the default
`GITHUB_TOKEN` do not start other workflows, so without this token a release PR runs no checks and a
release gets no binaries.

- **Kind:** a fine-grained personal access token, limited to this repository.
- **Scopes:** Contents, Pull requests, and Issues read and write; Metadata read.
- **Expiry:** GitHub shows the date on the token's settings page. When it passes, `Release Please` fails
  with `Bad credentials`. A missing secret fails with `Input required and not supplied: token`.
  There is no fallback to `GITHUB_TOKEN`, because an expired token is still a non-empty value and the
  fallback would never apply.
- **Rotation:** the owner regenerates the token, updates the secret under Settings, Secrets and
  variables, Actions, and runs `Release Please` with `workflow_dispatch` to confirm. Agents never read
  or set it.

Issue [#23](https://github.com/rshade/finfocus-plugin-gcp-public/issues/23) tracks adding the secret and the first release.

## Prose and Markdown

- Vale uses the tracked vocabulary `.vale/styles/config/vocabularies/FinFocus/accept.txt`. An entry
  also sets casing: write a proper name exactly, and give an ordinary word `(?i)`. Put identifiers in
  code spans.
- Vale and markdownlint skip generated files. The list is in the `Makefile`,
  `.github/workflows/lint-prose.yml`, and `.markdownlint-cli2.jsonc`; change all three together.
  markdownlint also skips the delta specs in `openspec/changes/**/specs/`, whose format breaks MD041.
  Vale still reads those.

## Workflows

- **Work a roadmap issue:** `/pick-issue [N]` (`.claude/commands/pick-issue.md`, with a Codex wrapper
  in `.agents/skills/pick-issue/`).
- **Reviews:** review locally before a push. Never request a GitHub Copilot review.

## Related Repositories

- [FinFocus](https://github.com/rshade/finfocus): the CLI and plugin host
- [`finfocus-spec`](https://github.com/rshade/finfocus-spec): the protocol and the Go SDK. Protocol
  changes start there
- [finfocus-plugin-azure-public](https://github.com/rshade/finfocus-plugin-azure-public): the closest
  reference. It uses OpenSpec and ships a single binary
- [finfocus-plugin-aws-public](https://github.com/rshade/finfocus-plugin-aws-public): the multi-region
  reference
