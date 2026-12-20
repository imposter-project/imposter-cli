# Proposal

## Why

`imposter up --pull` is documented as "Force engine pull", but it only bypasses the cached version lookup: the docker, jvm and native engines ignore the forced pull policy when starting, so an engine image or binary that is already cached is never re-fetched. Users relying on `--pull` to pick up a re-published image or binary (for example, a moving tag) silently keep running the stale copy, unlike `imposter engine pull --force`, which does re-fetch.

## What Changes

- `imposter up --pull` re-fetches the engine image (docker engine types) or binary (jvm and native engine types) on initial start, even if it is already cached.
- Without `--pull`, behaviour is unchanged: the engine is fetched only if it is not already present.
- Restarts triggered by a configuration change continue to reuse the engine fetched on start without pulling again while that engine remains available; if provisioning is required and fails, the failure is fatal.
- The `--pull` flag's help text states that the engine is pulled even if already cached.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mock-server-run`: the "Engine selection for up" requirement, which covers `--pull`, now also requires the engine to be re-fetched on start when `--pull` is given, and states that restarts on configuration change do not pull again.

## Impact

- Code: `cmd/up.go` (pull policy resolution and flag help), `cmd/engine_pull.go` (shares the pull policy resolution), `internal/engine` (a shared provisioning helper used on start and on restart), and the docker, jvm and native engines in `internal/engine/docker`, `internal/engine/jvm` and `internal/engine/native`.
- Behaviour: `imposter up --pull` now makes a registry request (docker) or download (jvm, native) on every start, so it needs network access to the registry or release host even when the engine is cached. A failed pull is fatal for all three engines, so `up` exits with a fatal error on start or restart.
- No change to `imposter engine pull`, the `awslambda` engine, or `imposter bundle`. The sealed `unpacked` distribution now goes through the shared provisioning helper, but its provider ignores the pull policy and only checks that its distribution directory exists, so its behaviour is unchanged.
