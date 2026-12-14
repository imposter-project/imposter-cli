# config-scaffolding Specification

## Purpose
The `imposter scaffold` command (alias `imposter init`) generates starter Imposter mock configuration in a directory. It discovers OpenAPI/Swagger specifications, WSDL files and gRPC `.proto` files and creates a configuration file for each, or falls back to a simple REST mock when none are present, so that users can go from an existing API description to a runnable mock with a single command.

## Requirements

### Requirement: Command invocation and target directory
The CLI SHALL provide a `scaffold [DIR]` command, also available under the alias `init`, that accepts at most one positional argument. When `DIR` is given, the CLI SHALL generate configuration in that directory (resolved to an absolute path); when it is omitted, the CLI SHALL use the current working directory.

#### Scenario: Scaffold the current directory
- **WHEN** the user runs `imposter scaffold` with no arguments
- **THEN** the CLI generates configuration in the current working directory

#### Scenario: Scaffold a named directory using the alias
- **WHEN** the user runs `imposter init ./mocks`
- **THEN** the CLI generates configuration in the `./mocks` directory

#### Scenario: Too many arguments
- **WHEN** the user runs `imposter scaffold dir1 dir2`
- **THEN** the command fails with an argument error and no files are generated

### Requirement: Specification file discovery
The CLI SHALL scan only the top level of the target directory (not subdirectories) for specification files. It SHALL treat a file with a `.yaml`, `.yml` or `.json` extension as an OpenAPI/Swagger specification only if its top-level object contains an `openapi` or `swagger` key, SHALL treat every `.wsdl` file as a WSDL file, and SHALL treat every `.proto` file as a gRPC protobuf file. If a candidate YAML file cannot be parsed, the CLI MUST abort with an error.

#### Scenario: OpenAPI and non-OpenAPI YAML files side by side
- **WHEN** the directory contains `petstore.yaml` with a top-level `openapi: 3.0.0` key and `other.yaml` without an `openapi` or `swagger` key
- **THEN** only `petstore.yaml` is used as an OpenAPI specification

#### Scenario: Swagger 2 JSON file
- **WHEN** the directory contains `api.json` whose top-level object has a `swagger` key
- **THEN** `api.json` is used as an OpenAPI specification

#### Scenario: Files in subdirectories are ignored
- **WHEN** a `.wsdl` file exists only in a subdirectory of the target directory
- **THEN** it is not discovered

#### Scenario: Malformed YAML candidate
- **WHEN** the directory contains a `.yaml` file that is not valid YAML
- **THEN** the CLI aborts with an error describing the parse failure

### Requirement: One configuration file per discovered specification
For each discovered OpenAPI, WSDL or protobuf file the CLI SHALL write an Imposter configuration file alongside it, named by replacing the source file's extension with `-config.yaml`. The configuration SHALL reference the source file by its base name and SHALL begin with a YAML comment header identifying the plugin and linking to the relevant docs.imposter.sh reference pages. All discovered file types SHALL be processed in the same run.

#### Scenario: OpenAPI configuration file
- **WHEN** the directory contains the OpenAPI specification `order_service.yaml`
- **THEN** the CLI writes `order_service-config.yaml` with `plugin: openapi` and `specFile: order_service.yaml`
- **AND** the file starts with a comment header linking to `https://docs.imposter.sh/configuration/` and `https://docs.imposter.sh/openapi_plugin/`

#### Scenario: WSDL configuration file
- **WHEN** the directory contains `pet_service.wsdl`
- **THEN** the CLI writes `pet_service-config.yaml` with `plugin: soap` and `wsdlFile: pet_service.wsdl`

#### Scenario: Mixed specification types
- **WHEN** the directory contains both an OpenAPI specification and a `.wsdl` file
- **THEN** the CLI writes a separate configuration file for each

### Requirement: Resource generation from OpenAPI operations
When resource generation is enabled, the CLI SHALL add one resource to an OpenAPI configuration for every path and HTTP method in the specification, with the method in upper case. Each resource's response status code SHALL be the lowest numeric response code of 200 or above declared for that operation, or 200 if the operation declares no such response.

#### Scenario: Operation with multiple responses
- **WHEN** the specification declares `get` on `/pets/{id}` with responses `200` and `404`
- **THEN** the configuration contains a resource with `path: /pets/{id}`, `method: GET` and response `statusCode: 200`

#### Scenario: Operation with only a created response
- **WHEN** the specification declares `post` on `/pets` with only a `201` response
- **THEN** the generated resource has `method: POST` and response `statusCode: 201`

#### Scenario: Operation without usable status codes
- **WHEN** an operation declares no responses, or only a `default` response
- **THEN** the generated resource has response `statusCode: 200`

### Requirement: Resource generation from WSDL operations
When resource generation is enabled, the CLI SHALL add one resource to a WSDL configuration for every operation defined in the WSDL, each with `method: POST`, the operation name, and response `statusCode: 200`. If the WSDL file cannot be parsed, the CLI MUST abort with an error.

#### Scenario: WSDL with operations
- **WHEN** the directory contains a WSDL defining an operation named `getPetById`
- **THEN** the configuration contains a resource with `method: POST`, `operation: getPetById` and response `statusCode: 200`

### Requirement: gRPC protobuf scaffolding
For each discovered `.proto` file the CLI SHALL write a configuration with `plugin: grpc` and a `config.protoFiles` list containing the proto file's base name, and SHALL NOT generate resources for it, regardless of `--generate-resources`.

#### Scenario: Proto file present
- **WHEN** the directory contains `pet_store.proto`
- **THEN** the CLI writes `pet_store-config.yaml` with `plugin: grpc` and `protoFiles` containing `pet_store.proto`
- **AND** the configuration contains no resources

### Requirement: REST fallback when no specifications are found
When no OpenAPI, WSDL or protobuf files are discovered, the CLI SHALL create a simple REST mock in the target directory consisting of `mock-config.yaml` (with `plugin: rest`), a sample `response.json` containing `{ "hello": "world" }`, and a `README.md` explaining how to start the mock with `imposter up`. When resource generation is enabled, the configuration SHALL contain a single resource for `GET /` returning status 200 with `response.json` as the response file.

#### Scenario: Empty directory
- **WHEN** the user runs `imposter scaffold` in a directory with no specification files
- **THEN** the CLI writes `mock-config.yaml`, `response.json` and `README.md`
- **AND** `mock-config.yaml` contains a resource with `path: /`, `method: GET`, response `statusCode: 200` and `file: response.json`

### Requirement: Optional resource generation
The CLI SHALL accept a `--generate-resources` flag, defaulting to `true`. When it is set to `false`, the generated OpenAPI, WSDL and REST configurations SHALL contain no resources, only the plugin and its specification reference.

#### Scenario: Resources disabled for an OpenAPI specification
- **WHEN** the user runs `imposter scaffold --generate-resources=false` in a directory containing an OpenAPI specification
- **THEN** the generated configuration contains `plugin: openapi` and `specFile` but no `resources`

### Requirement: Placeholder script generation
The CLI SHALL accept `-s`/`--script-engine` with values `none` (the default), `groovy`, `js` or `javascript`. When an engine other than `none` is selected, the CLI SHALL write a placeholder script alongside each anchor file, named with the anchor's base name and the extension `.groovy` or `.js` (for the REST fallback the anchor name is `mock`). The script SHALL contain placeholder debug logging of request details. An unsupported engine value MUST cause the command to fail.

#### Scenario: JavaScript placeholder for an OpenAPI specification
- **WHEN** the user runs `imposter scaffold -s js` in a directory containing `order_service.yaml`
- **THEN** the CLI writes `order_service.js`

#### Scenario: Groovy placeholder for the REST fallback
- **WHEN** the user runs `imposter scaffold --script-engine groovy` in a directory with no specification files
- **THEN** the CLI writes `mock.groovy`

#### Scenario: No script by default
- **WHEN** the user runs `imposter scaffold` without `--script-engine`
- **THEN** no script file is written and resources contain no steps

#### Scenario: Unsupported script engine
- **WHEN** the user runs `imposter scaffold -s python`
- **THEN** the command fails reporting an unsupported script engine

### Requirement: Script steps in generated resources
When a script engine is selected, every generated resource SHALL include a step with `type: script` whose `file` is the base name of the placeholder script. If a configuration has no resources, the CLI SHALL log a warning and SHALL NOT add a script step.

#### Scenario: Resources reference the script
- **WHEN** the user runs `imposter scaffold -s js` in a directory containing `order_service.yaml`
- **THEN** each resource in `order_service-config.yaml` has a step with `type: script` and `file: order_service.js`

#### Scenario: Script engine without resources
- **WHEN** the user runs `imposter scaffold -s js --generate-resources=false` in a directory containing an OpenAPI specification
- **THEN** `order_service.js` is still written but the configuration contains no script step
- **AND** a warning is logged that no resources were present

### Requirement: Project configuration file
The CLI SHALL write a project configuration file named `imposter-project.yaml` in the target directory on every successful scaffold. It SHALL contain `version: latest` and an `env` section setting `IMPOSTER_LOG_LEVEL: DEBUG`, with comments pointing to version pinning and to `https://docs.imposter.sh/environment_variables/`. When any `.proto` file was discovered, it SHALL instead contain `version: 5-beta` and a `plugins` list containing `grpc`.

#### Scenario: Project file for an OpenAPI or REST scaffold
- **WHEN** the user scaffolds a directory without `.proto` files
- **THEN** `imposter-project.yaml` contains `version: latest` and `IMPOSTER_LOG_LEVEL: DEBUG`

#### Scenario: Project file for a gRPC scaffold
- **WHEN** the user scaffolds a directory containing a `.proto` file
- **THEN** `imposter-project.yaml` contains `version: 5-beta` and a `plugins` list with `grpc`

### Requirement: Refusal to overwrite existing files
Before writing a generated configuration file, placeholder script or `imposter-project.yaml`, the CLI MUST check whether the destination already exists and, unless `-f`/`--force-overwrite` is given, MUST abort with an error of the form `file already exists: <path> - aborting`. The `--force-overwrite` flag SHALL default to `false`; when set, existing files SHALL be overwritten.

#### Scenario: Existing configuration file without force
- **WHEN** `order_service-config.yaml` already exists and the user runs `imposter scaffold` in a directory containing `order_service.yaml`
- **THEN** the CLI aborts reporting that the file already exists

#### Scenario: Existing files with force
- **WHEN** generated files already exist and the user runs `imposter scaffold -f`
- **THEN** the CLI overwrites them with freshly generated content
