# mock-bundling Specification

## Purpose
`imposter bundle [CONFIG_DIR]` packages a directory of Imposter mock configuration together with a mock engine into a single deployable artefact: a Docker image for the Docker engine types, or a ZIP deployment package for the AWS Lambda engine type. This lets users ship a self-contained mock without distributing the configuration files separately.

## Requirements

### Requirement: Configuration directory and validation
The CLI SHALL accept at most one positional argument naming the configuration directory, SHALL resolve it to an absolute path, and SHALL use the current working directory when no argument is given. The directory MUST exist, MUST be a directory and MUST contain at least one Imposter configuration file (a file ending in `-config.yaml`, `-config.yml` or `-config.json`); otherwise the CLI SHALL exit with a fatal error and SHALL NOT create a bundle.

#### Scenario: Bundle the working directory
- **WHEN** the user runs `imposter bundle -t docker` in a directory containing `petstore-config.yaml`
- **THEN** the working directory is used as the configuration directory

#### Scenario: Directory without configuration files
- **WHEN** the user runs `imposter bundle ./empty -t docker` and `./empty` contains no configuration files
- **THEN** the CLI exits with a fatal error naming the directory and suggesting `imposter scaffold`
- **AND** no bundle is created

### Requirement: Project configuration is applied
Before bundling, the CLI SHALL merge any project configuration file (`imposter-project.yaml`, or the legacy `.imposter.yaml`) found in the configuration directory over the global CLI configuration, so that settings such as the engine version and plugin list declared there are honoured, and SHALL enforce any `cli.version` minimum it declares.

#### Scenario: Version pinned in project configuration
- **WHEN** the configuration directory contains `imposter-project.yaml` with `version: 4.9.1` and no `-v` flag is given
- **THEN** the bundle is created using engine version `4.9.1`

### Requirement: Engine type flag is required
The `-t`/`--engine-type` flag MUST be supplied; when it is omitted the CLI SHALL reject the command with a required-flag error and SHALL NOT create a bundle.

#### Scenario: Engine type omitted
- **WHEN** the user runs `imposter bundle` without `-t`
- **THEN** the command fails with an error stating that the `engine-type` flag is required

### Requirement: Supported engine types
Bundling SHALL be supported for the `awslambda` engine type and the Docker engine types (`docker`, `docker-all`, `docker-distroless`). For any other engine type the CLI MUST exit with a fatal error without producing a bundle: `unpacked` SHALL fail with "cannot bundle a sealed distribution", `jvm` SHALL fail with "JVM engine does not support bundling", and `native` SHALL fail because bundling is not implemented for it.

#### Scenario: Sealed distribution
- **WHEN** the user runs `imposter bundle -t unpacked`
- **THEN** the CLI exits with the fatal error "cannot bundle a sealed distribution"

#### Scenario: JVM engine type
- **WHEN** the user runs `imposter bundle -t jvm`
- **THEN** the CLI exits with the fatal error "JVM engine does not support bundling"

### Requirement: Engine version selection
The CLI SHALL accept a `-v`/`--version` flag selecting the engine version to bundle, falling back to the configured `version` setting and then to `latest`. Aliases such as `latest`, `4` and `5` SHALL be resolved to a concrete release as described in the engine-management capability.

#### Scenario: Explicit version
- **WHEN** the user runs `imposter bundle -t docker -v 4.9.1`
- **THEN** the bundle is built from engine version `4.9.1`

### Requirement: Explicit output destination
The `-o`/`--output` flag SHALL set the bundle destination. For the Docker engine types the destination MUST be a valid image name (with optional tag); for the `awslambda` engine type it MUST be a path to a writeable file. On success the CLI SHALL log the engine type and the destination of the created bundle.

#### Scenario: Explicit Lambda output file
- **WHEN** the user runs `imposter bundle -t awslambda -o /tmp/mock.zip`
- **THEN** the deployment package is written to `/tmp/mock.zip`
- **AND** the CLI logs `created awslambda bundle: /tmp/mock.zip`

### Requirement: Generated output destination
When `-o` is omitted the CLI SHALL generate a destination: `imposter-bundle:<timestamp>` (timestamp formatted as `YYYYMMDDhhmmss`) for the Docker engine types, or a file named `imposter-bundle-<random>.zip` in the system temporary directory otherwise.

#### Scenario: Generated Docker image name
- **WHEN** the user runs `imposter bundle -t docker` without `-o`
- **THEN** an image tagged `imposter-bundle:<timestamp>` is built
- **AND** the CLI logs `created docker bundle: imposter-bundle:<timestamp>`

#### Scenario: Generated Lambda file name
- **WHEN** the user runs `imposter bundle -t awslambda` without `-o`
- **THEN** the deployment package is written to a new `imposter-bundle-<random>.zip` file in the system temporary directory

### Requirement: AWS Lambda deployment package
For the `awslambda` engine type the CLI SHALL write a ZIP file containing the Lambda engine binary for the selected version together with the configuration files, placed under a `config/` directory within the ZIP. Only regular, non-hidden files at the top level of the configuration directory SHALL be included; subdirectories SHALL NOT be included.

#### Scenario: Configuration files placed under config/
- **WHEN** the user bundles a directory containing `pet-config.yaml` and `pets.json` with `-t awslambda`
- **THEN** the resulting ZIP contains `config/pet-config.yaml` and `config/pets.json` alongside the engine binary

### Requirement: AWS Lambda engine flavour
For engine versions in the 5.x line the `awslambda` bundle SHALL contain the native (imposter-go) Linux binary packaged as an executable `bootstrap` entry; for other versions it SHALL be based on the JVM engine's AWS Lambda package.

#### Scenario: Native engine version
- **WHEN** the user runs `imposter bundle -t awslambda -v 5`
- **THEN** the ZIP contains an executable `bootstrap` entry holding the imposter-go binary

### Requirement: Existing Lambda bundle file is not overwritten
If the destination file for an `awslambda` bundle already exists, the CLI MUST fail with an error stating that the destination bundle file already exists and SHALL NOT overwrite it.

#### Scenario: Existing destination file
- **WHEN** the user runs `imposter bundle -t awslambda -o existing.zip` and `existing.zip` already exists
- **THEN** the command fails with an error stating the destination bundle file already exists
- **AND** the existing file is left unchanged

### Requirement: AWS Lambda target architecture
The `-a`/`--architecture` flag SHALL select the target CPU architecture for the `awslambda` bundle, accepting `amd64` (the default) or `arm64`. The architecture SHALL determine which native (imposter-go) binary is packaged for 5.x engine versions; it SHALL have no effect on the JVM engine Lambda package or on other engine types.

#### Scenario: Default architecture
- **WHEN** the user runs `imposter bundle -t awslambda -v 5` without `-a`
- **THEN** the package contains the `amd64` Linux imposter-go binary

#### Scenario: ARM architecture
- **WHEN** the user runs `imposter bundle -t awslambda -v 5 -a arm64`
- **THEN** the package contains the `arm64` Linux imposter-go binary

### Requirement: Docker image bundle
For the Docker engine types the CLI SHALL build a Docker image, tagged with the destination name, based on the engine image for the selected engine type and version, pulling that base image if it is not already present. The configuration directory's regular, non-hidden top-level files SHALL be copied into `/opt/imposter/config` in the image, and the image SHALL carry the label `builtwith=imposter-cli`.

#### Scenario: Build a Docker bundle
- **WHEN** the user runs `imposter bundle -t docker -o my-mock:1.0` in a configuration directory
- **THEN** a Docker image `my-mock:1.0` is built from the Imposter engine image with the configuration files in `/opt/imposter/config`

### Requirement: Docker build output and failure
The CLI SHALL stream the Docker build output to standard output while building a Docker bundle, and a build failure MUST cause the command to exit with a fatal error.

#### Scenario: Build failure
- **WHEN** the Docker image build reports an error
- **THEN** the CLI exits with a fatal error containing the build error

### Requirement: Bundling configured plugins
With plugin inclusion enabled (the default, or `--include-plugins`), the CLI SHALL include the plugins configured in the current configuration context (the `plugins` list, and the deprecated `default.plugins` list). Configured plugins not yet installed for the target engine version and platform SHALL be installed first (see plugin-management). Docker bundles SHALL copy plugin files into `/opt/imposter/plugins` in the image; `awslambda` bundles SHALL package them under `plugins/` in the ZIP.

#### Scenario: Plugins included in Docker image
- **WHEN** `imposter-project.yaml` lists `plugins: [store-redis]` and the user runs `imposter bundle -t docker`
- **THEN** the `store-redis` plugin is installed if missing
- **AND** its plugin file is copied into `/opt/imposter/plugins` in the built image

#### Scenario: No plugins configured
- **WHEN** no plugins are configured and the user runs `imposter bundle -t docker`
- **THEN** the CLI logs that no plugins are configured and builds the image without plugins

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
