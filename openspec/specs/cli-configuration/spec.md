# cli-configuration Specification

## Purpose
The Imposter CLI reads its settings (such as engine type, engine version, Docker and JVM options, plugins and environment variables for the mock) from a global CLI configuration file, `IMPOSTER_`-prefixed environment variables and a per-project `imposter-project.yaml` file kept alongside the mocks. `imposter config` writes per-directory settings to that project file, and the `--log-level` flag controls the verbosity of the CLI's own logging.

## Requirements

### Requirement: Global CLI configuration file
The CLI SHALL read global settings from a file named `config` in `$HOME/.imposter` (for example `$HOME/.imposter/config.yaml`), provided that directory exists. The global `--config` flag SHALL override this, causing the CLI to read settings from the given file path instead. If no configuration file is found or it cannot be read, the CLI SHALL continue using defaults and other configuration sources without failing.

#### Scenario: Default global configuration file
- **WHEN** `$HOME/.imposter/config.yaml` contains `engine: native` and the user runs a command without `--config`
- **THEN** the configured engine type is `native`

#### Scenario: Configuration file override
- **WHEN** the user runs `imposter up --config /etc/imposter/cli.yaml`
- **THEN** settings are read from `/etc/imposter/cli.yaml` instead of `$HOME/.imposter/config.yaml`

#### Scenario: No configuration file
- **WHEN** `$HOME/.imposter` does not exist and `--config` is not given
- **THEN** the command runs using default settings

### Requirement: Engine selection settings
The CLI SHALL use the `engine` setting as the engine type when no engine type flag is given (accepting `golang` as an alias for `native`), and the `version` setting as the engine version when no version flag is given. Engine type defaults and version resolution are described in engine-management.

#### Scenario: Engine type from configuration
- **WHEN** the global configuration contains `engine: native` and the user runs `imposter up` without `-t`
- **THEN** the native engine is used

#### Scenario: Legacy engine alias
- **WHEN** the global configuration contains `engine: golang`
- **THEN** the engine type is treated as `native`

### Requirement: Engine-specific settings
The CLI SHALL recognise these engine-specific settings:
- `docker.registry`, `docker.bindFlags`, `docker.containerUser`: Docker image registry, bind-mount flags and container user
- `jvm.jarFile`, `jvm.binCache` (default `$HOME/.imposter/engines/jvm`), `jvm.distroDir`: JVM JAR override, JAR cache and unpacked distribution directories
- `native.binCache` (default `$HOME/.imposter/engines/native`): native binary cache directory

Plugin settings are described in plugin-management.

#### Scenario: Docker bind flags from configuration
- **WHEN** the global configuration contains `docker: {bindFlags: ":z"}`
- **THEN** the Docker engine appends `:z` to the configuration directory bind mount

### Requirement: Mock environment variables setting
The CLI SHALL pass each entry of the `env` map setting to the mock engine as an environment variable (with the name in upper case) when running a mock, unless a variable with the same name is passed on the command line, which SHALL take precedence.

#### Scenario: Environment variables for the mock
- **WHEN** the configuration contains `env: {IMPOSTER_EXAMPLE: some-value}` and the user runs `imposter up`
- **THEN** the mock engine is started with `IMPOSTER_EXAMPLE=some-value`

### Requirement: Environment variable overrides
The CLI SHALL allow any setting to be supplied as an environment variable named with the prefix `IMPOSTER_` followed by the setting key in upper case, with `.` replaced by `_`. A setting supplied as an environment variable SHALL take precedence over the same setting in a configuration file.

#### Scenario: Engine type from environment
- **WHEN** `IMPOSTER_ENGINE=jvm` is set and the global configuration contains `engine: docker`
- **THEN** the configured engine type is `jvm`

#### Scenario: Nested key from environment
- **WHEN** `IMPOSTER_DOCKER_CONTAINERUSER=1000` is set
- **THEN** the `docker.containerUser` setting is `1000`

### Requirement: Project configuration file
When running a mock (`imposter up`) or creating a bundle (`imposter bundle`), the CLI SHALL look in the mock configuration directory for a project configuration file named `imposter-project` with a `.yaml`, `.yml` or `.json` extension and, if found, SHALL merge its settings over the global configuration so that its values take precedence.

#### Scenario: Project file overrides global setting
- **WHEN** the global configuration contains `version: 4.9.1` and the mock directory's `imposter-project.yaml` contains `version: 5`
- **THEN** `imposter up` in that directory uses the version `5`

### Requirement: Legacy project configuration file
The CLI SHALL still honour a project configuration file with the legacy name `.imposter` (with a `.yaml`, `.yml` or `.json` extension), logging a deprecation warning recommending a rename to `imposter-project.yaml`. When both a legacy and an `imposter-project` file exist, the `imposter-project` file's values SHALL take precedence.

#### Scenario: Legacy project file
- **WHEN** the mock directory contains only `.imposter.yaml`
- **THEN** its settings are applied
- **AND** the CLI logs a warning that the file name is deprecated and should be renamed to `imposter-project.yaml`

#### Scenario: Canonical file preferred over legacy
- **WHEN** the mock directory contains `.imposter.yaml` with `engine: docker` and `imposter-project.yaml` with `engine: native`
- **THEN** the engine type is `native`

### Requirement: Minimum CLI version
When the project configuration is merged (for `imposter up` and `imposter bundle`) and the resulting configuration specifies `cli.version`, the CLI SHALL compare it with its own version as a semantic version and MUST exit with a fatal error `CLI version requirement not met [required: <required>, current: <current>]` if its own version is lower. An unparseable required or current version MUST also cause a fatal error. Development builds (version `dev`) SHALL skip the check with a warning.

#### Scenario: Requirement met
- **WHEN** `imposter-project.yaml` contains `cli: {version: "1.0.0"}` and the CLI version is `1.2.0`
- **THEN** the command proceeds

#### Scenario: Requirement not met
- **WHEN** `imposter-project.yaml` contains `cli: {version: "1.0.0"}` and the CLI version is `0.9.0`
- **THEN** the CLI exits with a fatal error stating the CLI version requirement is not met

### Requirement: Writing per-directory configuration
`imposter config key=value [key=value...]` SHALL write each setting into the project configuration file in the current working directory: an existing `imposter-project` or legacy `.imposter` file SHALL be updated in place, otherwise `imposter-project.yaml` SHALL be created. Surrounding double quotes SHALL be removed from values. Any key SHALL be accepted. On success the CLI SHALL log `set CLI config for: <directory>`.

#### Scenario: Create project file
- **WHEN** the user runs `imposter config engine=native` in a directory with no project configuration file
- **THEN** `imposter-project.yaml` is created containing `engine: native`

#### Scenario: Arbitrary key
- **WHEN** the user runs `imposter config foo=bar`
- **THEN** the project configuration file contains `foo: bar`

### Requirement: Per-directory configuration help
`imposter config` SHALL offer `engine` and `version` as the supported keys in help and shell completion. Arguments without `=` SHALL be skipped with a warning. When no arguments, or no valid `key=value` pairs, are given, the CLI SHALL print the command usage and `Supported config keys: engine, version` to standard error and MUST exit with a non-zero status without writing any file.

#### Scenario: No arguments
- **WHEN** the user runs `imposter config` with no arguments
- **THEN** usage and `Supported config keys: engine, version` are printed to standard error
- **AND** the CLI exits with status 1

#### Scenario: Argument without equals sign
- **WHEN** the user runs `imposter config engine`
- **THEN** the CLI warns that `engine` is an invalid config item, prints the usage and exits with status 1

### Requirement: Log level flag
The global `--log-level` flag SHALL set the CLI's log level, accepting `trace`, `debug`, `info`, `warn` and `error` (offered in shell completion), and SHALL default to `debug`; an unrecognised level SHALL fall back to `debug`. The resulting level, in upper case, SHALL be passed to mock engines started by `imposter up` as `IMPOSTER_LOG_LEVEL` unless that variable is set explicitly.

#### Scenario: Explicit log level
- **WHEN** the user runs `imposter workspace list --log-level trace`
- **THEN** trace-level messages are logged

#### Scenario: Unrecognised level
- **WHEN** the user runs a command with `--log-level verbose`
- **THEN** the CLI logs at `debug` level

### Requirement: Log level environment variables
At start-up, before command-line flags are processed, the CLI SHALL set its log level from the `LOG_LEVEL` environment variable, or else `IMPOSTER_CLI_LOG_LEVEL`, or else `debug`. Because `--log-level` has a default value, the flag's value SHALL then be applied once flags are processed, and therefore SHALL determine the log level for the command's execution whether or not the flag is given explicitly.

#### Scenario: Environment variable without flag
- **WHEN** `LOG_LEVEL=trace` is set and the user runs `imposter workspace list` without `--log-level`
- **THEN** the command executes at the flag's default `debug` level and trace-level messages are not logged
