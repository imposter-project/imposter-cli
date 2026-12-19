## MODIFIED Requirements

### Requirement: Log level flag
The global `--log-level` flag SHALL set the CLI's log level, accepting `trace`, `debug`, `info`, `warn` and `error` (offered in shell completion), and SHALL default to `debug`; when the flag is not passed explicitly, the log level SHALL be determined as described in "Log level environment variables". An unrecognised level SHALL fall back to `debug`. The effective level, in upper case, SHALL be passed to mock engines started by `imposter up` as `IMPOSTER_LOG_LEVEL` unless that variable is set explicitly.

#### Scenario: Explicit log level
- **WHEN** the user runs `imposter workspace list --log-level trace`
- **THEN** trace-level messages are logged

#### Scenario: Unrecognised level
- **WHEN** the user runs a command with `--log-level verbose`
- **THEN** the CLI logs at `debug` level

#### Scenario: Effective level passed to the engine
- **WHEN** `LOG_LEVEL=info` is set and the user runs `imposter up` without `--log-level` and without setting `IMPOSTER_LOG_LEVEL`
- **THEN** the mock engine is started with `IMPOSTER_LOG_LEVEL=INFO`

### Requirement: Log level environment variables
The CLI SHALL determine its log level from an explicitly passed `--log-level` flag, or else the `IMPOSTER_CLI_LOG_LEVEL` environment variable, or else `LOG_LEVEL`, or else `debug`; an empty or whitespace-only value SHALL be treated as not set. Before command-line flags are processed, the CLI SHALL log at the level given by the environment variables, or else `debug`. Once flags are processed, the effective level SHALL apply, including whilst the CLI configuration file is read.

#### Scenario: Environment variable without flag
- **WHEN** `LOG_LEVEL=trace` is set and the user runs `imposter workspace list` without `--log-level`
- **THEN** the command executes at `trace` level and trace-level messages are logged

#### Scenario: CLI-specific environment variable without flag
- **WHEN** `IMPOSTER_CLI_LOG_LEVEL=trace` is set, `LOG_LEVEL` is not set, and the user runs `imposter workspace list` without `--log-level`
- **THEN** the command executes at `trace` level

#### Scenario: IMPOSTER_CLI_LOG_LEVEL takes precedence over LOG_LEVEL
- **WHEN** `IMPOSTER_CLI_LOG_LEVEL=trace` and `LOG_LEVEL=warn` are both set and the user runs a command without `--log-level`
- **THEN** the command executes at `trace` level

#### Scenario: Explicit flag overrides environment variable
- **WHEN** `LOG_LEVEL=trace` is set, a CLI configuration file exists, and the user runs `imposter workspace list --log-level info`
- **THEN** the command executes at `info` level and no trace-level messages are logged, including whilst the configuration file is read

#### Scenario: Explicit default value overrides environment variable
- **WHEN** `LOG_LEVEL=trace` is set and the user runs a command with `--log-level debug`
- **THEN** the command executes at `debug` level

#### Scenario: Neither flag nor environment variable
- **WHEN** neither `LOG_LEVEL` nor `IMPOSTER_CLI_LOG_LEVEL` is set and the user runs a command without `--log-level`
- **THEN** the command executes at `debug` level

## ADDED Requirements

### Requirement: Log level normalisation
A log level given by the `--log-level` flag or a log level environment variable SHALL be matched ignoring case and surrounding whitespace, with `warning` accepted as `warn`. Any other value, including `fatal` and `panic`, SHALL be treated as unrecognised: the CLI SHALL log at `debug` and the level passed to mock engines SHALL be `DEBUG`.

#### Scenario: Alternative spelling in an environment variable
- **WHEN** `LOG_LEVEL=warning` is set and the user runs `imposter up` without `--log-level` and without setting `IMPOSTER_LOG_LEVEL`
- **THEN** the CLI logs at `warn` level and the mock engine is started with `IMPOSTER_LOG_LEVEL=WARN`

#### Scenario: Case and whitespace are ignored
- **WHEN** `LOG_LEVEL=" Info "` is set and the user runs a command without `--log-level`
- **THEN** the command executes at `info` level

#### Scenario: Unrecognised environment variable value
- **WHEN** `LOG_LEVEL=verbose` is set and the user runs `imposter up` without `--log-level` and without setting `IMPOSTER_LOG_LEVEL`
- **THEN** the CLI logs at `debug` level and the mock engine is started with `IMPOSTER_LOG_LEVEL=DEBUG`
