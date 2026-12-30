# Configuration

The plugin has one command, one flag, and a few environment variables. FinFocus core sets what it needs; you set
these when you run the binary yourself.

## Flag

| Flag | Default | Description |
| --- | --- | --- |
| `--port` | `0` | Port for the gRPC server. `0` picks a free port. FinFocus core passes this flag. |

## Environment Variables

| Variable | Default | Description |
| --- | --- | --- |
| `FINFOCUS_PLUGIN_PORT` | unset | Port for the gRPC server when `--port` is not given. A value that is not a positive number is ignored. |
| `FINFOCUS_LOG_LEVEL` | `info` | Log level: `trace`, `debug`, `info`, `warn`, or `error`. An unknown value means `info`. |
| `FINFOCUS_PLUGIN_WEB_ENABLED` | `false` | `true` also serves the Connect and gRPC-Web protocols on the same port. No cross-origin request is allowed. |

Older names still work and log a warning: `PORT` and `PULUMICOST_PLUGIN_PORT` for the port,
`PULUMICOST_LOG_LEVEL` and `LOG_LEVEL` for the log level. Do not use them in new setups.

The plugin takes the first port it finds, in this order: `--port`, `FINFOCUS_PLUGIN_PORT`,
`PULUMICOST_PLUGIN_PORT`, `PORT`, then a free port.

## Price List

`finfocus-plugin-gcp-public update-prices` downloads Google's public lists and exits. It takes the login
and the project from `gcloud`, so `gcloud auth login` and `gcloud config set project PROJECT_ID` come
first. The project needs the Compute Engine API.

The files go in the user's cache folder:

| System | Folder |
| --- | --- |
| Linux | `$XDG_CACHE_HOME/finfocus-plugin-gcp-public`, or `~/.cache/finfocus-plugin-gcp-public` |
| macOS | `~/Library/Caches/finfocus-plugin-gcp-public` |
| Windows | `%LocalAppData%\finfocus-plugin-gcp-public` |

| File | Holds | Read by the plugin |
| --- | --- | --- |
| `compute-engine-skus.json` | Compute Engine prices | Yes |
| `compute-machine-types.json` | vCPUs and memory of each machine type, by zone | Yes |
| `cloud-storage-skus.json` | Cloud Storage prices | Not yet |
| `cloud-sql-skus.json` | Cloud SQL prices | Not yet |

Each file holds Google's entries unchanged, with the download time. When a download fails, the command
exits 1 and the old files stay. The login is never saved.

The plugin reads the files once at launch. When one of the two it reads is missing or damaged, it logs the command to run
and exits 1.

## Output

- **stdout** carries one line, `PORT=<n>`, and nothing when the plugin can't start. FinFocus core reads it to find the server.
- **stderr** carries the logs, one JSON object per line, with `plugin_name` and `plugin_version`.
  The one exception is the SDK warning about a legacy variable, such as `LOG_LEVEL` or `PULUMICOST_*`, which has neither and
  ignores the log level.

The server listens on 127.0.0.1 only.
