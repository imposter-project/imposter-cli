# Design

## Context

See proposal.md for motivation. The log level is set in two places: `main.go` resolves it from `LOG_LEVEL`, `IMPOSTER_CLI_LOG_LEVEL` or `debug` before Cobra runs, so that anything logged during start-up uses it; `cmd/root.go` then applies `--log-level` in a `cobra.OnInitialize` hook once flags are parsed, and also sets `config.Config.LogLevel`, which `imposter up` passes to engines as `IMPOSTER_LOG_LEVEL`. Because the flag defaulted to `debug`, the second step always ran and discarded the first.

## Goals / Non-Goals

**Goals:**
- One place that defines the precedence (flag, `LOG_LEVEL`, `IMPOSTER_CLI_LOG_LEVEL`, `debug`), used both at start-up and after flag parsing.
- `config.Config.LogLevel` always reflects the effective level, and is always one the CLI recognises, so the CLI and mock engines agree.

**Non-Goals:**
- Reading the log level from the CLI configuration file.

## Decisions

- **Detect an explicit flag with `Changed`, and give the flag an empty default.** `initLogging` checks `rootCmd.PersistentFlags().Changed("log-level")`, which is true whether the flag is passed to the root command or a subcommand, because Cobra shares the persistent flag's definition. The empty default means the help text no longer advertises a fixed `debug` default; it describes the fallback order instead. Alternative considered: keep the `debug` default and rely on `Changed` alone. That works, but the help output (`(default "debug")`) would be misleading when an environment variable is set.
- **Resolve the level in `internal/logging`.** A `ResolveLogLevel(flagValue, flagChanged)` function owns the precedence and the default, and is called from both `main.go` (with no flag) and `initLogging`. Alternative considered: re-reading the environment in `cmd/root.go` only. That would duplicate the variable names and default that `main.go` also needs.
- **An explicitly passed empty value falls back to the environment.** `--log-level ""` (or whitespace only) is treated as not set, rather than as an unrecognised level. The same applies to an empty or whitespace-only environment variable.
- **Normalise the resolved level to a fixed set.** `ResolveLogLevel` passes the chosen value through `NormaliseLogLevel`, which parses it with logrus (so case is ignored and `warning` is accepted) after trimming whitespace, and maps it to one of `trace`, `debug`, `info`, `warn` or `error`; anything else becomes `debug`. Before this change, engines received `DEBUG` unless the flag was passed, so an unrecognised value only reached them when typed explicitly; now that a generic variable such as `LOG_LEVEL` reaches engines, passing it through verbatim (for example `WARNING` or ` INFO`) risks the engine misreading it. Alternative considered: pass logrus's own name for the level. Rejected because logrus names `warn` as `warning`, which is not the engine's spelling, and `fatal`/`panic` are outside the levels the CLI documents. A matched-but-unsupported level falls back to `debug`, the same as an unrecognised one, rather than being approximated (for example `fatal` as `error`), so that the documented set of five levels is the whole contract.
- **Apply the log level before reading the configuration file.** `cobra.OnInitialize` runs its functions in order, and `initConfig` logs at trace level when it finds a configuration file. `initLogging` is registered first so that this message honours an explicit flag. `initLogging` only reads the flag and environment variables, not the configuration file, so it does not depend on `initConfig`.

## Risks / Trade-offs

- [Users with `LOG_LEVEL` set for other tools now get that level in the CLI and engines] → This is the documented behaviour; passing `--log-level` restores a fixed level.
- [`fatal` or `panic` set by a user, previously honoured, now gives `debug`] → Neither was documented or offered in completion; `error` is the quietest supported level.
- [`Changed` is package-level state that persists between in-process executions of the root command] → Only affects tests that execute `rootCmd` repeatedly; the new tests reset it.
