# Tasks

## 1. Native engine fatal on provisioning failure

- [x] 1.1 Make a failed `engine.EnsureProvided` in the native engine's `startWithOptions` fatal (`logger.Fatal`) instead of logging and returning `false`, matching the Docker and JVM engines; verify with `go test ./internal/engine/native -run TestEngine_PullFailureOnStart`
- [x] 1.2 Add `TestEngine_PullFailureOnStart` in `internal/engine/native/engine_pull_test.go`: point `downloadConfig` at a local test server that fails the download, start the native engine with an empty binary directory, and assert via a fatal-recovery harness (temporary logger `ExitFunc` that panics, restored afterwards) that start fatals rather than returning; verify the test fails against the previous error handling and passes with the change

## 2. Verification

- [x] 2.1 Run `go test ./internal/engine/...` and confirm all engine tests pass — native, core and procutil pass; Docker and JVM start tests fail only because no Docker daemon is available and the local JVM engine does not become healthy, both confirmed pre-existing on the base commit
- [x] 2.2 Run `make test` and `npx openspec validate --all --strict` — validation passes (12/12); `make test` failures are limited to the pre-existing Docker-daemon/JVM-health environment failures above plus `Test_checkPrereqs`, also confirmed on the base commit

## Workflow follow-up

- Archive the change before merging, so that `openspec/specs/mock-server-run/spec.md` is updated.
