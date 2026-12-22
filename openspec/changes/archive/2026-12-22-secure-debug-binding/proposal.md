# Secure debug binding

## Why

`imposter up --debug-mode` currently exposes the unauthenticated JVM debug agent on all interfaces, allowing network-adjacent attackers to execute code in the mock JVM. Debugging should be local by default, with remote exposure requiring an explicit choice.

## What Changes

- Default the JVM debug listener and Docker debug-port publishing to `127.0.0.1`, without changing the normal mock port binding.
- Add `--debug-host <IP>` to `imposter up` so users can explicitly select another debug bind address, including `0.0.0.0` for remote debugging.
- Warn when a non-loopback debug address is selected and when `--debug-host` is supplied without `--debug-mode`.
- **BREAKING**: Existing workflows that rely on remote debugging without passing a bind address must now opt in with `--debug-host`.
- Update the debug-mode specification and add coverage for default, custom and invalid bind addresses.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mock-server-run`: debug mode requires a loopback bind by default and supports explicit debug-host selection.

## Impact

- Affected code: `cmd/up.go`, `internal/engine/api.go`, `internal/engine/builder.go`, `internal/engine/docker/engine.go` and their tests.
- Affected interface: `imposter up` gains `--debug-host`; the default network exposure of `--debug-mode` changes.
- CLI help text changes. User-facing product documentation is maintained separately in the `imposter-project/imposter` docs repository.
- No new dependencies are expected.
