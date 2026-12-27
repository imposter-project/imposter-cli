# Spec Delta

## MODIFIED Requirements

### Requirement: Engine environment variables
The CLI SHALL pass each `-e`/`--env KEY=VALUE` argument to the mock engine and set it in the CLI's own environment. Entries under the `env` key of the CLI configuration SHALL be passed with upper-cased keys, with `-e` values taking precedence. Variables in the CLI's environment starting with `IMPOSTER_` or `JAVA_TOOL_OPTIONS=` SHALL be passed through unless overridden, and `IMPOSTER_LOG_LEVEL` SHALL default to the CLI log level.

#### Scenario: Explicit environment variable
- **WHEN** the user runs `imposter up -e IMPOSTER_FOO=bar`
- **THEN** the engine is started with `IMPOSTER_FOO=bar` in its environment

#### Scenario: CLI argument overrides config file
- **WHEN** the CLI configuration contains `env: { imposter_foo: fromconfig }` and the user passes `-e IMPOSTER_FOO=fromcli`
- **THEN** the engine receives `IMPOSTER_FOO=fromcli` and not the configuration value

#### Scenario: Inherited variable
- **WHEN** the CLI is run with `IMPOSTER_BAR=baz` set in its environment and no `-e` value for it
- **THEN** the engine receives `IMPOSTER_BAR=baz`

#### Scenario: Empty inherited log level
- **WHEN** the CLI is run with `IMPOSTER_LOG_LEVEL=` set in its environment and no explicit `-e` value for it
- **THEN** the engine is started with `IMPOSTER_LOG_LEVEL` set to the effective CLI log level
