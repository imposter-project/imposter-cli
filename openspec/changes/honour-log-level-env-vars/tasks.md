# Tasks

## 1. Log level resolution

- [x] 1.1 Add `ResolveLogLevel` and `DefaultLogLevel` to `internal/logging/logger.go`, applying flag, `LOG_LEVEL`, `IMPOSTER_CLI_LOG_LEVEL`, then `debug`; verify with table-driven tests in `internal/logging/logger_test.go`
- [x] 1.2 Use `ResolveLogLevel` for start-up resolution in `main.go` and verify `go build ./...` succeeds

## 2. Flag handling

- [x] 2.1 Give `--log-level` an empty default with help text describing the fallback order, and make `initLogging` in `cmd/root.go` apply the resolved level to the logger and `config.Config.LogLevel`; verify with `Test_initLogging` and the `rootCmd` tests in `cmd/root_test.go`, confirming they fail against the previous behaviour
- [x] 2.2 Verify end to end with the built binary that `LOG_LEVEL=trace imposter workspace list` logs trace messages and that `--log-level info` suppresses them

## 3. Verification

- [x] 3.1 Run `make test` and confirm the only failures are the existing Docker-dependent tests when no Docker daemon is available
- [x] 3.2 Run `npx openspec validate --all --strict` and confirm it passes

## Workflow follow-up

- Archive the change before merging, so that `openspec/specs/cli-configuration/spec.md` is updated.
