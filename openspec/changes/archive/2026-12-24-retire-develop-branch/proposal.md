## Why

The `develop` branch is now only used to publish beta Docker images and as the target for Dependabot pull requests, while releases and contributions use `main`. Retiring it removes a stale publishing path and keeps dependency automation aligned with the active branch.

## What Changes

- Stop building and publishing `impostermocks/cli:beta` from pushes to `develop`; Docker image publishing will remain triggered by version tags.
- Target all GitHub Actions, Go module and npm Dependabot updates at `main`.
- Remove the local and remote `develop` branch after its references have been updated.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a tooling and repository-automation change; no product specification requirements change.

## Impact

- Affected automation: `.github/workflows/ci.yaml` and `.github/dependabot.yml`.
- Affected systems: Docker Hub beta publishing and Dependabot pull-request targeting.
- Repository branches: local and `origin` `develop` refs are removed.
- No CLI API, product configuration, dependency version, or user-facing documentation changes.
