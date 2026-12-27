# Tasks

## 1. Regression coverage

- [x] 1.1 Add a `TestBuildEnvFromParent` case for parent environment `IMPOSTER_LOG_LEVEL=` with CLI log level `WARN`, and verify it reproduces the current `IMPOSTER_LOG_LEVEL=` result before the fix.

## 2. Engine environment fix

- [x] 2.1 Update `buildEnvFromParent` in `internal/engine/builder.go` to ignore only an empty inherited `IMPOSTER_LOG_LEVEL`, while preserving non-empty inherited values and explicitly supplied environment values; verify the focused `go test ./internal/engine -run TestBuildEnvFromParent -count=1` test passes, including precedence coverage.

## 3. Verification

- [x] 3.1 Run `make test` and `npx openspec validate --all --strict`, and verify that all tests and specification validation pass.

## Workflow follow-up

- Create a draft pull request and check CI after the local tests pass.
- Archive `ignore-empty-inherited-log-level` after review and before merging.
