# Deployment

FinFocus core starts the plugin as a child process. There is no server to run, no container image,
and no published release yet, so you build it from source.

## Install a Local Build

Core looks for `finfocus-plugin-<name>` under `~/.finfocus/plugins/<name>/<version>/`.

```bash
make build

VERSION="$(sed -n 's/^const Version = "\(.*\)".*/\1/p' internal/plugin/version.go)"
DIR="${FINFOCUS_HOME:-$HOME/.finfocus}/plugins/gcp-public/$VERSION"
mkdir -p "$DIR"
cp finfocus-plugin-gcp-public "$DIR/"
printf '{"name": "gcp-public", "version": "%s"}\n' "$VERSION" > "$DIR/plugin.manifest.json"
```

Download the prices once. The plugin doesn't start without them, and
[configuration.md](./configuration.md#price-list) has the details:

```bash
"$DIR/finfocus-plugin-gcp-public" update-prices
```

Then check that core can see it and start it:

```bash
finfocus plugin list
finfocus plugin validate
```

To try it without touching your own setup, point `FINFOCUS_HOME` at an empty directory first.

`plugin.manifest.json` is the small file core reads. It is not the `manifest.json` in this
repository, which describes the plugin for the FinFocus registry.

## Remove It

```bash
rm -r "${FINFOCUS_HOME:-$HOME/.finfocus}/plugins/gcp-public"
```

## Published Releases

When a version is released, its GitHub release will carry archives for Linux, macOS, and Windows on
amd64 and arm64, with a `checksums.txt` file.
