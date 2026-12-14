# engine-management Specification

## Purpose
Select, resolve, download and inspect the Imposter mock engines that the CLI runs. The CLI supports several engine types (Docker images, a JVM JAR and a native binary), resolves version aliases such as `latest`, `4` and `5` to concrete releases, caches engine binaries and images locally, and offers `imposter engine pull`, `imposter engine list` and `imposter doctor` so users can prepare and troubleshoot their environment.

## Requirements

### Requirement: Supported engine types
The CLI SHALL accept the engine types `docker`, `docker-all`, `docker-distroless`, `jvm`, `unpacked`, `native` and `awslambda`, SHALL default to `docker` when no engine type is configured or implied, and SHALL reject any other value with an `unsupported engine type` error.

#### Scenario: Default engine type
- **WHEN** the user runs `imposter up` with no `--engine-type` flag, no `engine` setting and no engine version that implies a type
- **THEN** the CLI uses the `docker` engine type

#### Scenario: Unknown engine type
- **WHEN** the user runs `imposter engine list -t foo`
- **THEN** the CLI exits with an error stating `unsupported engine type: foo`

### Requirement: Engine type variants
The `docker`, `docker-all` and `docker-distroless` engine types SHALL run the `imposter`, `imposter-all` and `imposter-distroless` container images respectively. The `jvm` type SHALL run a single Imposter JAR using a local Java installation, the `unpacked` type SHALL run an unpacked JVM distribution from the directory given by the `jvm.distroDir` setting, and the `native` type SHALL run the single-binary native engine.

#### Scenario: Docker distroless image
- **WHEN** the user pulls engine version `4.9.1` with `-t docker-distroless`
- **THEN** the image `outofcoffee/imposter-distroless:4.9.1` is used

#### Scenario: Unpacked distribution without a directory
- **WHEN** the user runs a mock with the `unpacked` engine type without setting `jvm.distroDir`
- **THEN** the CLI fails with the error `no distribution directory set`

### Requirement: AWS Lambda engine type is bundle-only
The `awslambda` engine type SHALL be accepted only for bundling and SHALL NOT be runnable as a local mock.

#### Scenario: AWS Lambda type cannot be run locally
- **WHEN** the user runs `imposter up -t awslambda`
- **THEN** the CLI exits with an `unregistered engine type: awslambda` error

### Requirement: Legacy golang engine type alias
The CLI SHALL accept `golang` as a deprecated alias for the `native` engine type wherever the engine type is configured (the `--engine-type` flag, the `IMPOSTER_ENGINE` environment variable or the `engine` key of a configuration file), and SHALL NOT offer `golang` in shell completions.

#### Scenario: golang alias selects the native engine
- **WHEN** the user runs `imposter up -t golang`
- **THEN** the CLI uses the `native` engine type

#### Scenario: Completion omits the alias
- **WHEN** the user requests shell completion for the `--engine-type` flag of `imposter up`
- **THEN** the suggestions are `docker`, `docker-all`, `docker-distroless`, `jvm` and `native`
- **AND** `golang` is not suggested

### Requirement: Engine type selection precedence
The CLI SHALL use the first available of: the `--engine-type`/`-t` flag; the `engine` setting, where the `IMPOSTER_ENGINE` environment variable overrides configuration files and a project configuration file merged by commands such as `imposter up` overrides the global CLI configuration file; the engine type implied by the engine version; and finally the default `docker`.

#### Scenario: Flag overrides configuration
- **WHEN** the global configuration file sets `engine: jvm`
- **AND** the user runs `imposter up -t native`
- **THEN** the CLI uses the `native` engine type

#### Scenario: Environment variable overrides configuration file
- **WHEN** the global configuration file sets `engine: docker`
- **AND** the `IMPOSTER_ENGINE` environment variable is set to `jvm`
- **AND** the user runs `imposter up` without `-t`
- **THEN** the CLI uses the `jvm` engine type

#### Scenario: Project configuration overrides global configuration
- **WHEN** the global configuration file sets `engine: docker`
- **AND** the mock directory contains `imposter-project.yaml` with `engine: native`
- **AND** the user runs `imposter up` in that directory without `-t`
- **THEN** the CLI uses the `native` engine type

### Requirement: Engine version 5 or above implies the native engine
When no engine type is explicitly configured, the CLI SHALL select the `native` engine type if the requested engine version (the `--version`/`-v` flag, else the `version` setting) is the `5` alias or a semantic version with a major version of 5 or higher. Other versions, including `latest`, SHALL NOT imply an engine type.

#### Scenario: -v 5 selects native
- **WHEN** the user runs `imposter up -v 5` with no engine type configured
- **THEN** the CLI uses the `native` engine type

#### Scenario: Exact 5.x version selects native
- **WHEN** the user runs `imposter engine pull -v 5.21.3` with no engine type configured
- **THEN** the CLI pulls the `native` engine

#### Scenario: Version 4 keeps the default engine type
- **WHEN** the user runs `imposter up -v 4.9.1` with no engine type configured
- **THEN** the CLI uses the `docker` engine type

#### Scenario: latest keeps the default engine type
- **WHEN** the user runs `imposter up -v latest` with no engine type configured
- **THEN** the CLI uses the `docker` engine type

#### Scenario: Explicit type wins over implied type
- **WHEN** the user runs `imposter up -t docker -v 5`
- **THEN** the CLI uses the `docker` engine type

### Requirement: Engine version selection
The CLI SHALL take the engine version from the `--version`/`-v` flag, else the `version` setting (for example `IMPOSTER_VERSION` or the `version` key of a configuration file), else `latest`. Values other than `latest`, `4` and `5`, including other bare major numbers such as `3` or `6` and partial versions such as `4.9`, SHALL be used verbatim as an exact version.

#### Scenario: Default version is latest
- **WHEN** the user runs `imposter engine pull -t jvm` with no version flag or setting
- **THEN** the CLI resolves `latest` to the newest JVM engine release and pulls that version

#### Scenario: Exact version is not resolved
- **WHEN** the user runs `imposter engine pull -t jvm -v 4.8.0`
- **THEN** the CLI uses version `4.8.0` without querying for the latest release

### Requirement: Version alias resolution
The CLI SHALL resolve `latest` to the newest release for the engine type, using the `imposter-go` repository for the `native` engine and the `imposter-jvm-engine` repository for all other engine types. It SHALL resolve `4` to the newest `imposter-jvm-engine` release and `5` to the newest `imposter-go` release, regardless of engine type.

#### Scenario: latest for the native engine
- **WHEN** the user runs `imposter engine pull -t native`
- **THEN** the version is resolved against the latest `imposter-go` release

#### Scenario: Shorthand 5 with the Docker engine
- **WHEN** the user runs `imposter engine pull -t docker -v 5`
- **THEN** the version is resolved against the latest `imposter-go` release

#### Scenario: Shorthand 4 with the Docker engine
- **WHEN** the user runs `imposter engine pull -t docker -v 4`
- **THEN** the version is resolved against the latest `imposter-jvm-engine` release

### Requirement: Rejecting aliases for the wrong engine line
The CLI SHALL reject the `5` alias for the `jvm` and `unpacked` engine types and the `4` alias for the `native` engine type, before any release lookup. Docker and `awslambda` engine types SHALL accept both aliases.

#### Scenario: JVM engine with alias 5
- **WHEN** the user runs `imposter up -t jvm -v 5`
- **THEN** the CLI exits with the error `engine version alias '5' is not available for the jvm engine type - the JVM engine is version 4 and below`

#### Scenario: Native engine with alias 4
- **WHEN** the user runs `imposter up -t native -v 4`
- **THEN** the CLI exits with the error `engine version alias '4' is not available for the native engine type - the native engine is version 5 and above`

### Requirement: Latest release lookup
The CLI SHALL look up the newest release by querying the GitHub releases API at `https://api.github.com/repos/imposter-project/<repository>/releases/latest` and using the release `tag_name` with any leading `v` removed. If the lookup fails and no usable cached value exists, the command SHALL fail with an error.

#### Scenario: Tag with v prefix
- **WHEN** the latest release has the tag `v5.21.3`
- **THEN** the resolved version is `5.21.3`

#### Scenario: Lookup fails without cache
- **WHEN** the releases API request fails and no cached version is usable
- **THEN** the command fails with an error indicating the latest version could not be resolved

### Requirement: Cached version resolution
The CLI SHALL cache resolved versions for 24 hours in `prefs.json` in the CLI preferences directory (`~/.imposter` by default, overridable with the `prefs.dir` setting), keyed by engine type for `latest` and by repository for the `4` and `5` aliases. A fresh cached value SHALL be used without a network request, except when the user forces an engine pull, in which case the API SHALL always be queried.

#### Scenario: Fresh cached value is reused
- **WHEN** `latest` was resolved for the `docker` engine type less than 24 hours ago
- **AND** the user runs `imposter up` without `--pull`
- **THEN** the cached version is used and no request is made to the releases API

#### Scenario: Stale cache triggers a lookup
- **WHEN** the cached `latest` value is more than 24 hours old
- **THEN** the CLI queries the releases API and stores the newly resolved version and check time in `prefs.json`

#### Scenario: Forced pull bypasses the cache
- **WHEN** the user runs `imposter engine pull -f`
- **THEN** the CLI queries the releases API even if a fresh cached value exists

### Requirement: Pull engine into the local cache
The `imposter engine pull` command SHALL download the requested engine version into the local cache, accepting `--engine-type`/`-t`, `--version`/`-v` (default `latest`) and `--force`/`-f`. Without `--force` it SHALL skip the download when the engine is already present; with `--force` it SHALL download or pull it again. On success it SHALL log `pulled engine version <version>`.

#### Scenario: Pull a specific Docker version
- **WHEN** the user runs `imposter engine pull -t docker -v 4.9.1`
- **THEN** the image `outofcoffee/imposter:4.9.1` is pulled if not already present
- **AND** the CLI logs `pulled engine version 4.9.1`

#### Scenario: Engine already present
- **WHEN** the user runs `imposter engine pull -t jvm -v 4.9.1` and that version is already cached
- **THEN** no download takes place

#### Scenario: Forced pull
- **WHEN** the user runs `imposter engine pull -t jvm -v 4.9.1 -f`
- **THEN** the JAR is downloaded again even though it is already cached

### Requirement: Engine binary cache locations
The CLI SHALL store JVM engine JARs at `~/.imposter/engines/jvm/<version>/imposter.jar`, overridable with the `jvm.binCache` setting, and native engine binaries at `~/.imposter/engines/native/<version>/imposter-go`, overridable with the `native.binCache` setting or the legacy `golang.binCache` setting. When the `jvm.jarFile` setting is set, the `jvm` engine SHALL use that JAR instead of the cache.

#### Scenario: Native binary cache path
- **WHEN** the user runs `imposter engine pull -t native -v 5.21.3`
- **THEN** the binary is extracted to `~/.imposter/engines/native/5.21.3/imposter-go`

#### Scenario: Explicit JAR file
- **WHEN** the `jvm.jarFile` setting points to an existing JAR
- **THEN** the `jvm` engine uses that file without downloading
- **AND** if the file does not exist the CLI fails with `could not stat JAR file`

### Requirement: Engine download sources
The CLI SHALL download JVM JARs from the `imposter-jvm-engine` GitHub release `v<version>` as `imposter.jar`, falling back to `imposter-<version>.jar` when not found. It SHALL download native binaries from the `imposter-go` GitHub release `v<version>` as the archive for the current operating system and architecture, then extract it. Docker images SHALL be pulled from the `outofcoffee` namespace unless the `docker.registry` setting names another.

#### Scenario: Native archive for the platform
- **WHEN** the user pulls native engine version `5.21.3` on Linux amd64
- **THEN** `imposter-go_linux_amd64.tar.gz` is downloaded from the `v5.21.3` release and extracted

#### Scenario: Custom Docker registry
- **WHEN** the `docker.registry` setting is `ghcr.io/someorg`
- **AND** the user pulls Docker engine version `4.9.1`
- **THEN** the image `ghcr.io/someorg/imposter:4.9.1` is pulled

### Requirement: List cached engines
The `imposter engine list` command (alias `ls`) SHALL print a table with `Type` and `Version` columns listing the engine versions present locally. With `--engine-type`/`-t` it SHALL list only that engine type; otherwise it SHALL list every registered engine type. Docker engines SHALL be listed from local images, JVM engines from cache directories containing `imposter.jar`, and native engines from cache version directories.

#### Scenario: List native engines
- **WHEN** native engine versions `5.20.0` and `5.21.3` are cached
- **AND** the user runs `imposter engine ls -t native`
- **THEN** the table contains rows `native | 5.20.0` and `native | 5.21.3`

#### Scenario: JVM cache directory without a JAR
- **WHEN** the JVM cache contains a version directory without `imposter.jar`
- **THEN** that version is not listed

### Requirement: Prerequisite checks with doctor
The `imposter doctor` command SHALL check the Docker and JVM engine prerequisites and print a report with `SUMMARY`, `DOCKER ENGINE` and `JVM ENGINE` sections. The Docker check SHALL connect to the Docker daemon and report its version. The JVM check SHALL locate `java` (on the `PATH`, else via `JAVA_HOME`, else on macOS via `/usr/libexec/java_home`) and report the output of `java -version`.

#### Scenario: Docker available
- **WHEN** Docker is running and the user runs `imposter doctor`
- **THEN** the Docker section includes `Connected to Docker` and `Docker version installed`

#### Scenario: Java not found
- **WHEN** no Java installation can be found and the user runs `imposter doctor`
- **THEN** the JVM section includes `Failed to find JVM installation`

### Requirement: Doctor summary
The `imposter doctor` summary SHALL state that Imposter should be able to run when at least one of the Docker or JVM engines is supported, suggesting `'--engine-type docker'` and/or `'--engine-type jvm'` for `imposter up` according to which are supported; otherwise it SHALL state that Imposter may not be able to run.

#### Scenario: Both engines available
- **WHEN** Docker is running and Java is installed
- **AND** the user runs `imposter doctor`
- **THEN** the summary says Imposter should be able to run and suggests `'--engine-type docker' or '--engine-type jvm'`

#### Scenario: No engines available
- **WHEN** Docker cannot be reached and no Java installation can be found
- **AND** the user runs `imposter doctor`
- **THEN** the summary states that Imposter may not be able to run
