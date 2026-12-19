# Design

## Context

See proposal.md - Why. The engine-side contract (imposter-go >= 5.22.0) is: external plugins are discovered from `<package dir>/plugins` and loaded **only** when the function environment sets `IMPOSTER_EXTERNAL_PLUGINS=true`; with the flag enabled and the directory missing the engine fails at startup rather than serving a half-configured mock. The implementation already exists on the `feat/bundle-plugins-awslambda` branch (PR #283); this document records the decisions it embodies.

## Goals / Non-Goals

- Goals: one plugin-resolution path shared by `bundle` and `remote deploy`; correct Linux binaries produced from any host OS/arch; predictable, self-healing function environment; no regressions for Docker bundles or host-platform plugin installs.
- Non-Goals: no plugin support for the JVM Lambda flavour or `unpacked`/`native` bundles; no auto-enabling of plugin discovery in the engine itself (rejected upstream in favour of strict opt-in); no user-facing docs changes (they live in `imposter-project/imposter`).

## Decisions

- **Strict opt-in in the runtime, CLI supplies the toggle.** The engine gates all plugin discovery on `IMPOSTER_EXTERNAL_PLUGINS` with the flag check short-circuiting before any filesystem access; auto-enabling when unset was rejected because it costs cold-start time on every Lambda invocation. The CLI therefore owns the variable for native functions it deploys rather than relying on defaults.
- **`--include-plugins` defaults to true, guarded by engine capability.** Bundling is the expected behaviour for docker/awslambda; making it opt-out removes a footgun (images/packages that silently lack their plugins). Unsupported engine types ignore the *default* but a *explicit* `--include-plugins` is a fatal error, distinguishing "convenient default" from "user intent". The decision is a pure function of (engine type, flag value, flag changed) - `shouldBundlePlugins` - so it is unit-testable without running a bundle. The flag was never released, so no compatibility shim.
- **Platform-scoped cache subdirectories instead of separate base dirs.** Cross-platform files live under `~/.imposter/plugins/<version>/<os>_<arch>/`; host-platform files keep the existing flat `<version>/` layout. This avoids collisions (a Linux binary masquerading as a host plugin after `plugin install`) with no change to `imposter plugin install` behaviour or existing caches.
- **Executable modes set on zip entries, not just cache files.** Downloads land as `0600`; the Lambda runtime executes `plugins/*`, so `awslambda` packaging rewrites plugin entries to mode `0755` in the ZIP itself. Doing it in the archive keeps the guarantee regardless of how cached files are stored.
- **Target architecture derived from `-a`/`--architecture` (bundle) and the `architecture` remote setting (deploy)**, since these already decide the Lambda runtime platform; asset names `plugin-<name>_linux_<arch>.zip` match the `imposter-go-plugins` release assets.
- **Reuse the existing readiness wait before configuration changes.** End-to-end testing showed `UpdateFunctionConfiguration` fails with `ResourceConflictException` while a just-issued `UpdateFunctionCode` is still in progress. The sync waits via the package's existing `awaitReady` helper (same mechanism used before publishing versions, 360s ceiling) rather than a second polling implementation; waiting only on the change path means no added latency in the common redeploy. If the sync still cannot be applied, the error names the variable and value to set manually.
- **`externalPlugins=unmanaged` opt-out.** CLI ownership of `IMPOSTER_EXTERNAL_PLUGINS` is the correct default, but users supplying plugins via a Lambda layer or managing the variable themselves need an escape hatch; the key skips management of the variable entirely (bundling still follows the configured plugin list). Overriding a pre-existing value is logged at Info level with instructions for opting out.
- **JVM Lambda versions are detected, not assumed.** `awslambda.SupportsBundledPlugins(version)` mirrors the binary flavour selection (`specForVersion`), so `bundle -t awslambda` (whose `latest` alias resolves to the JVM engine) drops the plugin default with a warning instead of failing, while an explicit `--include-plugins` on such a version is an error. Plugins with no native build (e.g. JVM-only names from global config) are skipped with a warning via a sentinel `library.ErrNotFound`, keeping transient download failures fatal.
- **Plugin names are validated** against `[a-zA-Z0-9_-]+` — the same pattern used to recognise installed plugin files — before being interpolated into paths and URLs, rejecting traversal attempts from configuration.

## Risks / Trade-offs

- [Redeploys that toggle plugins pay one waiter round-trip (~5-10s)] -> acceptable; happens only when the environment value actually changes.
- [`imposter bundle -t awslambda` + manual function update without the CLI leaves `IMPOSTER_EXTERNAL_PLUGINS` unset] -> the bundle command logs a reminder and the flag help documents the variable; `remote deploy` self-heals on next run.
- [Config references `plugin: <name>` but plugins were unbundled -> engine startup failure] -> intentional loud failure (engine behaviour); deploy docs/PR notes explain removing the config alongside the plugins.
- [Default-on downloads plugins unexpectedly during first bundle of a plugin-less project] -> no downloads when nothing is configured; only a "no plugins configured" log.
