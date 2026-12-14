# Tasks

## 1. Report a missing active workspace in `remote set-type`

- [x] 1.1 Reproduce the panic by building with `make build` and running `imposter remote set-type mockscloud` in an empty temporary directory, and verify it exits with a nil pointer dereference
- [x] 1.2 Return a `no active workspace` error from `SaveActiveRemoteType` in `internal/remote/remote.go` when there is no active workspace, and verify `imposter remote set-type mockscloud` in an empty directory exits with status 1 and `failed to set remote type: no active workspace`
- [x] 1.3 Add unit tests in `internal/remote/remote_test.go` for no active workspace, an active workspace and an unsupported type, and verify `go test ./internal/remote/` passes (including that no workspace metadata file is written), and that the no-active-workspace test fails without the fix

## 2. Verification

- [x] 2.1 Run `make test` and verify no new failures (tests requiring a Docker daemon are environmental)
- [x] 2.2 Run `npx openspec validate --all --strict` and verify it passes

## Workflow follow-up

- Archive the change after review, so that `openspec/specs/remote-deployment/spec.md` is updated.
