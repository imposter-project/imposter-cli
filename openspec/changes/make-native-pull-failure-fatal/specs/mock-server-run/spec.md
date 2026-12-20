# Spec Delta

## ADDED Requirements

### Requirement: Failed engine provisioning is fatal
When provisioning an engine fails on start, the CLI MUST exit with a fatal error for every engine type, including the native engine. This applies on restart as well as on initial start.

#### Scenario: Native engine download fails on start
- **WHEN** the native engine binary cannot be downloaded or fetched and the user runs `imposter up -t native`
- **THEN** the CLI exits with a fatal error and does not start a mock

#### Scenario: Native engine provisioning fails on restart
- **WHEN** a running native mock is restarted and provisioning the engine fails
- **THEN** the CLI exits with a fatal error instead of continuing with no mock running

#### Scenario: Provisioning failure is fatal for other engine types
- **WHEN** provisioning the Docker image or JVM engine fails on start or restart
- **THEN** the CLI exits with a fatal error, as it already does
