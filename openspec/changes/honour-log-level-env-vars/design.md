# Design

## Context

See proposal.md for motivation. The log level is set in two places: `main.go` resolves it from `LOG_LEVEL`, `IMPOSTER_CLI_LOG_LEVEL` or `debug` before Cobra runs, so that anything logged during start-up uses it; `cmd/root.go` then applies `--log-level` in a `cobra.OnInitialize` hook once flags are parsed, and also sets `config.Config.LogLevel`, which `imposter up` passes to engines as `IMPOSTER_LOG_LEVEL`. Because the flag defaulted to `debug`, the second step always ran and discarded the first.

## Goals / Non-Goals

**Goals:**
- One place that defines the precedence (flag, `LOG_LEVEL`, `IMPOSTER_CLI_LOG_LEVEL`, `debug`), used both at start-up and after flag parsing.
- `config.Config.LogLevel` always reflects the effective level.

**Non-Goals:**
- Changing how an unrecognised level is handled. The CLI still falls back to `debug`, and the unrecognised value is still passed to engines in upper case, as before.
- Reading the log level from the CLI configuration file.

## Decisions

- **Detect an explicit flag with `Changed`, and give the flag an empty default.** `initLogging` checks `rootCmd.PersistentFlags().Changed("log-level")`, which is true whether the flag is passed to the root command or a subcommand, because Cobra shares the persistent flag's definition. The empty default means the help text no longer advertises a fixed `debug` default; it describes the fallback order instead. Alternative considered: keep the `debug` default and rely on `Changed` alone. That works, but the help output (`(default "debug")`) would be misleading when an environment variable is set.
- **Resolve the level in `internal/logging`.** A `ResolveLogLevel(flagValue, flagChanged)` function owns the precedence and the default, and is called from both `main.go` (with no flag) and `initLogging`. Alternative considered: re-reading the environment in `cmd/root.go` only. That would duplicate the variable names and default that `main.go` also needs.
- **An explicitly passed empty value falls back to the environment.** `--log-level ""` is treated as not set, rather than as an unrecognised level.

## Risks / Trade-offs

- [Users with `LOG_LEVEL` set for other tools now get that level in the CLI and engines] → This is the documented behaviour; passing `--log-level` restores a fixed level.
- [`Changed` is package-level state that persists between in-process executions of the root command] → Only affects tests that execute `rootCmd` repeatedly; the new tests reset it.
