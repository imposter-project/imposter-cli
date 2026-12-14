# Proposal

## Why

The README says the CLI's log level can be set with the `LOG_LEVEL` environment variable, and the CLI reads `LOG_LEVEL` and `IMPOSTER_CLI_LOG_LEVEL` at start-up. However, the global `--log-level` flag has a default of `debug` and its value is applied unconditionally once flags are parsed, so the environment variables are overridden for every command: `LOG_LEVEL=trace imposter workspace list` runs at `debug`. The mock engine's `IMPOSTER_LOG_LEVEL` is overridden in the same way.

## What Changes

- An explicitly passed `--log-level` flag determines the log level.
- When the flag is not passed, the `LOG_LEVEL` environment variable, or else `IMPOSTER_CLI_LOG_LEVEL`, determines the log level, as documented.
- When neither the flag nor an environment variable is set, the log level remains `debug`.
- The effective log level, in upper case, is passed to mock engines started by `imposter up` as `IMPOSTER_LOG_LEVEL` (unless set explicitly), so engines also follow the environment variables.
- Log levels from the flag or environment variables are normalised before use: case and surrounding whitespace are ignored, `warning` is accepted as `warn`, and anything else outside `trace`, `debug`, `info`, `warn` and `error` falls back to `debug`. This matters now that a generic variable such as `LOG_LEVEL`, which other tools also set, reaches mock engines; previously an unrecognised value could be passed to engines verbatim.
- **BREAKING** (minor): `fatal` and `panic`, which were never documented or offered in completion but were previously honoured by the CLI, now fall back to `debug`.
- Messages logged whilst the CLI configuration file is read now honour an explicitly passed `--log-level`; previously they used the environment's level.
- The flag's help text describes the fallback order rather than showing a fixed default of `debug`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli-configuration`: the "Log level flag" requirement no longer states that the flag itself defaults to `debug`; the "Log level environment variables" requirement changes so that the environment variables apply whenever `--log-level` is not passed explicitly, rather than being overridden by the flag's default, and so that the effective level applies whilst the configuration file is read; a new "Log level normalisation" requirement defines how levels are matched and what an unrecognised level yields.

## Impact

- Code: `cmd/root.go` (flag registration and `initLogging`), `internal/logging/logger.go` (shared log level resolution), `main.go` (start-up resolution).
- Users who set `LOG_LEVEL` or `IMPOSTER_CLI_LOG_LEVEL` will now see that level take effect for the CLI and for engines started by `imposter up`; previously these variables only affected messages logged before flags were parsed.
- No change to the flag's name, accepted values or shell completion.
