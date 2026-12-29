# Releasing

These are the release rules for the FinFocus plugin family. Each one comes from a release that failed in
another plugin. Release tooling is ask-first: change it only when the task says so.

## Release Please settings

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

## GoReleaser settings

The release uploads archives and `checksums.txt` only, as aws-public and azure-public do:

- No `dockers`, `dockers_v2`, `homebrew_casks`, `brews` or `nfpms` section, and no deb or rpm. `release.yml` has
  no registry login, no `packages: write` and no tap token. opencost's config had all three and its package
  scripts never existed.
- No other workflow publishes a container image. vantage kept a tag-triggered `docker.yml` that built a missing
  Dockerfile, so every release run was red even though GoReleaser succeeded. A test in `internal/` fails on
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
working config. The tests in `internal/release_config_test.go` fail when a setting above is wrong. When you
add a setting, add its check, and reintroduce the defect once to see the test fail.

## Workflow files and the release token (`RELEASE_PLEASE_TOKEN`)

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
`||` does not rescue it (opencost: 16 of 16 runs failed). [CLAUDE.md](../CLAUDE.md#release-token) has the scopes, the expiry, and the rotation steps.

## Steps for a Release

- Merge the release PR, then check: the tag is plain `vX.Y.Z`, the GoReleaser run is green, and
  `gh release view vX.Y.Z --json assets --jq '.assets | length'` is above 0. A merged release PR is not a release.
- Recovery if the tag or the run is wrong: never hand-create a tag. The owner deletes the bad release and tag,
  then re-runs `release.yml` with the existing tag (`workflow_dispatch`). To make Release Please create the release
  again, its docs describe re-triggering with the labels `autorelease: pending` and `release-please:force-run` on
  the merged release PR (documented for a PR stuck at `autorelease:closed`; not confirmed for `tagged`, so
  treat it as untested). A tag points at the release PR's merge commit, so fixes merged afterwards ship in the next release.
- Release tooling (GoReleaser, Release Please, the release workflow) is ask-first: change it only when the task or
  the invocation says so. The agent never deletes or moves a tag or release.
