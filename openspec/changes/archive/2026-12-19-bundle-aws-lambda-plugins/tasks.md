# Tasks

Implementation and verification of the following was completed on the `feat/bundle-plugins-awslambda` branch (PR #283) before the OpenSpec adoption; they are recorded here and checked off as the change is brought under OpenSpec governance.

## 1. Cross-platform plugin retrieval

- [x] 1.1 Add target-platform plugin file naming (`plugin-<name>_<os>_<arch>.zip`) and platform-scoped cache paths (`<version>/<os>_<arch>/`), keeping host-platform files in the flat version directory.
- [x] 1.2 Add `EnsurePluginForPlatform` to download and extract native plugins for a foreign target platform.
- [x] 1.3 Unit-test remote asset names, platform cache dirs and host-platform passthrough (`Test_getPluginFileName_forTargetPlatform`, `Test_GetPluginLocalPathForPlatform_*`).

## 2. Bundle command

- [x] 2.1 Rename `--with-plugins` to `--include-plugins` with default `true`; extract `shouldBundlePlugins(engineType, includeFlag, flagExplicit)` and fatal on explicit requests for unsupported engine types.
- [x] 2.2 Package plugins into the AWS Lambda ZIP under `plugins/` with executable (`0755`) entry modes, deriving the Linux target architecture from `--architecture`; log the `IMPOSTER_EXTERNAL_PLUGINS=true` reminder.
- [x] 2.3 Unit-test the flag semantics table (`Test_shouldBundlePlugins`), Lambda zip entries (`TestAddFilesToZip_WithPlugins`/`_NoPlugins`) and target-platform resolution (`Test_bundlePlugins_awslambda_usesTargetPlatform`).

## 3. Remote deployment

- [x] 3.1 Resolve configured plugins for the native Lambda flavour against the function's Linux architecture (`resolvePlugins`), warning and bundling nothing for the JVM flavour.
- [x] 3.2 Sync `IMPOSTER_EXTERNAL_PLUGINS` on native functions (`ensureExternalPluginsEnv`): `true`/`false` by bundling state, update only on difference, preserve other environment variables.
- [x] 3.3 Wait for in-progress function updates via the SDK `FunctionUpdatedWaiter` before applying configuration changes, so plugin toggles across redeploys do not hit `ResourceConflictException`.
- [x] 3.4 Unit-test environment copy semantics and plugin resolution (`Test_withBundledPlugins_*`, `Test_resolvePlugins_*`).

## 4. Verification

- [x] 4.1 Manual end-to-end `bundle -t awslambda -a arm64` against real releases: ELF ARM `bootstrap` and `plugins/plugin-swaggerui` at `0755`, cache under `linux_arm64/`.
- [x] 4.2 Manual end-to-end `remote deploy` against real AWS (eu-west-1): first deploy loads the plugin and serves Swagger UI; no-change redeploy skips config sync; removing and re-adding plugins flips `IMPOSTER_EXTERNAL_PLUGINS` in both directions without conflicts; `undeploy` cleans up.
- [x] 4.3 `go build`, `go vet` (including cross-vet for linux/windows) and `go test ./...` at or above the pre-existing baseline.

## Workflow follow-up

- Validate the change with `npx openspec validate --all --strict`.
- Before merging PR #283, archive this OpenSpec change so `openspec/specs/` reflects the new behaviour.

## 5. Code review follow-ups

- [x] 5.1 Gate Lambda plugin bundling on the engine flavour, not just the engine type (`awslambda.SupportsBundledPlugins`): JVM Lambda versions drop the default with a warning and reject an explicit request.
- [x] 5.2 Untrack `bin/imposter-test` and ignore `/bin/`.
- [x] 5.3 Skip configured plugins with no native build (`library.ErrNotFound`) with a warning in both bundle and remote deploy, instead of failing.
- [x] 5.4 Merge project CLI config at the top of `Deploy()` so version and plugin settings from `imposter-project.yaml` are honoured consistently; make `resolvePlugins` side-effect free.
- [x] 5.5 Replace the SDK waiter in `ensureExternalPluginsEnv` with the existing `awaitReady` helper; error messages name the variable and value to set manually.
- [x] 5.6 List platform-scoped plugin cache copies (deduplicated) and remove them on uninstall; list missing version dirs as empty.
- [x] 5.7 Use `filepath.ToSlash(filepath.Base(...))` for zip entry names (Windows hosts) and reject duplicate entry names; check `zip.Writer.Close` errors; only log plugin counts when non-zero.
- [x] 5.8 Add `externalPlugins=unmanaged` remote config key to opt out of CLI environment management; log an Info message when overriding an existing value.
- [x] 5.9 Validate plugin names against `[a-zA-Z0-9_-]+` at the file-name choke point; create plugin cache subdirectories with the shared `EnsureDir` mode.
- [x] 5.10 Test hygiene: isolate tests from shared viper state, check flag-set errors, assert bindings via `flag.Value`, add `Test_adjustLambdaPluginInclusion`, `Test_externalPluginsUnmanaged`, `Test_ensureExternalPluginsEnv_unmanagedIsSkipped`, name-validation, duplicate-entry, list/uninstall platform tests.
