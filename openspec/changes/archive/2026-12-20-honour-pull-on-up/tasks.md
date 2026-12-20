# Tasks

## 1. Shared provisioning helpers

- [x] 1.1 Add `engine.Provisioner`, `engine.EnsureProvided` and `engine.RestartOptions` in `internal/engine/provision.go`, and embed `Provisioner` in `engine.Provider`; verify with `go test ./internal/engine -run 'TestEnsureProvided|TestRestartOptions'`, covering every policy for satisfied and unsatisfied providers, error propagation and restart options using `PullSkip`

## 2. Honour the pull policy in the engines

- [x] 2.1 Docker engine: provision with `engine.EnsureProvided(provider, options.PullPolicy)` on start and use `engine.RestartOptions` on restart; verify with `go test ./internal/engine/docker -run TestEngine_PullPolicyOnStart`, which counts Docker image pull events on start and restart (skips if the registry refuses the pull)
- [x] 2.2 JVM engine: provision with the configured policy on start and use `engine.RestartOptions` on restart; verify with `go test ./internal/engine/jvm -run TestEngine_PullPolicyOnStart`, which records the policies requested of a fake provider on start and restart
- [x] 2.3 Native engine: provision with the configured policy on start and use `engine.RestartOptions` on restart; verify with `go test ./internal/engine/native -run TestEngine_PullPolicyOnStart`, which serves a replacement binary locally and checks that a cached binary is replaced with `--pull`, kept without it, and not downloaded again on restart

## 3. CLI

- [x] 3.1 Extract `resolvePullPolicy` in `cmd/up.go`, use it from `cmd/engine_pull.go`, and clarify the `--pull` help text; verify with `go test ./cmd -run Test_resolvePullPolicy`

## 4. Integration checks

- [x] 4.1 Confirm the new `--pull` engine tests fail against the previous engine code and pass with the change
- [x] 4.2 Run `make test`; any failures must be limited to tests needing Docker Hub or GitHub API access that the environment throttles
- [x] 4.3 Run `npx openspec validate --all --strict` and verify it passes

## Workflow follow-up

- Archive the change before merging, so that `openspec/specs/mock-server-run/spec.md` is updated.
- User-facing documentation for `imposter up --pull` lives in the imposter-project/imposter docs repo (docs.imposter.sh); update it there if it describes `--pull`.
