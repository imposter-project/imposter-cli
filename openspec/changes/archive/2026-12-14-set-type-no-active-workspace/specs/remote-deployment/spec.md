## MODIFIED Requirements

### Requirement: Workspace directory and active workspace
The `remote` subcommands SHALL operate on the active workspace of the directory given by `-w`/`--workspace`, defaulting to the current working directory; that directory SHALL also be the mock configuration directory that is deployed. When there is no active workspace, the `config`, `deploy`, `undeploy`, `status`, `show` and `set-type` subcommands MUST exit with a fatal error containing `no active workspace`.

#### Scenario: No active workspace
- **WHEN** the directory has no active workspace and the user runs `imposter remote show`
- **THEN** the CLI exits with a fatal error `failed to load remote: no active workspace`

#### Scenario: Set remote type with no active workspace
- **WHEN** the directory has no active workspace and the user runs `imposter remote set-type awslambda`
- **THEN** the CLI exits with status 1 and a fatal error `failed to set remote type: no active workspace`
- **AND** no workspace metadata file is created or modified

#### Scenario: Explicit workspace directory
- **WHEN** the user runs `imposter remote deploy -w /path/to/mocks`
- **THEN** the active workspace of `/path/to/mocks` is deployed using the files in that directory
