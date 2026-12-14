# mock-instance-management Specification

## Purpose
`imposter list` and `imposter down` let users discover and stop Imposter mocks that are running locally, whether they were started in the foreground or detached. Listing reports each mock's ID, name, port and health across the Docker, JVM and native engine types; stopping targets a single mock by ID (given directly or read from an ID file written by `imposter up --id-file`) or every managed mock at once.

## Requirements

### Requirement: List command and alias
The CLI SHALL provide an `imposter list` command, also available as `imposter ls`, that lists running Imposter mocks and reports their health. Unknown flags, including `--all`, MUST be rejected with an error.

#### Scenario: Alias
- **WHEN** the user runs `imposter ls`
- **THEN** the CLI behaves exactly as `imposter list`

#### Scenario: Removed --all flag
- **WHEN** the user runs `imposter list --all`
- **THEN** the command fails with an unknown flag error

### Requirement: Discovery of running mocks per engine type
The CLI SHALL discover running mocks for each engine type: Docker containers carrying the Imposter managed label, `java` processes running an Imposter JAR or the Imposter launcher class (JVM engine), and `imposter-go` processes (native engine). Docker mocks SHALL be identified by their 12-character short container ID and process mocks by their process ID. Each mock's port SHALL be taken from the container's published host port or from the process's configured listen port.

#### Scenario: Docker mock started by imposter up
- **WHEN** a mock was started with `imposter up -t docker -p 8080`
- **THEN** `imposter list` reports it with its 12-character container ID, its container name and port 8080

#### Scenario: JVM mock port
- **WHEN** a JVM Imposter process is running with `--listenPort=9090` on its command line
- **THEN** it is reported with its process ID and port 9090
- **AND** without a listen port argument it is reported with port 8443 if TLS is enabled on its command line, otherwise 8080

#### Scenario: Native mock port
- **WHEN** an `imposter-go` process is running with `IMPOSTER_PORT=9000` in its environment
- **THEN** `imposter list` reports it with its process ID as the ID and port 9000
- **AND** without `IMPOSTER_PORT` it is reported with port 8080

### Requirement: Mock health reporting
For each listed mock, the CLI SHALL report health as `healthy` when an HTTP GET to `http://localhost:<port>/system/status` returns HTTP 200 within two seconds, `unhealthy` when that request fails or returns any other status, and `unknown` when no port could be determined for the mock.

#### Scenario: Healthy mock
- **WHEN** a listed mock's status endpoint returns HTTP 200
- **THEN** its health is reported as `healthy`

#### Scenario: Unresponsive mock
- **WHEN** a listed mock's status endpoint cannot be reached
- **THEN** its health is reported as `unhealthy` and the CLI logs that the healthcheck request failed

### Requirement: Listing across all engine types
By default, `imposter list` SHALL list mocks for the Docker, JVM and native engine types and render a single table with the columns `ID`, `Name`, `Port`, `Health` and `Engine`, where `Engine` is `docker`, `jvm` or `native`. If listing fails for one engine type (for example because Docker is unavailable), the CLI SHALL log a warning naming that engine type and continue listing the others. The table header SHALL be printed even when no mocks are found.

#### Scenario: Mocks on several engines
- **WHEN** one Docker mock and one JVM mock are running and the user runs `imposter list`
- **THEN** both appear in one table, with `docker` and `jvm` respectively in the `Engine` column

#### Scenario: Docker unavailable
- **WHEN** the Docker daemon cannot be reached and a native mock is running
- **THEN** the CLI warns `failed to list docker mocks: ...` and still lists the native mock

### Requirement: Filtering the list by engine type
When `-t`/`--engine-type` is given, `imposter list` SHALL list only mocks for that engine type and SHALL render the table without the `Engine` column. If listing for that engine type fails, the CLI MUST exit with a fatal `failed to list mocks` error.

#### Scenario: Filter to JVM mocks
- **WHEN** the user runs `imposter list -t jvm`
- **THEN** only JVM mocks are listed, under the columns `ID`, `Name`, `Port` and `Health`

### Requirement: Quiet listing
With `-q`/`--quiet`, `imposter list` SHALL print only the ID of each mock found, one per line, and SHALL NOT render the table.

#### Scenario: Quiet output
- **WHEN** two mocks with IDs `abc123def456` and `4321` are running and the user runs `imposter list -q`
- **THEN** the output consists of `abc123def456` and `4321` on separate lines, with no table

### Requirement: Health-based exit code for list
With `-x`/`--exit-code-health`, `imposter list` SHALL exit with status 0 only when at least one mock was found and every listed mock is `healthy`; otherwise it MUST exit with status 1. Without this flag, the exit status SHALL NOT depend on mock health.

#### Scenario: All mocks healthy
- **WHEN** two mocks are running, both healthy, and the user runs `imposter list -x`
- **THEN** the command exits with status 0

#### Scenario: No mocks running
- **WHEN** no mocks are running and the user runs `imposter list -x`
- **THEN** the command exits with status 1

#### Scenario: One mock unhealthy
- **WHEN** one listed mock is `unhealthy` or `unknown` and the user runs `imposter list -x`
- **THEN** the command exits with status 1

### Requirement: Stop a mock by ID
`imposter down <ID>` SHALL search the Docker, JVM and native engine types for a managed mock with the given ID and stop the first match: for Docker, a container carrying the Imposter managed label SHALL be force-removed; for JVM and native engines, an Imposter process whose process ID equals the ID SHALL be killed. On success the CLI SHALL log `stopped mock <ID> (<engine> engine)`. The command MUST accept at most one positional argument.

#### Scenario: Stop a detached Docker mock
- **WHEN** a Docker mock with ID `abc123def456` is running and the user runs `imposter down abc123def456`
- **THEN** its container is removed and the CLI logs `stopped mock abc123def456 (docker engine)`

#### Scenario: Stop a process mock
- **WHEN** a native mock with process ID `4321` is running and the user runs `imposter down 4321`
- **THEN** that process is killed and the CLI logs `stopped mock 4321 (native engine)`

### Requirement: Errors when stopping by ID
If no engine type has a managed mock with the given ID, `imposter down <ID>` MUST exit with a fatal error stating `no managed mock found with ID "<ID>"` and suggesting `imposter ls`. If every engine type could not be queried, the CLI MUST instead exit with a fatal `failed to query any engine` error listing each engine's error. A failure to query some, but not all, engine types SHALL NOT by itself cause an error when the mock is found in another engine.

#### Scenario: Unknown ID
- **WHEN** the user runs `imposter down definitely-not-a-real-mock-id`
- **THEN** the CLI exits with a non-zero status and the error `no managed mock found with ID "definitely-not-a-real-mock-id" (run 'imposter ls' to see running mocks)`

### Requirement: Stop a mock using an ID file
With `--id-file <path>`, `imposter down` SHALL read the mock ID from the file, trimming surrounding whitespace, and stop that mock as for an ID argument. If the file cannot be read, or contains no ID after trimming, the CLI MUST exit with a fatal error.

#### Scenario: ID file written by up
- **WHEN** `imposter up -d --id-file mock.id` was run earlier and the user runs `imposter down --id-file mock.id`
- **THEN** the mock whose ID is in `mock.id` is stopped

#### Scenario: Empty ID file
- **WHEN** the ID file contains only whitespace
- **THEN** the CLI exits with a fatal error stating that the id file contains no mock ID

#### Scenario: Missing ID file
- **WHEN** the path given to `--id-file` does not exist
- **THEN** the CLI exits with a fatal error

### Requirement: Stop all managed mocks
With `-a`/`--all`, `imposter down` SHALL stop every managed mock for the Docker, JVM and native engine types, logging progress per engine type. If stopping fails for one engine type, the CLI SHALL log a warning and continue with the others. On completion it SHALL log `stopped <n> managed mock(s) in total`, or `no managed mocks were found` when none were stopped.

#### Scenario: Stop everything
- **WHEN** one Docker mock and one native mock are running and the user runs `imposter down --all`
- **THEN** both are stopped and the CLI logs `stopped 2 managed mock(s) in total`

#### Scenario: Nothing running
- **WHEN** no managed mocks are running and the user runs `imposter down -a`
- **THEN** the CLI logs `no managed mocks were found`

### Requirement: Down argument validation
`imposter down` MUST require exactly one way of selecting mocks. Combining `--all` with an ID argument or with `--id-file`, or combining an ID argument with `--id-file`, MUST cause a fatal error. Running `imposter down` with no ID, no `--id-file` and no `--all` MUST cause a fatal error explaining that a mock ID is required and pointing to `--all`, `--id-file` and `imposter ls`.

#### Scenario: Bare down
- **WHEN** the user runs `imposter down` with no arguments or flags
- **THEN** the CLI exits with a fatal error stating that a mock ID is required (or to use `--all` or `--id-file`)

#### Scenario: ID with --all
- **WHEN** the user runs `imposter down --all abc123`
- **THEN** the CLI exits with the fatal error `cannot specify --all together with a mock ID or --id-file`

#### Scenario: ID with --id-file
- **WHEN** the user runs `imposter down abc123 --id-file mock.id`
- **THEN** the CLI exits with the fatal error `cannot specify both a mock ID and --id-file`
