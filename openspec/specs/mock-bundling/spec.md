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

### Requirement: Engine type selection
The `-t`/`--engine-type` flag MUST be supplied; when it is omitted the CLI SHALL reject the command with a required-flag error. Bundling SHALL be supported for the `awslambda` engine type and the Docker engine types (`docker`, `docker-all`, `docker-distroless`). For any other engine type the CLI MUST exit with a fatal error without producing a bundle: the `unpacked` engine type SHALL fail with "cannot bundle a sealed distribution", the `jvm` engine type SHALL fail with "JVM engine does not support bundling", and the `native` engine type SHALL fail because bundling is not implemented for it.

#### Scenario: Engine type omitted
- **WHEN** the user runs `imposter bundle` without `-t`
- **THEN** the command fails with an error stating that the `engine-type` flag is required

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

### Requirement: Output destination
The `-o`/`--output` flag SHALL set the bundle destination. For the Docker engine types the destination MUST be a valid image name (with optional tag); for the `awslambda` engine type it MUST be a path to a writeable file. When `-o` is omitted the CLI SHALL generate a destination: `imposter-bundle:<timestamp>` (timestamp formatted as `YYYYMMDDhhmmss`) for the Docker engine types, or a file named `imposter-bundle-<random>.zip` in the system temporary directory otherwise. On success the CLI SHALL log the engine type and the destination of the created bundle.

#### Scenario: Generated Docker image name
- **WHEN** the user runs `imposter bundle -t docker` without `-o`
- **THEN** an image tagged `imposter-bundle:<timestamp>` is built
- **AND** the CLI logs `created docker bundle: imposter-bundle:<timestamp>`

#### Scenario: Explicit Lambda output file
- **WHEN** the user runs `imposter bundle -t awslambda -o /tmp/mock.zip`
- **THEN** the deployment package is written to `/tmp/mock.zip`

### Requirement: AWS Lambda deployment package
For the `awslambda` engine type the CLI SHALL write a ZIP file containing the Lambda engine binary for the selected version together with the configuration files, placed under a `config/` directory within the ZIP. Only regular, non-hidden files at the top level of the configuration directory SHALL be included; subdirectories are not included. For engine versions in the 5.x line the native (imposter-go) Lambda binary SHALL be used, packaged as an executable `bootstrap` entry; otherwise the JVM engine Lambda package SHALL be used. If the destination file already exists, the CLI MUST fail with an error and SHALL NOT overwrite it.

#### Scenario: Configuration files placed under config/
- **WHEN** the user bundles a directory containing `pet-config.yaml` and `pets.json` with `-t awslambda`
- **THEN** the resulting ZIP contains `config/pet-config.yaml` and `config/pets.json` alongside the engine binary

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
For the Docker engine types the CLI SHALL build a Docker image, tagged with the destination name, that is based on the engine image for the selected engine type and version, pulling that base image if it is not already present. The configuration directory's regular, non-hidden top-level files SHALL be copied into `/opt/imposter/config` in the image, and the image SHALL carry the label `builtwith=imposter-cli`. Docker build output SHALL be streamed to standard output, and a build failure MUST cause the command to exit with a fatal error.

#### Scenario: Build a Docker bundle
- **WHEN** the user runs `imposter bundle -t docker -o my-mock:1.0` in a configuration directory
- **THEN** a Docker image `my-mock:1.0` is built from the Imposter engine image with the configuration files in `/opt/imposter/config`

### Requirement: Bundling plugins
The `--with-plugins` flag SHALL include the plugins configured in the current configuration context (the top-level `plugins` list, plus the deprecated `default.plugins` list, from the global and project configuration) in the bundle. It MUST only be accepted for the Docker engine types; for any other engine type the CLI SHALL exit with a fatal error stating that the flag is only supported for the docker engine type. Any configured plugin not yet installed for the selected engine version SHALL be installed before the image is built, and the plugin files SHALL be copied into `/opt/imposter/plugins` in the image. When no plugins are configured the CLI SHALL log that there is nothing to bundle and SHALL build the image without plugins. Plugin installation details are described in the plugin-management capability.

#### Scenario: Plugins included in Docker image
- **WHEN** `imposter-project.yaml` lists `plugins: [store-redis]` and the user runs `imposter bundle -t docker --with-plugins`
- **THEN** the `store-redis` plugin is installed if missing
- **AND** its plugin file is copied into `/opt/imposter/plugins` in the built image

#### Scenario: Plugins requested for a non-Docker engine
- **WHEN** the user runs `imposter bundle -t awslambda --with-plugins`
- **THEN** the CLI exits with a fatal error containing "only supported for the docker engine type"
- **AND** no bundle is created

#### Scenario: No plugins configured
- **WHEN** no plugins are configured and the user runs `imposter bundle -t docker --with-plugins`
- **THEN** the CLI logs that no plugins are configured and builds the image without plugins
