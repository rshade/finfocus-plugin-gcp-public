# Configuration

The plugin reads one flag and a few environment variables. FinFocus core sets what it needs; you set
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

## Google API Key

The plugin reads no key today, because it does not call Google yet. Prices from the Cloud Billing
Catalog API will need one:
[Google requires an API key for every call](https://cloud.google.com/billing/v1/how-tos/catalog-api).
The name of the environment variable is not decided. The release that adds the first price will
document it here.

## Output

- **stdout** carries one line, `PORT=<n>`. FinFocus core reads it to find the server.
- **stderr** carries the logs, one JSON object per line, with `plugin_name` and `plugin_version`.
  The one exception is the SDK warning about a legacy variable, such as `LOG_LEVEL` or `PULUMICOST_*`, which has neither and
  ignores the log level.

The server listens on 127.0.0.1 only.
