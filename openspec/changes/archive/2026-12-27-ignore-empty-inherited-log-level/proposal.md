# Proposal

## Why

An inherited `IMPOSTER_LOG_LEVEL=` currently suppresses the CLI's default engine log level, so the engine receives an empty value. A focused reproduction against the current source returned `IMPOSTER_LOG_LEVEL=` instead of the configured `WARN` level.

## What Changes

- Treat an empty inherited `IMPOSTER_LOG_LEVEL` as unset, allowing the effective CLI log level to be passed to the engine.
- Preserve non-empty inherited values and explicitly supplied environment values, including their existing precedence.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mock-server-run`: clarify the Engine environment variables requirement with a scenario for an empty inherited log-level variable.

## Impact

Affected code is `internal/engine/builder.go` and its focused tests in `internal/engine/builder_test.go`. There are no API or dependency changes.
