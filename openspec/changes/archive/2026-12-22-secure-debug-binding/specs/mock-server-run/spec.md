## MODIFIED Requirements

### Requirement: Debug mode
With `--debug-mode`, the CLI SHALL set `JAVA_TOOL_OPTIONS` in the engine environment to enable a JDWP debug agent listening on port 8000, and for Docker engine types SHALL additionally publish port 8000 from the container. The debug listener and Docker host publishing SHALL use `127.0.0.1` by default.

#### Scenario: Default host JVM debug mode
- **WHEN** the user runs `imposter up --debug-mode` with a host JVM engine and no `--debug-host`
- **THEN** the JDWP agent listens on `127.0.0.1:8000`

#### Scenario: Docker debug mode
- **WHEN** the user runs `imposter up --debug-mode` with the Docker engine and no `--debug-host`
- **THEN** host port 8000 is published on `127.0.0.1` alongside the unchanged mock port binding

## ADDED Requirements

### Requirement: Debug host selection
`--debug-host <IP>` SHALL override only the debug bind address; the normal mock port binding SHALL remain unchanged. Remote debugging SHALL require an explicit `--debug-host <IP>` selection.

#### Scenario: Explicit remote debug mode
- **WHEN** the user runs `imposter up --debug-mode --debug-host 0.0.0.0`
- **THEN** the debug agent is reachable on all IPv4 interfaces

### Requirement: Debug host validation
The `--debug-host` value MUST be a valid IP address. An invalid address SHALL cause a fatal error before the engine starts.

#### Scenario: Invalid debug host
- **WHEN** the user supplies a `--debug-host` value that is not a valid IP address
- **THEN** the CLI exits with a fatal error before starting the engine

### Requirement: Debug host warnings
Selecting a non-loopback address SHALL produce a warning that the unauthenticated debug agent is exposed. Supplying `--debug-host` without `--debug-mode` SHALL produce a warning, SHALL NOT enable debugging and SHALL NOT publish a debug port.

#### Scenario: Non-loopback debug host
- **WHEN** the user selects a non-loopback `--debug-host` address
- **THEN** the CLI warns that the unauthenticated debug agent is exposed

#### Scenario: Debug host without debug mode
- **WHEN** the user supplies `--debug-host` without `--debug-mode`
- **THEN** the CLI warns that the option is ignored and starts no debug agent or debug-port publishing
