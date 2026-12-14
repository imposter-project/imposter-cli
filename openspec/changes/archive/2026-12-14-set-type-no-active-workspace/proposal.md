# Proposal

## Why

Running `imposter remote set-type <type>` in a directory with no active workspace (for example, a fresh directory where `imposter workspace new` has not been run) panics with a nil pointer dereference and exits with status 2, rather than reporting the problem. The other `remote` subcommands already fail with a clear `no active workspace` error, so `set-type` is inconsistent with them.

## What Changes

- `imposter remote set-type` exits with a fatal error containing `no active workspace` (status 1) when the directory has no active workspace, instead of panicking.
- No workspace metadata is changed in that case.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `remote-deployment`: the "Workspace directory and active workspace" requirement now includes `set-type` among the subcommands that fail with `no active workspace`, with a scenario for it.

## Impact

- `internal/remote/remote.go`: `SaveActiveRemoteType` returns an error when there is no active workspace.
- `internal/remote/remote_test.go`: new unit tests.
- No change to the CLI's flags, output on success or stored metadata format.
