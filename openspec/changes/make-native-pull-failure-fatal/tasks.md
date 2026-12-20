# Tasks

## 1. Native engine fatal on provisioning failure

- [ ] 1.1 Make a failed `engine.EnsureProvided` in the native engine's `startWithOptions` fatal (`logger.Fatal`) instead of logging and returning `false`, matching the Docker and JVM engines; verify with `go test ./internal/engine/native -run TestEngine_PullFailureOnStart`
- [ ] 1.2 Add `TestEngine_PullFailureOnStart` in `internal/engine/native/engine_pull_test.go`: point `downloadConfig` at a local test server that fails the download, start the native engine with an empty binary directory, and assert via a fatal-recovery harness (temporary logger `ExitFunc` that panics, restored afterwards) that start fatals rather than returning; verify the test fails against the previous error handling and passes with the change

## 2. Verification

- [ ] 2.1 Run `go test ./internal/engine/...` and confirm all engine tests pass
- [ ] 2.2 Run `make test` and `npx openspec validate --all --strict`, and confirm both pass (any failures must be limited to tests needing Docker Hub or GitHub API access that the environment throttles)

## Workflow follow-up

- Archive the change before merging, so that `openspec/specs/mock-server-run/spec.md` is updated.
