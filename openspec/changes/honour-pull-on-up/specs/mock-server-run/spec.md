# Spec Delta

## MODIFIED Requirements

### Requirement: Engine selection for up
The CLI SHALL select the engine type from `-t`/`--engine-type`, then from configured settings, otherwise `docker`; an unsupported engine type MUST cause a fatal error. Unless the engine is a sealed distribution, the CLI SHALL resolve the engine version (`-v`/`--version`, default `latest`) before starting, and `--pull` SHALL resolve version aliases without a cached result and re-fetch the engine on start. Version resolution and engine fetching are covered by the engine-management capability.

#### Scenario: Default engine type
- **WHEN** the user runs `imposter up` with no engine type configured anywhere and no pinned version
- **THEN** the mock is started using the `docker` engine type

#### Scenario: Explicit engine type
- **WHEN** the user runs `imposter up -t native`
- **THEN** the mock is started as a native engine process

#### Scenario: Unsupported engine type
- **WHEN** the user runs `imposter up -t foo`
- **THEN** the CLI exits with a fatal error reporting `unsupported engine type: foo`

#### Scenario: Forced pull re-pulls a cached Docker image
- **WHEN** the image `outofcoffee/imposter:4.9.1` is already present locally
- **AND** the user runs `imposter up -t docker -v 4.9.1 --pull`
- **THEN** the image is pulled from the registry again before the mock is started

#### Scenario: Forced pull re-downloads a cached engine binary
- **WHEN** native engine version `5.21.3` is already cached
- **AND** the user runs `imposter up -t native -v 5.21.3 --pull`
- **THEN** the binary is downloaded again and the downloaded binary is used to start the mock

#### Scenario: Forced pull re-downloads a cached JVM engine
- **WHEN** JVM engine version `4.9.1` is already cached
- **AND** the user runs `imposter up -t jvm -v 4.9.1 --pull`
- **THEN** the JAR is downloaded again and the downloaded JAR is used to start the mock

#### Scenario: Cached engine reused without forced pull
- **WHEN** JVM engine version `4.9.1` is already cached
- **AND** the user runs `imposter up -t jvm -v 4.9.1` without `--pull`
- **THEN** the cached JAR is used and no download takes place

#### Scenario: Cached Docker image reused without forced pull
- **WHEN** the image `outofcoffee/imposter:4.9.1` is already present locally
- **AND** the user runs `imposter up -t docker -v 4.9.1` without `--pull`
- **THEN** the cached image is used and no pull takes place

#### Scenario: Cached native binary reused without forced pull
- **WHEN** native engine version `5.21.3` is already cached
- **AND** the user runs `imposter up -t native -v 5.21.3` without `--pull`
- **THEN** the cached binary is used and no download takes place

#### Scenario: Restart after a forced pull does not pull again
- **WHEN** the user runs `imposter up --pull` and the mock has started
- **AND** a configuration file is then edited, triggering an automatic restart
- **THEN** the mock is restarted using the engine fetched on start, without pulling it again
