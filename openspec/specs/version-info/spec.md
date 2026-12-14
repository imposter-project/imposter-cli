# version-info Specification

## Purpose
Report the version of the Imposter CLI and, optionally, of the locally installed mock engine, in plain text or JSON. This lets users and tools confirm which CLI build and engine release are in use, for example when diagnosing problems or checking compatibility.

## Requirements

### Requirement: CLI version reporting
The `imposter version` command SHALL print the CLI version under the property name `imposter-cli`. The CLI version SHALL be the value set at build time, or `dev` for builds where no version was set. Output SHALL be written to standard error.

#### Scenario: Print CLI version
- **WHEN** the user runs `imposter version` on a CLI built as version `1.2.3`
- **THEN** the output is `imposter-cli 1.2.3`

#### Scenario: Development build
- **WHEN** the user runs `imposter version` on a build without an embedded version
- **THEN** the output is `imposter-cli dev`

### Requirement: Output formats
The `imposter version` command SHALL accept `--output-format`/`-o` with the values `plain` (the default) and `json`. In `plain` format each property SHALL be printed on its own line as `<name> <value>`; in `json` format the properties SHALL be printed as a JSON object of string values. In both formats properties SHALL be sorted alphabetically by name. Any other format value SHALL cause the command to terminate with an `unsupported output format` error.

#### Scenario: JSON output
- **WHEN** the user runs `imposter version -o json` on a development build
- **THEN** the output is a JSON object `{"imposter-cli": "dev"}`, with each property on its own line indented by two spaces

#### Scenario: Unsupported format
- **WHEN** the user runs `imposter version -o xml`
- **THEN** the command terminates with an error stating `unsupported output format: xml`

### Requirement: Full version including engine
When `--full` is passed, the `imposter version` command SHALL additionally report the engine for the selected engine type (`--engine-type`/`-t`, otherwise the configured engine type, defaulting to `docker`). It SHALL determine the engine version from the `version` setting (default `latest`) using only locally installed engines and without querying the releases API: `latest` SHALL select the highest installed version, a `4` or `5` alias SHALL select the highest installed version with that major version, and an exact version SHALL be used as given. It SHALL print that version as `imposter-engine` and the version string reported by running that engine as `engine-output`.

#### Scenario: Full output with an installed engine
- **WHEN** JVM engine version `4.9.1` is installed and is the highest installed JVM version
- **AND** the user runs `imposter version --full -t jvm` with no version configured
- **THEN** the output lists `engine-output` (the version string reported by the engine, such as `4.9.1`), `imposter-cli <cli version>` and `imposter-engine 4.9.1`, each on its own line in that order

#### Scenario: Full JSON output
- **WHEN** the user runs `imposter version --full -o json` and an engine is available
- **THEN** the JSON object contains the keys `engine-output`, `imposter-cli` and `imposter-engine`

### Requirement: Engine version unavailable
When `--full` is passed and no engine of the selected type is installed, or no installed engine matches the configured `latest` or major-version alias, the `imposter version` command SHALL report `imposter-engine` as `none` and SHALL omit `engine-output`. If running the engine to obtain its version string fails, the command SHALL log a warning and report `engine-output` as `error`.

#### Scenario: No engine installed
- **WHEN** no native engines are installed
- **AND** the user runs `imposter version --full -t native`
- **THEN** the output contains `imposter-engine none`
- **AND** does not contain `engine-output`

#### Scenario: No installed engine for the alias
- **WHEN** the only Docker engine image present locally is version `4.9.1`
- **AND** the `version` setting is `5`
- **AND** the user runs `imposter version --full -t docker`
- **THEN** the output contains `imposter-engine none`

### Requirement: Root version flag
The root command SHALL accept a `--version` flag which, when passed without a subcommand, SHALL print the CLI version in JSON format (equivalent to `imposter version -o json` without `--full`) to standard error. Without the flag or a subcommand, the root command SHALL print its usage help.

#### Scenario: imposter --version
- **WHEN** the user runs `imposter --version` on a development build
- **THEN** the output is a JSON object containing only the `imposter-cli` property with value `dev`

#### Scenario: No arguments
- **WHEN** the user runs `imposter` with no flags or subcommand
- **THEN** the usage help is printed
