# AGENTS.md

Guidance for coding agents in `finfocus-plugin-gcp-public`, a FinFocus cost plugin for Google Cloud.
[CLAUDE.md](./CLAUDE.md) has the detail behind each section, [CONTEXT.md](./CONTEXT.md) the scope,
and [`openspec/config.yaml`](./openspec/config.yaml) the rules that win when documents disagree.

## Current State

The plugin prices Compute Engine machine types that were checked against Google's pages, and quotes VPC
firewall rules and Cloud Routers, which are free. Cloud Storage and Cloud SQL are unsupported. Do not
describe them as working.

## Commands

| Task | Command |
| --- | --- |
| Install the pinned tools | `make ensure` |
| Build | `make build` |
| Test | `make test`, or `make test-race` |
| One test | `go test ./internal/plugin/... -run TestName` |
| Lint everything | `make lint` |
| Check the specs and the tests they name | `make spec-check` |
| Every local gate | `make verify` |

Tools come from `mise.toml`. Outside an activated mise shell, prefix a command with `mise exec --`.

## Rules

- Never invent a price, a SKU, or a Google response. An unpriced type is unsupported in `Supports`
  and an error in `GetProjectedCost`, never `$0`.
- Use Google's public lists only, never billing-account data. Only `update-prices` calls Google, with
  the user's `gcloud` login. Never log or save the token.
- Do not commit a price list. Test fixtures hold a few recorded entries.
- Write the failing test first. Do not delete, skip, or loosen a check to get a passing run.
- Print nothing to stdout. The SDK writes the one `PORT=<n>` line. Logs go to stderr with `zerolog`.
- Do not edit `CHANGELOG.md`, `.release-please-manifest.json`, or the version line, and do not
  create a tag. Release Please owns them.
- Do not edit `manifest.json` or `manifest.yaml` by hand. Regenerate them as
  [CLAUDE.md](./CLAUDE.md#manifests) describes.
- Do not request a GitHub Copilot review. Review locally before a push.
- Commit only when asked, with a Conventional Commit message.

## Change Process

A behavior change goes through OpenSpec; a contained fix that changes no requirement does not.
See [CLAUDE.md](./CLAUDE.md#openspec). Run the CLI as `mise exec -- openspec ...`.

## Skills

- `.agents/skills/pick-issue/`: work one roadmap issue from claim to pull request.
- `.agents/skills/finfocus-plugin-dev/`: add or change pricing logic.
- `.agents/skills/finfocus-plugin-upgrade/`: move to a newer `finfocus-spec`.

The OpenSpec skills are in `.agents/skills/openspec*`. Read those `SKILL.md` files when your agent
has no copy of its own.
