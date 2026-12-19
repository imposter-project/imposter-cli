# Spec Delta

## REMOVED Requirements

### Requirement: Plugins flag restricted to Docker

**Reason**: superseded by the `--include-plugins` flag, which is supported for the AWS Lambda engine type as well and defaults to on for all supported engine types.

**Migration**: pass `--include-plugins=false` to exclude configured plugins from a bundle. No backwards compatibility is provided for `--with-plugins`, as the flag was never part of a CLI release.

## ADDED Requirements

### Requirement: Include plugins flag defaults on for supported engines
The `--include-plugins` flag SHALL default to `true` and SHALL be supported for the Docker engine types and the `awslambda` engine type. When the flag is not given and the engine type does not support plugin bundling, the CLI SHALL ignore the default and continue without plugins; when the flag is explicitly set to true for an unsupported engine type the CLI SHALL exit with a fatal error naming the engine type and SHALL NOT create a bundle.

#### Scenario: Default includes plugins for Lambda
- **WHEN** the user runs `imposter bundle -t awslambda` in a project whose configuration file lists plugins
- **THEN** the configured plugins are bundled into the deployment package without any extra flag

#### Scenario: Explicit exclusion
- **WHEN** the user runs `imposter bundle -t docker --include-plugins=false`
- **THEN** the image is built without plugins even when plugins are configured

#### Scenario: Default ignored for unsupported engine
- **WHEN** the user runs `imposter bundle -t jvm` without mentioning the flag
- **THEN** the bundle is created without plugins and no plugin downloads are attempted

#### Scenario: Explicit request for unsupported engine
- **WHEN** the user runs `imposter bundle -t jvm --include-plugins`
- **THEN** the CLI exits with a fatal error stating that `--include-plugins` is not supported for the jvm engine type
- **AND** no bundle is created

### Requirement: Plugin bundling requires the native Lambda flavour
Plugin bundling for `awslambda` SHALL only apply to engine versions that use the native (imposter-go) runtime. When plugin inclusion resulted from the default and the resolved version uses the JVM runtime, the CLI SHALL log a warning and create the bundle without plugins; an explicit `--include-plugins` on such a version SHALL be a fatal error. Configured plugins without a native build for the target platform SHALL be skipped with a warning while the remaining plugins are bundled.

#### Scenario: Latest version resolves to the JVM runtime
- **WHEN** plugins are configured and the user runs `imposter bundle -t awslambda` without `-v`
- **THEN** the CLI warns that plugins are not supported by the resolved engine version
- **AND** the JVM Lambda bundle is created without plugins

#### Scenario: Explicit plugin request on a JVM Lambda version
- **WHEN** the user runs `imposter bundle -t awslambda -v 4.9.3 --include-plugins`
- **THEN** the CLI exits with a fatal error stating the version does not support external plugins
- **AND** no bundle is created

#### Scenario: Plugin without a native build
- **WHEN** the configured plugins include a name that exists only for the JVM engine (e.g. `store-redis`) and a native-capable version is bundled
- **THEN** the CLI warns that no native build exists for that plugin and skips it
- **AND** the bundle is created with the remaining plugins

### Requirement: Bundling plugins for AWS Lambda
For the `awslambda` engine type, bundled plugins SHALL be packaged under a `plugins/` directory within the ZIP, each entry marked executable (mode `0755`) so the Lambda runtime can run it. Plugin binaries SHALL be retrieved for Linux with the target CPU architecture selected by `-a`/`--architecture`, regardless of the host platform. After creating the package, the CLI SHALL log a reminder to set `IMPOSTER_EXTERNAL_PLUGINS=true` on the Lambda function to enable the plugins.

#### Scenario: ARM bundle on a macOS host
- **WHEN** the user runs `imposter bundle -t awslambda -a arm64` in a project listing `plugins: [swaggerui]` on a macOS arm64 host
- **THEN** the plugin is downloaded as `plugin-swaggerui_linux_arm64.zip`
- **AND** the ZIP contains an executable `plugins/plugin-swaggerui` entry holding a Linux ARM binary
- **AND** the CLI logs a reminder about setting `IMPOSTER_EXTERNAL_PLUGINS=true`

## MODIFIED Requirements

### Requirement: Bundling configured plugins
With plugin inclusion enabled (the default, or `--include-plugins`), the CLI SHALL include the plugins configured in the current configuration context (the `plugins` list, and the deprecated `default.plugins` list). Configured plugins not yet installed for the target engine version and platform SHALL be installed first (see plugin-management). Docker bundles SHALL copy plugin files into `/opt/imposter/plugins` in the image; `awslambda` bundles SHALL package them under `plugins/` in the ZIP.

#### Scenario: Plugins included in Docker image
- **WHEN** `imposter-project.yaml` lists `plugins: [store-redis]` and the user runs `imposter bundle -t docker`
- **THEN** the `store-redis` plugin is installed if missing
- **AND** its plugin file is copied into `/opt/imposter/plugins` in the built image

#### Scenario: No plugins configured
- **WHEN** no plugins are configured and the user runs `imposter bundle -t docker`
- **THEN** the CLI logs that no plugins are configured and builds the image without plugins
