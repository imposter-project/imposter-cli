# mock-server-run Specification

## Purpose
`imposter up [CONFIG_DIR]` starts a live mock of one or more APIs from a directory of Imposter configuration files, using the selected engine type (Docker container, JVM process or native binary). It validates that configuration exists, prepares the engine environment, waits for the mock to become healthy and then either keeps it running in the foreground (optionally restarting it when the configuration changes) or hands it off to run in the background.

## Requirements

### Requirement: Configuration directory resolution
The CLI SHALL accept at most one positional argument naming the configuration directory, SHALL resolve it to an absolute path, and SHALL use the current working directory when no argument is given.

#### Scenario: No directory argument
- **WHEN** the user runs `imposter up` with no positional argument
- **THEN** the current working directory is used as the configuration directory

#### Scenario: Relative directory argument
- **WHEN** the user runs `imposter up ./mocks`
- **THEN** the configuration directory is the absolute path of `./mocks`

#### Scenario: Too many arguments
- **WHEN** the user runs `imposter up dir1 dir2`
- **THEN** the command is rejected with an argument count error

### Requirement: Configuration file discovery
The CLI SHALL treat a directory as containing Imposter configuration when it holds at least one file whose name ends in `-config.yaml`, `-config.yml` or `-config.json`. By default only the top level of the directory MUST be scanned; with `-r`/`--recursive-config-scan` (or when the `IMPOSTER_CONFIG_SCAN_RECURSIVE` setting is true) subdirectories SHALL also be scanned. When `-r` is given the CLI SHALL also set `IMPOSTER_CONFIG_SCAN_RECURSIVE=true` in the environment passed to the engine.

#### Scenario: Configuration file at top level
- **WHEN** the configuration directory contains `petstore-config.yaml`
- **THEN** configuration is considered present and startup continues

#### Scenario: Configuration only in a subdirectory without recursive scan
- **WHEN** the only configuration file is `sub/api-config.json` and `-r` is not given
- **THEN** no configuration is considered present

#### Scenario: Configuration only in a subdirectory with recursive scan
- **WHEN** the only configuration file is `sub/api-config.json` and the user passes `-r`
- **THEN** configuration is considered present and the engine is started with `IMPOSTER_CONFIG_SCAN_RECURSIVE=true`

### Requirement: Missing or invalid configuration directory
When the configuration directory does not exist, is not a directory, or contains no configuration files, and `-s`/`--scaffold` is not set, the CLI MUST exit with a fatal error and SHALL NOT start a mock. When no configuration files are found, the error message SHALL name the directory and suggest running `imposter scaffold`.

#### Scenario: No configuration files and no scaffold flag
- **WHEN** the user runs `imposter up` in a directory with no `*-config.yaml`, `*-config.yml` or `*-config.json` files
- **THEN** the CLI logs `No Imposter configuration files found in: <dir>` with the hint `Consider running 'imposter scaffold' first.`
- **AND** exits with a non-zero status without starting a mock

#### Scenario: Path is a file
- **WHEN** the user runs `imposter up some-file.txt`
- **THEN** the CLI exits with a fatal error stating that the path is not a directory

### Requirement: Scaffold missing configuration on start
When `-s`/`--scaffold` is set and no configuration is found, the CLI SHALL generate Imposter configuration from the OpenAPI, WSDL and protobuf specification files in the configuration directory before starting the mock. In this mode specification files are required: if none are found the CLI MUST exit with a fatal error. Scaffolding details are covered by the config-scaffolding capability.

#### Scenario: Scaffold from an OpenAPI spec
- **WHEN** the configuration directory contains only `petstore.yaml` (an OpenAPI spec) and the user runs `imposter up -s`
- **THEN** the CLI logs `scaffolding Imposter configuration files`, generates configuration for the spec, and starts the mock

#### Scenario: Scaffold with no specification files
- **WHEN** the configuration directory contains no OpenAPI, WSDL or protobuf files and the user runs `imposter up -s`
- **THEN** the CLI exits with a fatal error stating that no OpenAPI, WSDL or protobuf specs were found

### Requirement: Project-local CLI configuration
Before starting the mock, the CLI SHALL merge any CLI configuration file named `imposter-project` (`.yaml`, `.yml` or `.json`) found in the configuration directory, and SHALL also merge a legacy `.imposter` file there with a deprecation warning; the `imposter-project` file MUST take precedence over the legacy file. If the merged configuration specifies a required CLI version that the running CLI does not satisfy, the CLI MUST exit with a fatal error.

#### Scenario: Legacy local configuration file
- **WHEN** the configuration directory contains `.imposter.yaml`
- **THEN** its settings are applied and the CLI warns that it is using a deprecated local CLI config file and should be renamed to `imposter-project.yaml`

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
- **THEN** the mock is restarted using the engine fetched on start, without pulling it again while that engine remains available
- **AND** if the engine must be provisioned again and provisioning fails, the CLI exits with a fatal error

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

### Requirement: Listening port and health check
The mock SHALL listen on the port given by `-p`/`--port` (default `8080`). After starting the engine (except with `--detach=now`), the CLI SHALL poll `http://localhost:<port>/system/status` until it returns HTTP 200, for up to the configured `startTimeout` in seconds (default 30 seconds). If the timeout elapses, the CLI MUST stop the mock it started and exit with a non-zero status.

#### Scenario: Custom port
- **WHEN** the user runs `imposter up -p 9090`
- **THEN** the mock is started listening on port 9090 and the CLI waits for `http://localhost:9090/system/status` to return HTTP 200

#### Scenario: Mock never becomes healthy
- **WHEN** the status endpoint does not return HTTP 200 within the start timeout
- **THEN** the CLI logs that it timed out waiting, warns that it is stopping the mock that did not become healthy, stops it, and exits with status 1

### Requirement: Replacement of running Docker mocks
For Docker engine types, the CLI SHALL label each container it starts as managed by Imposter, along with its configuration directory, port and a deduplication hash. Before starting, the CLI SHALL remove any running container carrying the same hash. By default the hash SHALL be derived from the absolute configuration directory and port; when `--deduplicate <value>` is given, the hash SHALL be derived from that value instead.

#### Scenario: Re-running up for the same directory and port
- **WHEN** a Docker mock is already running for `/work/mocks` on port 8080 and the user runs `imposter up /work/mocks -p 8080` again
- **THEN** the existing container is removed before the new one is started

#### Scenario: Shared deduplication ID
- **WHEN** two `imposter up` invocations for different directories both pass `--deduplicate shared`
- **THEN** the second invocation removes the container started by the first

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

### Requirement: Plugins
With `--enable-plugins` (default true) the CLI SHALL make the version-specific plugin directory available to the engine. With `--install-default-plugins` (default true), for engine types that use them, the CLI SHALL install any missing configured default plugins before starting, and a failure MUST be fatal. Plugin management itself is covered by the plugin-management capability.

#### Scenario: Plugins with the Docker engine
- **WHEN** the user runs `imposter up -t docker` with plugins enabled
- **THEN** the plugin directory is mounted in the container at `/opt/imposter/plugins`

#### Scenario: Plugins with the native engine
- **WHEN** the user runs `imposter up -t native` with plugins enabled
- **THEN** the engine receives `IMPOSTER_PLUGIN_DIR` set to the plugin directory and `IMPOSTER_EXTERNAL_PLUGINS=true`

#### Scenario: Plugins disabled
- **WHEN** the user runs `imposter up --enable-plugins=false`
- **THEN** no plugin directory is mounted or passed to the engine

### Requirement: File cache
With `--enable-file-cache` (default true), for Docker and JVM engines the CLI SHALL ensure a host file cache directory exists (by default `~/.imposter/filecache/`), make it available to the engine via `IMPOSTER_CACHE_DIR`, and set `IMPOSTER_OPENAPI_REMOTE_FILE_CACHE=true`. The native engine SHALL NOT use the file cache.

#### Scenario: File cache with Docker engine
- **WHEN** the user runs `imposter up -t docker` with the file cache enabled
- **THEN** the host file cache directory is mounted at `/tmp/imposter-cache` in the container and the container receives `IMPOSTER_CACHE_DIR=/tmp/imposter-cache` and `IMPOSTER_OPENAPI_REMOTE_FILE_CACHE=true`

#### Scenario: File cache with JVM engine
- **WHEN** the user runs `imposter up -t jvm` with the file cache enabled
- **THEN** the engine receives `IMPOSTER_CACHE_DIR` set to the host file cache directory

### Requirement: Docker directory mounts
The CLI SHALL mount the configuration directory into Docker containers at `/opt/imposter/config`. Each `--mount-dir` value SHALL add a bind mount for Docker engine types, in the form `HOST_PATH:CONTAINER_PATH`, or `HOST_PATH` alone which SHALL be mounted at `/opt/imposter/<last path element>`. A host path that does not exist or is not a directory MUST cause a fatal error. JVM and native engines SHALL ignore `--mount-dir` with a warning.

#### Scenario: Mount with implicit container path
- **WHEN** the user runs `imposter up --mount-dir /home/me/data` with the Docker engine
- **THEN** `/home/me/data` is mounted in the container at `/opt/imposter/data`

#### Scenario: Mount with a non-directory host path
- **WHEN** the user passes `--mount-dir /home/me/file.txt` and that path is a file
- **THEN** the CLI exits with a fatal error stating the host path is not a directory

#### Scenario: Mount with a process engine
- **WHEN** the user runs `imposter up -t jvm --mount-dir /home/me/data`
- **THEN** the CLI warns that the JVM engine does not support directory mounts and ignores them

### Requirement: Debug mode
With `--debug-mode`, the CLI SHALL set `JAVA_TOOL_OPTIONS` in the engine environment to enable a JDWP debug agent listening on port 8000, and for Docker engine types SHALL additionally publish port 8000 from the container. The debug listener and Docker host publishing SHALL use `127.0.0.1` by default.

#### Scenario: Default host JVM debug mode
- **WHEN** the user runs `imposter up --debug-mode` with a host JVM engine and no `--debug-host`
- **THEN** the JDWP agent listens on `127.0.0.1:8000`

#### Scenario: Docker debug mode
- **WHEN** the user runs `imposter up --debug-mode` with the Docker engine and no `--debug-host`
- **THEN** host port 8000 is published on `127.0.0.1` alongside the unchanged mock port binding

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

### Requirement: Foreground run and shutdown
Without `-d`/`--detach`, the CLI SHALL run the mock in the foreground, showing the engine's output in the terminal, and SHALL remain running until the mock stops. On an interrupt (Ctrl+C) or `SIGTERM`, the CLI SHALL stop the mock (removing the Docker container, or killing the engine process) and exit; an interrupt during the health-check wait SHALL be treated as a clean shutdown, not a failure.

#### Scenario: Ctrl+C on a running mock
- **WHEN** a foreground mock is running and the user presses Ctrl+C
- **THEN** the CLI logs `stopping mock engine`, stops the mock and exits

#### Scenario: Ctrl+C during the health-check wait
- **WHEN** the user presses Ctrl+C before the mock has become healthy
- **THEN** the CLI stops the mock and exits without reporting a start failure

#### Scenario: Mock stops on its own
- **WHEN** a foreground mock's container or process stops independently of the CLI
- **THEN** the CLI exits

### Requirement: Automatic restart on configuration change
With `--auto-restart` (default true) and in foreground mode, once the mock has started successfully the CLI SHALL watch the configuration directory recursively and, when its contents change, restart the mock with the same options, reusing a satisfied engine without re-fetching it. If provisioning is required and fails, the CLI MUST exit with a fatal error. A burst of changes within about one second SHALL trigger a single restart. When detaching, auto-restart SHALL be disabled with a warning.

#### Scenario: Configuration file edited
- **WHEN** a foreground mock is running and the user edits a file in the configuration directory
- **THEN** the CLI logs `detected change in: <dir> - triggering restart` and the mock is stopped and started again

#### Scenario: Auto-restart disabled
- **WHEN** the user runs `imposter up --auto-restart=false` and then edits a configuration file
- **THEN** the mock is not restarted

#### Scenario: Auto-restart with detach
- **WHEN** the user runs `imposter up -d` with auto-restart enabled
- **THEN** the CLI warns `--auto-restart is not supported with --detach; auto-restart disabled` and does not watch the directory

### Requirement: Detached mode
The `-d`/`--detach` flag SHALL run the mock in the background and return control to the terminal. Given without a value it SHALL use the `healthy` mode, which waits for the health check to pass before returning; `--detach=now` SHALL return immediately after starting. Any other mode MUST cause a fatal error. In `healthy` mode an interrupt during the wait SHALL stop the mock, and a health-check timeout MUST stop the mock and exit with status 1.

#### Scenario: Bare detach flag
- **WHEN** the user runs `imposter up -d`
- **THEN** the CLI waits for the mock to become healthy, then exits leaving the mock running

#### Scenario: Detach immediately
- **WHEN** the user runs `imposter up --detach=now`
- **THEN** the CLI starts the mock and returns without waiting for the health check

#### Scenario: Invalid detach mode
- **WHEN** the user runs `imposter up --detach=later`
- **THEN** the CLI exits with the fatal error `invalid --detach mode "later" (valid: healthy, now)`

### Requirement: Detached logging
For detached JVM and native engines, the CLI SHALL append the mock's standard output and error to a log file, creating its parent directories as needed. The log file SHALL be the absolute path of `--log-file` when given, or otherwise `logs/imposter-<port>.log` within the CLI's global configuration directory (by default `~/.imposter`). For Docker engine types `--log-file` SHALL be ignored with a warning, as container logs are managed by Docker.

#### Scenario: Default detached log path
- **WHEN** the user runs `imposter up -t jvm -d -p 1234` without `--log-file`
- **THEN** the mock's output is appended to `~/.imposter/logs/imposter-1234.log`

#### Scenario: Log file with Docker
- **WHEN** the user runs `imposter up -t docker -d --log-file mock.log`
- **THEN** the CLI warns that `--log-file` is ignored for the docker engine and suggests `docker logs`

### Requirement: Detached start summary
After a detached mock starts successfully, the CLI SHALL log the mock's ID (the 12-character short container ID for Docker, or the process ID for process engines) and port, the log file path where applicable, and a hint to use `imposter ls` to list and `imposter down` to stop mocks.

#### Scenario: Summary for a detached mock
- **WHEN** the user runs `imposter up -d` and the mock starts with ID `abc123def456` on port 8080
- **THEN** the CLI logs `mock running in the background (id: abc123def456, port: 8080)`

### Requirement: Mock ID file
With `--detach` and `--id-file <path>`, the CLI SHALL write the started mock's ID to that file as plain text with no trailing newline, replacing any existing content. A failure to write the file SHALL be logged as a warning and MUST NOT fail the command. Without `--detach`, `--id-file` SHALL be ignored with a warning.

#### Scenario: Write ID file
- **WHEN** the user runs `imposter up -d --id-file mock.id` and the mock starts with ID `abc123def456`
- **THEN** `mock.id` contains exactly `abc123def456` with no newline

#### Scenario: ID file without detach
- **WHEN** the user runs `imposter up --id-file mock.id` without `--detach`
- **THEN** the CLI warns `--id-file is ignored without --detach` and no ID file is written

#### Scenario: Unwritable ID file path
- **WHEN** the `--id-file` path is in a directory that does not exist
- **THEN** the CLI logs a warning that it failed to write the mock ID, and the mock remains running
