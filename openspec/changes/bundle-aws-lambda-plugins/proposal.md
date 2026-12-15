# Proposal

## Why

Plugins configured in a project's `imposter-project.yaml` are only bundled for the Docker engine types (`--with-plugins`, #281), so AWS Lambda bundles and remote Lambda deployments cannot use external plugins even though the imposter-go runtime (5.22.0, imposter-go#142) now loads external plugins from a `plugins/` directory in the deployment package when `IMPOSTER_EXTERNAL_PLUGINS=true`. Bundling should also be the default, not something users have to remember to opt into.

## What Changes

- Extend plugin bundling to the `awslambda` engine type: plugins are downloaded as Linux binaries for the bundle's target architecture (`plugin-<name>_linux_<arch>.zip` from the `imposter-go-plugins` releases) and packaged under `plugins/` with executable zip entries.
- Rename `--with-plugins` to `--include-plugins` and default it to `true` (the flag is unreleased, so it is simply replaced). Plugins are now bundled automatically for the Docker and AWS Lambda engine types; `--include-plugins=false` opts out. Unsupported engine types ignore the default; an explicit `--include-plugins` on them is an error.
- Native plugin downloads can target a platform other than the host; cross-platform files are cached in a platform-scoped subdirectory (`~/.imposter/plugins/<version>/<os>_<arch>/`) so they never collide with host-targeted plugins.
- `imposter remote deploy` (awslambda) bundles the configured plugins automatically for the native Lambda flavour and owns the `IMPOSTER_EXTERNAL_PLUGINS` function environment variable: `true` when plugins are bundled, `false` when they are not, synced only when the value differs and always waiting for in-progress function updates to complete first (fixes a `ResourceConflictException` seen in end-to-end testing).

## Capabilities

### New Capabilities

(none)

### Modified Capabilities

- `mock-bundling`: plugin bundling is no longer Docker-only — the renamed `--include-plugins` flag defaults to on for Docker and Lambda; Lambda plugin packaging requirements added.
- `plugin-management`: native plugin retrieval gains a target-platform dimension with platform-scoped cache directories.
- `remote-deployment`: AWS Lambda deployments bundle configured plugins automatically and manage the `IMPOSTER_EXTERNAL_PLUGINS` environment variable, waiting for in-progress function updates before configuration changes.

## Impact

- `cmd/bundle.go` (flag rename, default, engine-type guard), `cmd/bundle_test.go`.
- `internal/plugin/` (platform-scoped retrieval and cache paths).
- `internal/engine/awslambda/bundle.go` (plugin zip entries with `0755` modes).
- `internal/engine/docker/build.go` (affected by default-on, jar bundling unchanged).
- `internal/remote/awslambda/` (`resolvePlugins`, `ensureExternalPluginsEnv`, `FunctionUpdatedWaiter` use, jvm-flavour warning).
- Depends on imposter-go >= 5.22.0 at runtime for Lambda plugin loading (strict opt-in via `IMPOSTER_EXTERNAL_PLUGINS`).
