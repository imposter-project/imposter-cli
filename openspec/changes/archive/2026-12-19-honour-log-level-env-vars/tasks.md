# Tasks

## 1. Log level resolution

- [x] 1.1 Add `ResolveLogLevel` and `DefaultLogLevel` to `internal/logging/logger.go`, applying flag, `IMPOSTER_CLI_LOG_LEVEL`, `LOG_LEVEL`, then `debug`, and treating empty or whitespace-only values as not set; verify with table-driven tests in `internal/logging/logger_test.go`
- [x] 1.2 Add `NormaliseLogLevel`, applied by `ResolveLogLevel`, which ignores case and surrounding whitespace, accepts `warning` as `warn` and maps anything outside the five supported levels to `debug`; verify with `TestNormaliseLogLevel` and the normalisation cases in `TestResolveLogLevel`
- [x] 1.3 Use `ResolveLogLevel` for start-up resolution in `main.go` and verify `go build ./...` succeeds

## 2. Flag handling

- [x] 2.1 Keep `--log-level`'s `debug` default and make `initLogging` in `cmd/root.go` apply the resolved level, using `Changed` to tell an explicit flag from the default, to the logger and `config.Config.LogLevel`; verify with `Test_initLogging` and the `rootCmd` tests in `cmd/root_test.go`, which reset the flag to its declared default between tests, confirming they fail against the previous behaviour only where the behaviour changed
- [x] 2.2 Register `initLogging` before `initConfig` in `cobra.OnInitialize`; verify with `Test_rootCmd_logLevelFlagAppliesWhilstReadingConfig`, confirming it fails with the previous order
- [x] 2.3 Verify end to end with the built binary and a CLI configuration file present that `LOG_LEVEL=trace imposter workspace list` logs trace messages, that `LOG_LEVEL=" TRACE "` does too, and that `--log-level info` suppresses all of them

## 3. Verification

- [x] 3.1 Run `make test` and confirm the only failures are the existing Docker-dependent tests when no Docker daemon is available
- [x] 3.2 Run `npx openspec validate --all --strict` and confirm it passes

## Workflow follow-up

- Archive the change before merging, so that `openspec/specs/cli-configuration/spec.md` is updated.
