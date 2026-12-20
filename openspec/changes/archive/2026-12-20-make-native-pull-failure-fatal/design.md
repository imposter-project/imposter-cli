# Design

## Context

See proposal.md for motivation. The Docker engine (`internal/engine/docker/engine.go`) and JVM engine (`internal/engine/jvm/engine.go`) already call `logger.Fatal(err)` when `engine.EnsureProvided` fails in `startWithOptions`. The native engine (`internal/engine/native/engine.go`) instead logs the error with `logger.Errorf` and returns `false`. Both `Start` and `Restart` go through `startWithOptions`, and `Restart` uses `engine.RestartOptions`, which sets `PullSkip`; `EnsureProvided` only re-provisions on restart when the provider is not satisfied, so a restart normally does not fetch anything — but when it does fetch and the fetch fails, the native engine currently swallows the failure.

The `honour-pull-on-up` design documented this asymmetry as intentional ("The native engine logs the error and returns `false` from `Start`"). That decision is superseded by this change.

## Goals / Non-Goals

**Goals:**
- A failed `engine.EnsureProvided` in the native engine terminates the process with a fatal error, on start and on restart, matching the Docker and JVM engines.
- Tests pin the behaviour for failing native engine downloads on start and restart.

**Non-Goals:**
- Changing `engine.EnsureProvided`, pull-policy semantics, or restart behaviour (`PullSkip`).
- Changing other non-fatal error handling in the native engine (for example, a failure to start the process still returns `false`).
- Changing Docker, JVM, or `awslambda` engine behaviour.

## Decisions

### Use `logger.Fatal(err)` in the native engine

Replace the `logger.Errorf` + `return false` in `startWithOptions` with `logger.Fatal(err)`, exactly as the Docker and JVM engines do. This keeps one error-handling shape across all three engines and reuses the error already produced by `EnsureProvided` (which wraps the download failure), rather than inventing a new message. *Alternative considered:* return an error from `Start` and handle it in the caller — rejected because `Start` returns `bool` and the other engines already fatal directly; changing the interface would be a much larger change for no observable gain.

### Test with a fatal-recovery harness local to the native package

`logger.Fatal` calls `os.Exit` via the logger's `ExitFunc`. The `cmd` package already has such a harness (`runWithRecovery` in `cmd/common.go`), but the native package cannot import `cmd` (it would be a cycle). The test therefore installs its own temporary `ExitFunc` that panics with a typed fatal-exit value, captures the log output, and restores the original `ExitFunc` and output afterwards. Tests assert the fatal exit, the provisioning/download error in the captured log, and a request to the failing endpoint, so an unrelated fatal cannot satisfy them. The failing download is simulated by pointing the package-level `downloadConfig` at an `httptest` server that returns 404. The restart test uses an engine with no running process, avoiding child-process and `WaitGroup` cleanup issues while still exercising `Restart`'s re-provisioning path. *Alternative considered:* extracting a shared harness into `internal/logging` — rejected as unnecessary indirection for these tests; the existing `cmd` harness stays where it is.

## Risks / Trade-offs

- [A restart whose binary was deleted between start and restart now exits fatally instead of silently leaving no mock] → This is the intended behaviour: the watcher must not keep running with no mock, and the user gets a clear error instead of a silent failure.
- [The test mutates the shared logger's `ExitFunc`] → The harness restores the original in a `defer`, and the test does not run in parallel with other native-package tests that use the logger.

## Migration Plan

No migration needed. The change is a one-line error-handling change plus a test; rollback is reverting that line.
