# Proposal

## Why

When provisioning the native engine on start fails, the Docker and JVM engines call `logger.Fatal`, but the native engine logs the error and returns `false` from `startWithOptions`. On an initial `imposter up` this still exits non-zero, but on a `Restart` triggered by a configuration change the failure is silently swallowed and the config watcher keeps running with no mock. This also makes the "a failed pull is fatal" wording from the `honour-pull-on-up` change inaccurate for the native engine.

## What Changes

- Make a failed `engine.EnsureProvided` in the native engine's `startWithOptions` fatal, consistent with the Docker and JVM engines, so a failed pull/download terminates the process on both initial start and restart.
- Add a test covering a failing native engine download on start, using a fatal-recovery harness (overriding the logger's exit function) so the `logger.Fatal` call can be observed without exiting the test process.
- No change to pull-policy semantics: restarts still use `PullSkip` and only re-provision when the provider is not satisfied.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mock-server-run`: engine provisioning failure on start (including restart) is fatal for all engine types, including native.

## Impact

- `internal/engine/native/engine.go` — error handling in `startWithOptions`.
- `internal/engine/native/engine_pull_test.go` — new failing-download test.
- No API, configuration, or dependency changes. No user-facing documentation changes in this repository (user docs live in the `imposter-project/imposter` docs repo).
